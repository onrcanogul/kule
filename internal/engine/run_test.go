package engine

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"kule/internal/runner"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// fakeRunner opens no sessions; it remembers what it was asked to do.
type fakeRunner struct {
	asked    []string                               // texts given to Ask
	askArgs  [][]string                             // with what each question was asked
	answers  func(dir, text string) (string, error) // nil waits until it is cancelled
	lacks    map[string]bool                        // programs the shell does not find
	mu       sync.Mutex
	calls    []string
	jobs     []runner.Job
	texts    []string
	alive    map[string]bool
	fail     error
	result   runner.CheckResult
	block    chan struct{} // when set, checks and launches wait for it or for ctx
	checkDir string
	asideErr error
	prints   string   // by any program
	printed  []string // the programs asked to
	talks    string   // the line a program that stays open answers with
}

func (r *fakeRunner) note(call string, j runner.Job) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, call+" "+j.Key)
	r.jobs = append(r.jobs, j)
}

func (r *fakeRunner) wait(ctx context.Context) error {
	r.mu.Lock()
	block, fail := r.block, r.fail
	r.mu.Unlock()
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return fail
}

func (r *fakeRunner) Launch(ctx context.Context, j runner.Job) (runner.Workspace, error) {
	r.note("launch", j)
	if err := r.wait(ctx); err != nil {
		return runner.Workspace{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alive[j.Session()] = true
	return runner.Workspace{Tmux: j.Session(), Worktree: runner.Worktree{Path: runner.WorktreePath(j.Project, j.Key), Branch: runner.Branch(j.Key, j.Title), Base: "main"}}, nil
}

func (r *fakeRunner) SendPrompt(ctx context.Context, j runner.Job, text string) (runner.Workspace, bool, error) {
	r.mu.Lock()
	alive := r.alive[j.Session()]
	r.texts = append(r.texts, text)
	r.mu.Unlock()
	if alive {
		r.note("send", j)
		return runner.Workspace{}, false, nil
	}
	w, err := r.Launch(ctx, j)
	return w, true, err
}

func (r *fakeRunner) Kill(_ context.Context, j runner.Job) error {
	r.note("kill", j)
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.alive, j.Session())
	return nil
}

func (r *fakeRunner) Sessions(context.Context) (map[string]bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.alive), nil
}

func (r *fakeRunner) Verify(ctx context.Context, project string, c runner.Check) (runner.CheckResult, error) {
	r.note("verify", runner.Job{Key: c.Command})
	r.mu.Lock()
	r.checkDir = c.Dir
	res := r.result
	r.mu.Unlock()
	if err := r.wait(ctx); err != nil {
		return res, runner.ErrCheckCancelled
	}
	os.MkdirAll(strings.TrimSuffix(c.Log, c.Log[strings.LastIndex(c.Log, "/"):]), 0o755)
	return res, os.WriteFile(c.Log, []byte("line\nlast line\n"), 0o600)
}

func (r *fakeRunner) CancelVerify(int64) {}

func (r *fakeRunner) did(want ...string) func() bool {
	return func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return slices.Equal(r.calls, want)
	}
}

func (r *fakeRunner) set(change func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	change()
}

func (f *fixture) quietStart() { f.Start(func(snapshot.PlanSnapshot) {}) }

func (f *fixture) started(key, session string) {
	f.t.Helper()
	f.post(delivery{"claude", key + session, key, sample(f.t, "claude/session_start", map[string]any{"session_id": session, "cwd": f.repo})})
	f.expect(key, state.Running, "")
}

func TestPlanRunsItself(t *testing.T) {
	f := online(t, strings.Replace(testPlan, "max_parallel: 2", "max_parallel: 1", 1))
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the first launch", f.run.did("launch 1a"))
	f.expect("1a", state.Ready, state.ReasonLaunching)
	f.expect("2a", state.Queued, "")
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1a").TmuxName != "" })
	if v := f.view("1a"); v.Branch != "task/1a-first" {
		t.Errorf("%+v", v)
	}
	f.started("1a", "s1")

	f.fire("1a", state.Event{Kind: state.DoneReported, Verify: true})
	f.expect("1a", state.Done, "")
	if f.run.checkDir != f.repo { // the fake makes no worktree
		t.Error(f.run.checkDir)
	}
	if v := f.view("1a"); v.LastVerify == nil || !v.LastVerify.Passed {
		t.Errorf("%+v", v.LastVerify)
	}
	// 1b continues phase a before 2a, from the branch of 1a.
	eventually(t, "the next task", f.run.did("launch 1a", "verify true", "launch 1b"))
	if j := f.run.jobs[2]; j.Base != "task/1a-first" || j.Prompt != "do it" || j.Project != f.repo {
		t.Errorf("%+v", j)
	}
	f.expect("2a", state.Queued, "")

	// A higher limit starts the waiting task.
	if err := f.SetMaxParallel(2); err != nil {
		t.Fatal(err)
	}
	f.expect("2a", state.Ready, state.ReasonLaunching)
	f.replayMatches()
}

func TestPauseAndAutoAdvance(t *testing.T) {
	f := online(t, strings.Replace(testPlan, "max_parallel: 2", "max_parallel: 1", 1))
	if err := f.SetAutoAdvance(false); err != nil {
		t.Fatal(err)
	}
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Ready, "")
	if err := f.SetAutoAdvance(true); err != nil {
		t.Fatal(err)
	}
	f.expect("2a", state.Queued, "")
	if err := f.SetRunState(store.Paused); err != nil {
		t.Fatal(err)
	}
	f.expect("2a", state.Ready, "")
	eventually(t, "one launch only", f.run.did("launch 1a"))
}

func TestFailedCheckGoesBackToTheAgent(t *testing.T) {
	f := online(t, testPlan)
	f.run.result = runner.CheckResult{ExitCode: 1, Summary: "2 tests failed"}
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	f.started("1a", "s1")
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1a").TmuxName != "" })
	f.fire("1a", state.Event{Kind: state.DoneReported, Verify: true})
	f.expect("1a", state.Failed, state.ReasonVerifyFailed)
	f.expect("1b", state.Blocked, "")
	if v := f.view("1a"); v.LastVerify == nil || v.LastVerify.Summary != "2 tests failed" {
		t.Errorf("%+v", v.LastVerify)
	}
	retry := state.Event{Kind: state.UserAction, Action: state.Retry}
	f.fire("1a", retry)
	f.expect("1a", state.Running, "")
	eventually(t, "the message", func() bool {
		f.run.mu.Lock()
		defer f.run.mu.Unlock()
		return slices.Contains(f.run.calls, "send 1a") && strings.Contains(f.run.texts[0], "last line") && strings.Contains(f.run.texts[0], "Command: true")
	})

	// The same with a closed terminal opens a new session.
	f.fire("1a", state.Event{Kind: state.DoneReported, Verify: true})
	f.expect("1a", state.Failed, state.ReasonVerifyFailed)
	f.run.set(func() { clear(f.run.alive); f.run.calls = nil })
	f.fire("1a", retry)
	eventually(t, "a new session", f.run.did("launch 1a"))
}

func TestLaunchFailure(t *testing.T) {
	f := online(t, testPlan)
	f.run.fail = errors.New("tmux is not installed")
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Ready, state.ReasonLaunchFailed)
	f.expect("2a", state.Ready, state.ReasonLaunchFailed)
	if e := f.view("1a").LastEvent; e == nil || e.Summary != "tmux is not installed" {
		t.Errorf("%+v", e)
	}
	f.run.set(func() { f.run.fail = nil })
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.Start})
	f.expect("1a", state.Ready, state.ReasonLaunching)
}

func TestStopDuringLaunch(t *testing.T) {
	f := online(t, testPlan)
	f.run.block = make(chan struct{})
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.Start})
	eventually(t, "the launch", f.run.did("launch 1a"))
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.Stop})
	eventually(t, "the kill", f.run.did("launch 1a", "kill 1a"))
	f.expect("1a", state.Ready, state.ReasonStopped)
}

func TestRerunIgnoresTheOldSession(t *testing.T) {
	f := online(t, testPlan)
	f.started("1a", "old")
	f.fire("1a", state.Event{Kind: state.DoneReported})
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.MarkDone})
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.Rerun})
	eventually(t, "the launch", f.run.did("launch 1a"))
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1a").TmuxName != "" })
	f.post(delivery{"claude", "bye", "1a", sample(t, "claude/session_end", map[string]any{"session_id": "old"})})
	f.expect("1a", state.Running, "")
	f.replayMatches()
}

func TestRestartFindsDeadSessions(t *testing.T) {
	f := online(t, testPlan)
	for _, key := range []string{"1a", "2a"} {
		f.fire(key, state.Event{Kind: state.UserAction, Action: state.Start})
	}
	for _, key := range []string{"1a", "2a"} {
		eventually(t, "the workspace", func() bool { return mustTask(t, f, key).TmuxName != "" })
		f.fire(key, state.Event{Kind: state.SessionStarted})
	}
	dead := mustTask(t, f, "2a").TmuxName
	f.Close()
	f.run.set(func() { delete(f.run.alive, dead) })
	f.reopen()
	f.quietStart()
	f.expect("2a", state.Waiting, state.ReasonSessionClosed)
	f.expect("1a", state.Running, "")
}

func TestRestartRepeatsACheckThatWasCutOff(t *testing.T) {
	f := online(t, testPlan)
	f.run.block = make(chan struct{})
	f.started("1a", "s1")
	f.fire("1a", state.Event{Kind: state.DoneReported, Verify: true})
	eventually(t, "the check", f.run.did("verify true"))
	f.Close()
	f.run.set(func() { f.run.block = nil })
	f.reopen()
	f.expect("1a", state.Verifying, "")
	f.quietStart()
	f.expect("1a", state.Done, "")
}

func TestEditedPlanKeepsRunning(t *testing.T) {
	f := online(t, testPlan)
	var opened string
	f.Engine.opts.OpenFile = func(path string) error { opened = path; return nil }
	if err := f.EditPlan(); err != nil || opened != f.repo+"/kule.yaml" {
		t.Fatal(opened, err)
	}
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	f.started("1a", "s1")
	write(t, opened, "phases: [")
	eventually(t, "the problem", func() bool { return f.snap().Problem != nil })

	// The last good plan carries on while the file is broken.
	f.fire("1a", state.Event{Kind: state.DoneReported, Verify: true})
	f.expect("1b", state.Ready, state.ReasonLaunching)
	write(t, opened, testPlan+"      - {id: 2b, title: New, agent: codex, prompt: do it}\n")
	eventually(t, "the new task", func() bool { return f.snap().Problem == nil && f.snap().Plan.TotalCount == 4 })
	f.expect("1a", state.Done, "")
	f.expect("1b", state.Ready, state.ReasonLaunching)
}

func (r *fakeRunner) OpenTerminal(_ context.Context, j runner.Job, terminal string) error {
	r.note("terminal "+terminal, j)
	return nil
}

func (r *fakeRunner) Diff(_ context.Context, project, worktree, base, branch string) (string, error) {
	return strings.Join([]string{"diff", base, branch}, " "), nil
}

func (r *fakeRunner) Has(program string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.lacks[program]
}

func (r *fakeRunner) ShellPath() string { return "/usr/bin" }

func (r *fakeRunner) SetAside(_ context.Context, j runner.Job, _ string) error {
	r.note("aside", j)
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.asideErr
}

func TestTasksStartFromTheBaseOfThePlan(t *testing.T) {
	f := online(t, strings.Replace(testPlan, "max_parallel: 2", "max_parallel: 1, base: gelistirme", 1))
	if err := f.SetRunState(store.Running); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the first launch", f.run.did("launch 1a"))
	if j := f.run.jobs[0]; j.Base != "" || j.PlanBase != "gelistirme" {
		t.Errorf("%+v", j)
	}
	// The base follows the file.
	f.edit("max_parallel: 2", "max_parallel: 1, base: yeni")
	if p, err := f.store.Plan(mustTask(t, f, "1a").PlanID); err != nil || p.Base != "yeni" {
		t.Errorf("%+v %v", p, err)
	}
}

func (r *fakeRunner) Output(_ context.Context, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.printed = append(r.printed, strings.Join(args, " "))
	if r.prints == "" {
		return "", errors.New("not installed")
	}
	return r.prints, nil
}

func (r *fakeRunner) Talk(_ context.Context, text, mark string, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.talks, nil
}

func (r *fakeRunner) Ask(ctx context.Context, dir, text string, args ...string) (string, error) {
	r.mu.Lock()
	r.asked = append(r.asked, text)
	r.askArgs = append(r.askArgs, args)
	answer := r.answers
	r.mu.Unlock()
	if answer == nil {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return answer(dir, text)
}

func (r *fakeRunner) argsOfAll() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.askArgs)
}

func (r *fakeRunner) lastArgs() []string {
	all := r.argsOfAll()
	return all[len(all)-1]
}

func TestLaunchIsNotTakenForDeadWhileItStarts(t *testing.T) {
	f := online(t, testPlan)
	id := mustTask(t, f, "1a").ID
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				if err := f.findDead(); err != nil {
					t.Error(err)
					return
				}
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	for range 15 {
		if _, err := f.emit(id, state.Event{Kind: state.UserAction, Action: state.Start}); err != nil {
			t.Fatal(err)
		}
		eventually(t, "the launch to end", func() bool {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.launching[id] == nil
		})
		if x := mustTask(t, f, "1a"); x.State.Reason == state.ReasonLaunchFailed {
			t.Fatalf("a session that was starting was taken for dead: %+v", x.State)
		}
		if _, err := f.emit(id, state.Event{Kind: state.UserAction, Action: state.Reset}); err != nil {
			t.Fatal(err)
		}
		if err := f.store.SetWorkspace(id, "", "", "", ""); err != nil { // as before the first start
			t.Fatal(err)
		}
	}
}
