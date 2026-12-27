package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/spool"
	"kule/internal/store"
)

// home points kule at an empty data directory.
func home(t *testing.T) config.Paths {
	t.Helper()
	p := config.Paths{Dir: filepath.Join(t.TempDir(), "kule")}
	t.Setenv("KULE_HOME", p.Dir)
	t.Setenv("KULE_TASK_ID", "")
	t.Setenv("KULE_PLAN_ID", "")
	return p
}

func call(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func spooled(t *testing.T, p config.Paths) []spool.Entry {
	t.Helper()
	var got []spool.Entry
	err := spool.Drain(p.Spool(), func(e spool.Entry) error { got = append(got, e); return nil }, func(l []byte, err error) { t.Errorf("%s: %v", l, err) })
	if err != nil {
		t.Fatal(err)
	}
	return got
}

type accept struct {
	mail   chan collector.Mail
	got    chan collector.Incoming
	err    *error
	answer *collector.Decision
}

func (a accept) HandleEvent(in collector.Incoming) error { a.got <- in; return *a.err }

func (a accept) HandlePermission(_ context.Context, in collector.Incoming) collector.Decision {
	a.got <- in
	return *a.answer
}

func (a accept) HandleListen(ctx context.Context, _ string, _ []byte) collector.Mail {
	select {
	case m := <-a.mail:
		return m
	case <-ctx.Done():
		return collector.Mail{}
	}
}

func serve(t *testing.T, p config.Paths) accept {
	t.Helper()
	token, err := config.Token(p)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(p.DB())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	a := accept{make(chan collector.Mail, 5), make(chan collector.Incoming, 10), new(error), new(collector.Decision)}
	s, err := collector.Listen(0, collector.Options{Token: token, Agents: []string{"claude", "codex"}, Store: st, Handler: a, Now: time.Now, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	_, port, _ := net.SplitHostPort(s.Addr())
	n, _ := strconv.Atoi(port)
	if err := config.SetPort(p, n); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestHookDelivers(t *testing.T) {
	p := home(t)
	a := serve(t, p)
	t.Setenv("KULE_TASK_ID", "2b")
	t.Setenv("KULE_PLAN_ID", "7")
	big := `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_response":"` + strings.Repeat("x", collector.MaxBody) + `"}`
	for _, body := range []string{`{"hook_event_name":"Stop"}`, big} {
		if code, out, errOut := call(t, body, "hook", "claude"); code != 0 || out != "" || errOut != "" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
		in := <-a.got
		if in.Task != "2b" || in.Plan != "7" || in.Agent != "claude" || len(in.Body) > collector.MaxBody {
			t.Errorf("%+v", in)
		}
	}
	if got := spooled(t, p); len(got) != 0 {
		t.Errorf("delivered events must not be spooled: %d", len(got))
	}
}

func TestHookSpoolsWhenTheAppIsClosed(t *testing.T) {
	p := home(t)
	t.Setenv("KULE_TASK_ID", "1a")
	for range 2 {
		if code, out, errOut := call(t, `{"a":1}`, "hook", "codex", "--decide"); code != 0 || out != "" || errOut != "" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
	}
	got := spooled(t, p)
	if len(got) != 2 || got[0].Agent != "codex" || got[0].Task != "1a" || string(got[0].Payload) != `{"a":1}` || got[0].UID == got[1].UID || got[0].At.IsZero() {
		t.Errorf("%+v", got)
	}
}

func TestHookNeverFails(t *testing.T) {
	for name, c := range map[string]struct {
		stdin  string
		args   []string
		break_ func(config.Paths)
	}{
		"broken json":          {"{", []string{"hook", "claude"}, nil},
		"empty stdin":          {"", []string{"hook", "claude"}, nil},
		"no agent":             {"{}", []string{"hook"}, nil},
		"unwritable data dir":  {"{}", []string{"hook", "claude"}, func(p config.Paths) { os.WriteFile(p.Dir, nil, 0o600) }},
		"spool is a directory": {"{}", []string{"hook", "claude"}, func(p config.Paths) { os.MkdirAll(p.Spool(), 0o700) }},
	} {
		t.Run(name, func(t *testing.T) {
			p := home(t)
			if c.break_ != nil {
				c.break_(p)
			}
			if code, out, errOut := call(t, c.stdin, c.args...); code != 0 || out != "" || errOut != "" {
				t.Errorf("%d %q %q", code, out, errOut)
			}
		})
	}
}

// TestHookIsFast measures the real binary: agents run it on every step.
func TestHookIsFast(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "kulectl")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	p := home(t)
	if _, err := config.Token(p); err != nil {
		t.Fatal(err)
	}
	if err := config.SetPort(p, freePort(t)); err != nil {
		t.Fatal(err)
	}
	var times []time.Duration
	for range 15 {
		cmd := exec.Command(bin, "hook", "claude")
		cmd.Stdin = strings.NewReader("{}")
		begin := time.Now()
		if out, err := cmd.CombinedOutput(); err != nil || len(out) > 0 {
			t.Fatal(err, string(out))
		}
		times = append(times, time.Since(begin))
	}
	slices.Sort(times)
	t.Logf("median %s, slowest %s", times[7], times[14])
	if times[7] > 50*time.Millisecond {
		t.Errorf("median %s, want under 50ms", times[7])
	}
	if got := spooled(t, p); len(got) != 15 {
		t.Errorf("%d events spooled", len(got))
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

const taskPlan = `version: 1
name: deneme
phases:
  - id: 1
    name: ilk
    tasks:
      - {id: 1a, title: First, agent: codex, prompt: "do it \"$HOME\"", verify: "true"}
`

func chdir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

func TestPrepareRun(t *testing.T) {
	p := home(t)
	dir := chdir(t, map[string]string{"kule.yaml": taskPlan})
	spec, err := prepare([]string{"1a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.argv) != 3 || spec.argv[0] != "codex" || !strings.HasPrefix(spec.argv[2], `do it "$HOME"`) || !strings.Contains(spec.argv[2], "kulectl task done") {
		t.Errorf("%q", spec.argv)
	}
	if !slices.Contains(spec.env, "KULE_TASK_ID=1a") || !slices.Contains(spec.env, "KULE_PLAN_ID=") {
		t.Error("environment not set")
	}
	paths := 0
	for _, e := range spec.env {
		if strings.HasPrefix(e, "PATH=") {
			paths++
			if !strings.HasPrefix(e, "PATH="+p.Bin()+":") {
				t.Error(e)
			}
		}
	}
	if paths != 1 {
		t.Errorf("%d PATH entries", paths)
	}

	st, err := store.Open(p.DB())
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.AddProject("x", dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	if id, err := planID(p, dir); err != nil || id != "" {
		t.Errorf("project %d has no plan yet: %q %v", project.ID, id, err)
	}

	if spec, err = prepare([]string{"1a", "--", "echo", "a b"}); err != nil || !slices.Equal(spec.argv, []string{"echo", "a b"}) {
		t.Errorf("%q %v", spec.argv, err)
	}
	for _, args := range [][]string{{"9z"}, {"1a", "echo"}, {"1a", "--"}} {
		if _, err := prepare(args); err == nil {
			t.Errorf("%q accepted", args)
		}
	}
}

func TestInstallHooksCommand(t *testing.T) {
	p := home(t)
	dir := chdir(t, map[string]string{"kule.yaml": taskPlan})
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("CODEX_HOME", "")
	claude, codex := filepath.Join(dir, ".claude/settings.local.json"), filepath.Join(dir, "home/.codex/hooks.json")

	code, out, errOut := call(t, "", "install-hooks")
	if code != 0 || errOut != "" || !strings.Contains(out, "type /hooks") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	for _, path := range []string{claude, codex} {
		raw, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(raw), p.Kulectl()+" hook ") {
			t.Errorf("%s: %v %s", path, err, raw)
		}
	}
	if info, err := os.Lstat(p.Kulectl()); err != nil || !info.Mode().IsRegular() {
		t.Errorf("%v %v", info, err)
	}
	if code, out, _ = call(t, "", "install-hooks", "--agent", "claude"); code != 0 || !strings.Contains(out, "already installed") || strings.Contains(out, "codex") {
		t.Errorf("%d %q", code, out)
	}
	if code, _, _ = call(t, "", "uninstall-hooks"); code != 0 {
		t.Error(code)
	}
	for _, path := range []string{claude, codex} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s left behind", path)
		}
	}
	for _, args := range [][]string{{"--agent", "gemini"}, {"--scope", "galaxy"}, {"--nope"}} {
		if code, _, _ := call(t, "", append([]string{"install-hooks"}, args...)...); code != 2 {
			t.Errorf("%q: %d", args, code)
		}
	}
}

func TestTaskDone(t *testing.T) {
	p := home(t)
	dir := chdir(t, nil)
	t.Setenv("KULE_TASK_ID", "2b")
	if code, out, errOut := call(t, "", "task", "done"); code != 0 || !strings.Contains(out, "will be read later") || errOut != "" {
		t.Fatalf("closed app: %d %q %q", code, out, errOut)
	}
	if got := spooled(t, p); len(got) != 1 || got[0].Agent != "kule" || got[0].Task != "2b" || !strings.Contains(string(got[0].Payload), filepath.Base(dir)) {
		t.Errorf("%+v", got)
	}
	if code, _, errOut := call(t, "", "task"); code != 2 || errOut == "" {
		t.Error("usage expected")
	}
	a := serve(t, p)
	if code, out, errOut := call(t, "", "task", "done"); code != 0 || out != "reported\n" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if in := <-a.got; in.Task != "2b" || in.Agent != "kule" {
		t.Errorf("%+v", in)
	}
}

func TestTaskDoneWithoutTask(t *testing.T) {
	p := home(t)
	chdir(t, nil)
	t.Setenv("KULE_TASK_ID", "")
	a := serve(t, p)
	*a.err = collector.ErrNoTask
	if code, out, errOut := call(t, "", "task", "done"); code != 1 || out != "" || !strings.Contains(errOut, "belongs to no task") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHookDecide(t *testing.T) {
	p := home(t)
	a := serve(t, p)
	t.Setenv("KULE_TASK_ID", "2b")
	for _, agent := range []string{"claude", "codex"} {
		for decision, want := range map[collector.Decision]string{
			collector.Allow: `{"hookSpecificOutput":{"decision":{"behavior":"allow"},"hookEventName":"PermissionRequest"}}`,
			collector.Deny:  `{"hookSpecificOutput":{"decision":{"behavior":"deny","message":"denied in kule"},"hookEventName":"PermissionRequest"}}`,
			collector.Ask:   "",
			"nonsense":      "",
		} {
			*a.answer = decision
			code, out, errOut := call(t, `{"hook_event_name":"PermissionRequest"}`, "hook", agent, "--decide")
			if code != 0 || strings.TrimSpace(out) != want || errOut != "" {
				t.Errorf("%s %s: %d %q %q", agent, decision, code, out, errOut)
			}
			if in := <-a.got; in.Task != "2b" || in.Agent != agent {
				t.Errorf("%+v", in)
			}
		}
	}
	if got := spooled(t, p); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestListenWakesTheSession(t *testing.T) {
	before := listenStep
	listenStep = 10 * time.Millisecond
	t.Cleanup(func() { listenStep = before })
	p := home(t)
	a := serve(t, p)
	a.mail <- collector.Mail{} // kule went away for a moment
	a.mail <- collector.Mail{Text: "build the menu"}
	const body = `{"hook_event_name":"Stop","session_id":"s"}`
	if code, out, errOut := call(t, body, "hook", "claude", "--listen"); code != wakeCode || out != "" || errOut != "build the menu\n" {
		t.Errorf("%d %q %q", code, out, errOut)
	}
	a.mail <- collector.Mail{Over: true}
	if code, out, errOut := call(t, body, "hook", "claude", "--listen"); code != 0 || out != "" || errOut != "" {
		t.Errorf("%d %q %q", code, out, errOut)
	}
	if code, _, _ := call(t, "not json", "hook", "claude", "--listen"); code != 0 {
		t.Error(code)
	}
	if got := spooled(t, p); len(got) != 0 {
		t.Errorf("listening is no event: %+v", got)
	}
}
