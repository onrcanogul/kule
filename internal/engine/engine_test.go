package engine

import (
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

const testPlan = `version: 1
name: deneme
settings: {max_parallel: 2}
phases:
  - id: a
    name: ilk
    tasks:
      - {id: 1a, title: First, agent: claude, prompt: do it, verify: "true"}
      - {id: 1b, title: Second, agent: claude, prompt: do it}
  - id: b
    name: other
    tasks:
      - {id: 2a, title: Third, agent: codex, prompt: do it, verify: "true"}
`

type fixture struct {
	*Engine
	run  *fakeRunner
	t    *testing.T
	repo string
	opts Options
}

// repository creates a git repository with one commit and the given plan.
func repository(t *testing.T, planText string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if planText != "" {
		write(t, filepath.Join(dir, "kule.yaml"), planText)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"config", "user.email", "test@example.com"}, {"config", "user.name", "test"},
		{"add", "-A"}, {"commit", "-q", "--allow-empty", "-m", "first"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return dir
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func start(t *testing.T, planText string) *fixture {
	t.Helper()
	f := &fixture{t: t, repo: repository(t, planText), opts: Options{
		Paths: config.Paths{Dir: t.TempDir()}, Home: t.TempDir(), Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}}
	f.run = &fakeRunner{alive: map[string]bool{}}
	f.opts.Runner = f.run
	f.reopen()
	t.Cleanup(func() { f.Close() })
	if err := f.AddProject(f.repo); err != nil {
		t.Fatal(err)
	}
	if s := f.snap(); s.Problem == nil {
		if err := f.TrustCommands(s.Plan.PendingCommands); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *fixture) reopen() {
	f.t.Helper()
	e, err := New(f.opts)
	if err != nil {
		f.t.Fatal(err)
	}
	f.Engine = e
}

func (f *fixture) snap() snapshot.PlanSnapshot {
	f.t.Helper()
	s, err := f.Snapshot()
	if err != nil {
		f.t.Fatal(err)
	}
	return s
}

func (f *fixture) view(key string) snapshot.TaskView {
	f.t.Helper()
	for _, p := range f.snap().Phases {
		for _, v := range p.Tasks {
			if v.Key == key {
				return v
			}
		}
	}
	f.t.Fatalf("no task %s", key)
	return snapshot.TaskView{}
}

func (f *fixture) apply(key string, ev state.Event) {
	f.t.Helper()
	t, err := f.task(key)
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := f.store.Apply(t.ID, ev, store.EventRow{ReceivedAt: time.Now(), Agent: t.Agent}); err != nil {
		f.t.Fatal(err)
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestStoreChangeReachesTheListener(t *testing.T) {
	f := start(t, testPlan)
	got := make(chan snapshot.PlanSnapshot, 100)
	f.Start(func(s snapshot.PlanSnapshot) { got <- s })
	<-got
	f.apply("1a", state.Event{Kind: state.SessionStarted})
	eventually(t, "running task", func() bool {
		s := <-got
		return s.Phases[0].Tasks[0].Status == state.Running && s.Plan.ActiveSessions == 1
	})
}

func TestStateSurvivesRestart(t *testing.T) {
	f := start(t, testPlan)
	f.apply("1a", state.Event{Kind: state.SessionStarted})
	if err := f.SetMaxParallel(5); err != nil {
		t.Fatal(err)
	}
	before := f.snap()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	f.reopen()
	after := f.snap()
	if after.Project != before.Project || !reflect.DeepEqual(after.Plan, before.Plan) || f.view("1a").Status != state.Running {
		t.Fatalf("got %+v, want %+v", after, before)
	}
}

func TestPlanControls(t *testing.T) {
	f := start(t, testPlan)
	for _, n := range []int{0, 9} {
		if f.SetMaxParallel(n) == nil {
			t.Errorf("%d accepted", n)
		}
	}
	if f.SetRunState("idle") == nil {
		t.Error("idle accepted")
	}
	if err := f.SetAutoAdvance(false); err != nil {
		t.Fatal(err)
	}
	if err := f.SetRunState(store.Paused); err != nil {
		t.Fatal(err)
	}
	if p := f.snap().Plan; p.AutoAdvance || p.RunState != store.Paused {
		t.Fatalf("%+v", p)
	}
}

func TestProjectProblems(t *testing.T) {
	e, err := New(Options{Paths: config.Paths{Dir: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if s, _ := e.Snapshot(); s.Problem == nil || s.Problem.Kind != snapshot.ProblemNoProject {
		t.Fatalf("%+v", s.Problem)
	}
	if err := e.AddProject(t.TempDir()); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("got %v", err)
	}

	f := start(t, "")
	if p := f.snap().Problem; p == nil || p.Kind != snapshot.ProblemPlanMissing {
		t.Fatalf("%+v", p)
	}
	path := filepath.Join(f.repo, "kule.yaml")
	write(t, path, testPlan)
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	f.apply("1a", state.Event{Kind: state.SessionStarted})

	write(t, path, strings.Replace(testPlan, "1b", "1a", 1))
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	s := f.snap()
	if s.Problem == nil || s.Problem.Kind != snapshot.ProblemPlanInvalid || s.Problem.Errors[0].Line != 9 {
		t.Fatalf("%+v", s.Problem)
	}
	if s.Phases[0].Tasks[0].Status != state.Running {
		t.Fatal("a broken file must keep the last valid plan")
	}

	write(t, path, testPlan)
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if s := f.snap(); s.Problem != nil || s.Phases[0].Tasks[0].Status != state.Running {
		t.Fatalf("%+v", s.Problem)
	}

	if err := os.Rename(f.repo, f.repo+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if p := f.snap().Problem; p == nil || p.Kind != snapshot.ProblemProjectMissing {
		t.Fatalf("%+v", p)
	}
	if err := os.Rename(f.repo+"-moved", f.repo); err != nil {
		t.Fatal(err)
	}
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if p := f.snap().Problem; p != nil {
		t.Fatalf("%+v", p)
	}
}

func TestSwitchingProjectsKeepsEachPlan(t *testing.T) {
	f := start(t, testPlan)
	first := f.repo
	f.apply("1a", state.Event{Kind: state.SessionStarted})
	second := repository(t, testPlan)
	if err := f.AddProject(second); err != nil {
		t.Fatal(err)
	}
	if f.view("1a").Status != state.Ready || len(f.snap().Projects) != 2 {
		t.Fatal("second project must start clean")
	}
	if err := f.OpenProject(first); err != nil {
		t.Fatal(err)
	}
	if f.view("1a").Status != state.Running {
		t.Fatal("first project lost its state")
	}
	f.apply("1a", state.Event{Kind: state.SessionEnded}) // a project with open agents stays
	if err := f.RemoveProject(first); err != nil {
		t.Fatal(err)
	}
	if s := f.snap(); s.Project.Path != second || len(s.Projects) != 1 {
		t.Fatalf("%+v", s.Project)
	}
	if _, err := os.Stat(filepath.Join(first, "kule.yaml")); err != nil {
		t.Fatal("files must stay", err)
	}
}

func TestSessionsNeedNoPlan(t *testing.T) {
	f := start(t, "")
	body := sample(t, "claude/post_tool_use", map[string]any{"session_id": "11111111-aaaa", "cwd": f.repo})
	if err := f.HandleEvent(collector.Incoming{RawID: 1, Agent: "claude", At: f.now(), Body: body}); err != nil {
		t.Fatal(err)
	}
	s := f.snap()
	if s.Problem == nil || s.Problem.Kind != snapshot.ProblemPlanMissing || len(s.Unmatched) != 1 || s.Unmatched[0].Status != state.Running {
		t.Errorf("%+v %+v", s.Problem, s.Unmatched)
	}
}
