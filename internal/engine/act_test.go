package engine

import (
	"os"
	"slices"
	"strings"
	"testing"

	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// TestPossible is the "which action when" table; it covers every button in
// docs/06-interface.md.
func TestPossible(t *testing.T) {
	all := []snapshot.ActionID{
		snapshot.ActionAllow, snapshot.ActionDeny, snapshot.ActionAskInTerminal, snapshot.ActionRunVerify,
		snapshot.ActionOpenDiff, snapshot.ActionRetry, snapshot.ActionOpenLog, snapshot.ActionOpenTerminal,
		snapshot.ActionRestart, snapshot.ActionStop, snapshot.ActionStartNow, snapshot.ActionChangeAgent,
		snapshot.ActionMarkDone, snapshot.ActionRerun,
	}
	look := "openDiff openLog openTerminal"
	for _, c := range []struct {
		status state.Status
		reason string
		want   string
	}{
		{state.Blocked, "", "startNow changeAgent openDiff openLog"},
		{state.Ready, "", "startNow changeAgent openDiff openLog"},
		{state.Queued, "", "startNow changeAgent openDiff openLog"},
		{state.Ready, state.ReasonStopped, "startNow changeAgent openDiff openLog"},
		{state.Ready, state.ReasonLaunchFailed, "startNow changeAgent openDiff openLog"},
		{state.Ready, state.ReasonLaunching, "stop " + look},
		{state.Running, "", "stop " + look},
		{state.Verifying, "", "stop " + look},
		{state.Waiting, state.ReasonPermission, "allow deny askInTerminal runVerify markDone stop " + look},
		{state.Waiting, state.ReasonPermissionTerminal, "runVerify markDone stop " + look},
		{state.Waiting, state.ReasonTurnEnded, "runVerify markDone stop " + look},
		{state.Waiting, state.ReasonSessionClosed, "restart runVerify markDone stop " + look},
		{state.Waiting, state.ReasonNoSignal, "runVerify markDone stop " + look},
		{state.Review, "", "runVerify markDone " + look},
		{state.Failed, state.ReasonVerifyFailed, "retry markDone " + look},
		{state.Done, "", "rerun " + look},
	} {
		task := store.Task{VerifyCmd: "make", TmuxName: "x", Worktree: "/w", State: state.TaskState{Status: c.status, Reason: c.reason}}
		want := strings.Fields(c.want)
		for _, a := range all {
			if err := possible(task, a); (err == nil) != slices.Contains(want, string(a)) {
				t.Errorf("%s/%s %s: %v", c.status, c.reason, a, err)
			}
		}
	}
	outside := store.Task{State: state.TaskState{Status: state.Failed}}
	for _, a := range []snapshot.ActionID{snapshot.ActionRetry, snapshot.ActionOpenTerminal} {
		if err := possible(outside, a); err == nil || !strings.Contains(err.Error(), "outside kule") {
			t.Errorf("%s: %v", a, err)
		}
	}
	outside.State.Status = state.Review
	if possible(outside, snapshot.ActionRunVerify) == nil {
		t.Error("there is no command to run")
	}
	if possible(outside, "nonsense") == nil {
		t.Error("unknown action accepted")
	}
}

func (f *fixture) act(key string, action snapshot.ActionID) {
	f.t.Helper()
	if err := f.Act(key, action, 0); err != nil {
		f.t.Fatalf("%s %s: %v", key, action, err)
	}
}

func TestActionsReachTheRunner(t *testing.T) {
	f := online(t, testPlan)
	f.act("1a", snapshot.ActionStartNow)
	if f.Act("1a", snapshot.ActionStartNow, 0) == nil {
		t.Error("a second start must be refused")
	}
	eventually(t, "the launch", f.run.did("launch 1a"))
	f.started("1a", "s1")
	eventually(t, "the workspace", func() bool { return mustTask(t, f, "1a").TmuxName != "" })
	f.act("1a", snapshot.ActionOpenTerminal)
	if text, err := f.TaskText("1a", "diff"); err != nil || text != "diff main task/1a-first" {
		t.Errorf("%q %v", text, err)
	}
	if _, err := f.TaskText("1a", "log"); err == nil {
		t.Error("no check ran yet")
	}
	f.act("1a", snapshot.ActionStop)
	f.expect("1a", state.Ready, state.ReasonStopped)
	f.act("1a", snapshot.ActionStartNow)
	eventually(t, "everything in order", f.run.did("launch 1a", "terminal Terminal 1a", "kill 1a", "launch 1a"))
	if task := mustTask(t, f, "1a"); task.Worktree == "" || task.Branch == "" {
		t.Error("stopping must keep the worktree")
	}

	f.started("1a", "s2")
	f.fire("1a", state.Event{Kind: state.TurnCompleted})
	f.act("1a", snapshot.ActionRunVerify)
	f.expect("1a", state.Done, "")
	if text, err := f.TaskText("1a", "log"); err != nil || text != "line\nlast line" {
		t.Errorf("%q %v", text, err)
	}
	f.act("1a", snapshot.ActionRerun)
	f.expect("1a", state.Running, "")
	f.replayMatches()
}

func TestChangeAgent(t *testing.T) {
	f := online(t, testPlan)
	before, err := os.ReadFile(f.repo + "/kule.yaml")
	if err != nil {
		t.Fatal(err)
	}
	f.act("1a", snapshot.ActionChangeAgent)
	if v := f.view("1a"); v.Agent != "codex" {
		t.Error(v.Agent)
	}
	if after, _ := os.ReadFile(f.repo + "/kule.yaml"); string(after) != string(before) {
		t.Error("the plan file changed")
	}
	f.act("1a", snapshot.ActionChangeAgent)
	if v := f.view("1a"); v.Agent != "claude" {
		t.Error(v.Agent)
	}
}
