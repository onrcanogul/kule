package store

import (
	"testing"

	"kule/internal/plan"
	"kule/internal/state"
)

func parse(t *testing.T, tasks string) *plan.Plan {
	t.Helper()
	p, err := plan.Parse("kule.yaml", []byte("version: 1\nname: p\nsettings: {max_parallel: 2}\nphases:\n - id: 1\n   tasks:\n"+tasks))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSyncPlanKeepsState(t *testing.T) {
	s := open(t)
	project, _ := s.AddProject("p", "/p", t0)
	sync := func(tasks string) (Plan, map[string]Task) {
		t.Helper()
		row, err := s.SyncPlan(project.ID, parse(t, tasks), t0)
		if err != nil {
			t.Fatal(err)
		}
		list, err := s.Tasks(row.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]Task{}
		for _, task := range list {
			out[task.Key] = task
		}
		return row, out
	}
	row, got := sync("    - {id: a, title: A, prompt: x}\n    - {id: b, title: B, prompt: x}\n    - {id: c, title: C, prompt: x}\n")
	if got["a"].State.Status != state.Ready || got["b"].State.Status != state.Blocked || row.MaxParallel != 2 {
		t.Fatalf("first sync: %+v", got)
	}
	for _, ev := range []state.Event{{Kind: state.SessionStarted}, {Kind: state.DoneReported}, {Kind: state.UserAction, Action: state.MarkDone}} {
		if _, err := s.Apply(got["a"].ID, ev, EventRow{ReceivedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	s.SetMaxParallel(row.ID, 5)

	// b leaves the file, d arrives, a is renamed.
	row, after := sync("    - {id: a, title: A2, prompt: x}\n    - {id: c, title: C, prompt: x}\n    - {id: d, title: D, prompt: x}\n")
	if after["a"].State.Status != state.Done || after["a"].Title != "A2" || after["a"].ID != got["a"].ID {
		t.Fatalf("finished task changed: %+v", after["a"])
	}
	if _, ok := after["b"]; ok || after["c"].State.Status != state.Ready || after["d"].State.Status != state.Blocked {
		t.Fatalf("second sync: %+v", after)
	}
	if row.MaxParallel != 5 {
		t.Fatalf("UI setting lost: %d", row.MaxParallel)
	}
	if b, err := s.TaskByKey(row.ID, "b"); err != nil || !b.Removed {
		t.Fatalf("removed task: %+v, %v", b, err)
	}

	// c now depends on an unfinished task again.
	_, last := sync("    - {id: a, title: A, prompt: x}\n    - {id: d, title: D, prompt: x, needs: []}\n    - {id: c, title: C, prompt: x}\n")
	if last["c"].State.Status != state.Blocked || last["d"].State.Status != state.Ready {
		t.Fatalf("third sync: %+v", last)
	}
}
