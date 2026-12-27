package engine

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// finishFirst runs 1a to its end and stops the plan from going on.
func finishFirst(t *testing.T) *fixture {
	t.Helper()
	f := online(t, testPlan)
	f.act("1a", snapshot.ActionStartNow)
	eventually(t, "the launch", f.run.did("launch 1a"))
	f.started("1a", "s1")
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1a").Branch != "" })
	f.fire("1a", state.Event{Kind: state.DoneReported})
	f.fire("1a", state.Event{Kind: state.UserAction, Action: state.MarkDone})
	return f
}

func (f *fixture) edit(from, to string) {
	f.t.Helper()
	text := strings.ReplaceAll(testPlan, from, to)
	if text == testPlan {
		f.t.Fatalf("%q is not in the plan", from)
	}
	write(f.t, f.repo+"/kule.yaml", text)
	eventually(f.t, "the edit", func() bool { return f.reloadIfChanged() == nil && f.snap().Problem == nil })
}

func TestNewPlanWithTheSameKeys(t *testing.T) {
	name, prompt := planLine(t, "name: "), planLine(t, "prompt: ")
	for title, c := range map[string]struct {
		from, to string
		asks     bool
	}{
		"renamed plan":  {name, name + " iki", true},
		"other prompt":  {prompt, "prompt: something else entirely", true},
		"other setting": {"max_parallel: 2", "max_parallel: 3", false},
	} {
		t.Run(title, func(t *testing.T) {
			f := finishFirst(t)
			f.edit(c.from, c.to)
			if f.snap().Plan.Changed != c.asks {
				t.Fatalf("changed = %v", !c.asks)
			}
			if !c.asks {
				return
			}
			// Nothing builds on the old work before the user has decided.
			if err := f.SetRunState(store.Running); !errors.Is(err, errPlanChanged) {
				t.Errorf("%v", err)
			}
			if err := f.Act("1b", snapshot.ActionStartNow, 0); !errors.Is(err, errPlanChanged) {
				t.Errorf("%v", err)
			}
			if err := f.Progress("keep"); err != nil || f.snap().Plan.Changed {
				t.Fatal(err)
			}
			f.expect("1a", state.Done, "")
		})
	}
}

// planLine is the first line of the test plan that holds what.
func planLine(t *testing.T, what string) string {
	t.Helper()
	i := strings.Index(testPlan, what)
	if i < 0 {
		t.Fatalf("%q is not in the plan", what)
	}
	rest := testPlan[i:]
	return rest[:strings.IndexAny(rest, ",}\n")]
}

func TestResetProgress(t *testing.T) {
	f := finishFirst(t)
	f.act("1b", snapshot.ActionStartNow) // still open when the user starts over
	f.started("1b", "s3")
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1b").TmuxName != "" })
	if err := f.Progress("ask"); err != nil || !f.snap().Plan.Changed {
		t.Fatal(err)
	}
	if err := f.Progress("reset"); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Ready, "")
	f.expect("1b", state.Blocked, "")
	for _, key := range []string{"1a", "1b"} {
		task := mustTask(t, f, key)
		if task.Branch != "" || task.Worktree != "" || task.TmuxName != "" {
			t.Errorf("%+v", task)
		}
		if v := f.view(key); v.LastVerify != nil || v.LastMessage != "" {
			t.Errorf("%+v", v)
		}
		if !slices.Contains(f.run.calls, "aside "+key) {
			t.Errorf("the worktree of %s is still in the way", key)
		}
	}
	if s := f.snap(); s.Plan.Changed || s.Plan.RunState != store.Idle || s.Plan.StartedAt != "" || s.Plan.DoneCount != 0 {
		t.Errorf("%+v", s.Plan)
	}
	f.replayMatches()

	// A worktree that cannot be put aside keeps the progress.
	f.act("1a", snapshot.ActionStartNow)
	f.started("1a", "s4")
	f.run.set(func() { f.run.asideErr = errors.New("kilitli") })
	if err := f.Progress("reset"); err == nil || !strings.Contains(err.Error(), "1a") {
		t.Errorf("%v", err)
	}
	if !f.snap().Plan.Changed {
		t.Error("the question must stay open")
	}
}

func TestRemoveProjectWithOpenSessions(t *testing.T) {
	f := online(t, testPlan)
	f.started("1a", "s1")
	if err := f.RemoveProject(f.repo); err == nil || !strings.Contains(err.Error(), "1a") {
		t.Fatalf("%v", err)
	}
	f.act("1a", snapshot.ActionStop)
	if err := f.RemoveProject(f.repo); err != nil {
		t.Fatal(err)
	}
}
