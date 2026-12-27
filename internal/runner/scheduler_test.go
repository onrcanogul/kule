package runner

import (
	"fmt"
	"slices"
	"testing"

	"kule/internal/state"
	"kule/internal/store"
)

func TestDecide(t *testing.T) {
	running := store.Plan{RunState: store.Running, AutoAdvance: true, MaxParallel: 2}
	with := func(change func(*store.Plan)) store.Plan { p := running; change(&p); return p }
	for name, c := range map[string]struct {
		plan  store.Plan
		tasks []string // key status[/reason], in phase order
		want  []string
	}{
		"phase order, rest queued": {with(func(p *store.Plan) { p.MaxParallel = 1 }), []string{"1a ready", "1b blocked", "2a ready"}, []string{"launch 1a", "queue 2a"}},
		"fills free slots":         {running, []string{"1a running", "2a ready", "3a ready"}, []string{"launch 2a", "queue 3a"}},
		"queue moves up":           {running, []string{"1a done", "2a queued", "3a queued"}, []string{"launch 2a", "launch 3a"}},
		"stays queued":             {running, []string{"1a running", "1b waiting/permission", "2a queued"}, nil},
		"every slot holder counts": {running, []string{"1a verifying", "2a ready/launching", "3a ready"}, []string{"queue 3a"}},
		"review holds no slot":     {running, []string{"1a review", "2a failed", "3a ready", "4a ready"}, []string{"launch 3a", "launch 4a"}},
		"limit lowered":            {with(func(p *store.Plan) { p.MaxParallel = 1 }), []string{"1a running", "2a running", "3a ready"}, []string{"queue 3a"}},
		"paused":                   {with(func(p *store.Plan) { p.RunState = store.Paused }), []string{"1a running", "2a ready", "3a queued"}, []string{"release 3a"}},
		"not started":              {with(func(p *store.Plan) { p.RunState = store.Idle }), []string{"1a ready"}, nil},
		"auto advance off":         {with(func(p *store.Plan) { p.AutoAdvance = false }), []string{"1a ready", "2a queued"}, []string{"release 2a"}},
		"needs a person":           {running, []string{"1a ready/stopped", "2a ready/launch_failed", "3a ready"}, []string{"launch 3a"}},
		"dependents of a failure":  {running, []string{"1a failed", "1b blocked", "2a ready"}, []string{"launch 2a"}},
		"nothing to do":            {running, nil, nil},
	} {
		var tasks []store.Task
		for _, text := range c.tasks {
			var key, status, reason string
			fmt.Sscanf(text, "%s %s", &key, &status)
			if i := slices.Index([]byte(status), '/'); i >= 0 {
				status, reason = status[:i], status[i+1:]
			}
			tasks = append(tasks, store.Task{Key: key, State: state.TaskState{Status: state.Status(status), Reason: reason}})
		}
		var got []string
		for _, d := range Decide(c.plan, tasks) {
			got = append(got, string(d.Move)+" "+d.Task.Key)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}
