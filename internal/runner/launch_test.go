package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/hooks"
)

// world is a fake machine: git and tmux with just enough memory.
type world struct {
	script
	sessions map[string]bool
	dies     bool // agents exit at once
}

func (w *world) Run(ctx context.Context, c Command) (string, error) {
	line := strings.Join(c.Args, " ")
	gone := &ExitError{Args: c.Args, Err: errors.New("exit status 1")}
	out, err := w.script.Run(ctx, c)
	if err != nil {
		return out, err
	}
	switch {
	case strings.HasPrefix(line, "tmux new-session"):
		w.sessions[c.Args[4]] = !w.dies
	case strings.HasPrefix(line, "tmux has-session"):
		if !w.sessions[strings.TrimPrefix(c.Args[3], "=")] {
			return "", gone
		}
	case strings.HasPrefix(line, "tmux kill-session"):
		delete(w.sessions, strings.TrimPrefix(c.Args[3], "="))
	case strings.Contains(line, " worktree add "):
		return "", os.MkdirAll(c.Args[5], 0o755)
	case strings.Contains(line, " worktree remove "):
		return "", os.RemoveAll(c.Args[5])
	case strings.Contains(line, "--show-toplevel"):
		return c.Args[2], nil
	case strings.Contains(line, "--git-common-dir"):
		return filepath.Join(c.Args[2], ".git"), nil
	case strings.Contains(line, "--abbrev-ref"):
		return "task/1a-title", nil
	case strings.Contains(line, "refs/heads/task/"), strings.Contains(line, "refs/remotes/origin/HEAD"):
		return "", gone
	}
	return out, nil
}

// steps shortens the recorded calls to what matters for their order.
func (w *world) steps() []string {
	var out []string
	for _, c := range w.calls {
		for _, verb := range []string{"-V", "new-session", "kill-session", "load-buffer", "paste-buffer", "send-keys", "worktree add", "worktree remove", "branch -D"} {
			if strings.Contains(c, " "+verb) {
				out = append(out, verb)
			}
		}
	}
	return out
}

func launcher(t *testing.T) (Launcher, *world, Job) {
	t.Helper()
	w := &world{sessions: map[string]bool{}, script: script{answers: map[string]any{"tmux -V": "tmux 3.8a"}}}
	l := Launcher{Git: Git{Exec: w}, Tmux: Tmux{Exec: w}, Exec: w, Paths: config.Paths{Dir: "/kule home"}, Home: t.TempDir(), Path: "/usr/bin", Now: time.Now}
	return l, w, Job{Project: t.TempDir(), Plan: "Plan", PlanID: 7, TaskID: 12, Key: "1a", Title: "Title", Prompt: `it's "x" $HOME` + "\nsecond", Verify: "go test ./...", Agent: "claude"}
}

func TestLaunch(t *testing.T) {
	l, w, j := launcher(t)
	local := filepath.Join(j.Project, ".claude", "settings.local.json")
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte(`{"permissions":{"allow":["Bash(go test:*)"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ws, err := l.Launch(t.Context(), j)
	if err != nil {
		t.Fatal(err)
	}
	if ws.Tmux != "kule-plan-1a-12" || ws.Branch != "task/1a-title" || ws.Base != "main" || ws.Path != WorktreePath(j.Project, "1a") {
		t.Errorf("%+v", ws)
	}
	if got := w.steps(); !slices.Equal(got, []string{"-V", "worktree add", "new-session"}) {
		t.Error(got)
	}
	settings := filepath.Join(ws.Path, ".claude", "settings.local.json")
	if raw, err := os.ReadFile(settings); err != nil || !hooks.Installed(agents.All["claude"], settings) || !strings.Contains(string(raw), "go test:*") {
		t.Errorf("%s %v", raw, err)
	}
	if raw, _ := os.ReadFile(filepath.Join(ws.Path, ".git", "info", "exclude")); !strings.Contains(string(raw), "/.claude/settings.local.json\n") {
		t.Errorf("%q", raw)
	}
	i := slices.IndexFunc(w.calls, func(c string) bool { return strings.HasPrefix(c, "tmux new-session") })
	for _, want := range []string{"KULE_TASK_ID=1a", "KULE_PLAN_ID=7", "KULE_HOME=/kule home", "-- /usr/bin/env PATH=/kule home/bin:/usr/bin /bin/claude " + j.Prompt + "\n\n---\n", "kulectl task done", "Commit your work", "Check command: go test ./..."} {
		if !strings.Contains(w.calls[i], want) {
			t.Errorf("missing %q in\n%s", want, w.calls[i])
		}
	}

	// A second launch replaces the session and tells the agent to carry on.
	w.calls = nil
	if _, err := l.Launch(t.Context(), j); err != nil {
		t.Fatal(err)
	}
	if got := w.steps(); !slices.Equal(got, []string{"-V", "kill-session", "new-session"}) || !strings.Contains(strings.Join(w.calls, "\n"), "was started before") {
		t.Error(got)
	}
}

func TestLaunchCleansUp(t *testing.T) {
	broken := errors.New("exit status 1")
	for name, c := range map[string]struct {
		break_ func(l *Launcher, w *world, j *Job)
		want   string
		steps  []string
	}{
		"no tmux":       {func(_ *Launcher, w *world, _ *Job) { w.missing = []string{"tmux"} }, "brew install tmux", []string{"-V"}},
		"unknown agent": {func(_ *Launcher, _ *world, j *Job) { j.Agent = "x" }, "unknown agent", nil},
		"codex without hooks": {func(_ *Launcher, _ *world, j *Job) { j.Agent = "codex"; t.Setenv("CODEX_HOME", "") },
			"install-hooks --agent codex", []string{"-V"}},
		"hook file broken": {func(_ *Launcher, _ *world, j *Job) {
			p := filepath.Join(j.Project, ".claude")
			os.MkdirAll(p, 0o755)
			os.WriteFile(filepath.Join(p, "settings.local.json"), []byte("{"), 0o600)
		}, "settings.local.json", []string{"-V", "worktree add", "worktree remove", "branch -D"}},
		"session refused": {func(_ *Launcher, w *world, _ *Job) { w.answers["tmux new-session"] = broken }, "exit status 1",
			[]string{"-V", "worktree add", "new-session", "worktree remove", "branch -D"}},
		"agent dies": {func(_ *Launcher, w *world, _ *Job) { w.dies = true }, "closed as soon as it opened",
			[]string{"-V", "worktree add", "new-session", "worktree remove", "branch -D"}},
	} {
		t.Run(name, func(t *testing.T) {
			l, w, j := launcher(t)
			c.break_(&l, w, &j)
			_, err := l.Launch(t.Context(), j)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v", err)
			}
			if got := w.steps(); !slices.Equal(got, c.steps) {
				t.Error(got)
			}
			if _, err := os.Stat(WorktreePath(j.Project, "1a")); err == nil {
				t.Error("the worktree is still there")
			}
		})
	}
}

func TestSendPrompt(t *testing.T) {
	l, w, j := launcher(t)
	w.sessions[j.Session()] = true
	if _, opened, err := l.SendPrompt(t.Context(), j, "check failed"); err != nil || opened {
		t.Fatal(opened, err)
	}
	if got := w.steps(); !slices.Equal(got, []string{"load-buffer", "paste-buffer", "send-keys"}) || w.stdin[0] != "check failed" {
		t.Error(got)
	}
	delete(w.sessions, j.Session())
	ws, opened, err := l.SendPrompt(t.Context(), j, "check failed")
	if err != nil || !opened || ws.Tmux != j.Session() {
		t.Fatal(ws, opened, err)
	}
	if all := strings.Join(w.calls, "\n"); !strings.Contains(all, j.Prompt+"\n\ncheck failed\n") {
		t.Error(all)
	}
}

func TestPrompt(t *testing.T) {
	for _, c := range []struct {
		verify, branch string
		want, not      []string
	}{
		{"make", "task/1a", []string{"task: 1a", "Check command: make", "branch task/1a", "kulectl task done"}, nil},
		{"", "", []string{"kulectl task done"}, []string{"Kontrol komutu", "kontrol komutu", "commit"}},
	} {
		got := Prompt("1a", "do it\n\n", c.verify, c.branch)
		if !strings.HasPrefix(got, "do it\n\n---\n") {
			t.Error(got)
		}
		for _, s := range c.want {
			if !strings.Contains(got, s) {
				t.Errorf("missing %q in %s", s, got)
			}
		}
		for _, s := range c.not {
			if strings.Contains(got, s) {
				t.Errorf("unexpected %q in %s", s, got)
			}
		}
	}
}

func TestLaunchFromTheBaseOfThePlan(t *testing.T) {
	for _, c := range []struct{ base, planBase, want string }{
		{"", "", "main"},
		{"", "gelistirme", "gelistirme"},
		{"dal", "gelistirme", "dal"},                  // what the task builds on wins
		{"task/silinmis", "gelistirme", "gelistirme"}, // merged and deleted
		{"", "task/yok", ""},                          // never fall back to another branch in silence
	} {
		l, w, j := launcher(t)
		j.Base, j.PlanBase = c.base, c.planBase
		ws, err := l.Launch(t.Context(), j)
		if c.want == "" {
			if err == nil || !strings.Contains(err.Error(), c.planBase) || slices.Contains(w.steps(), "worktree add") {
				t.Errorf("%+v: %v %v", c, err, w.steps())
			}
			continue
		}
		if err != nil || ws.Base != c.want {
			t.Errorf("%+v: %+v %v", c, ws, err)
		}
	}
}
