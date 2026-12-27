package runner

import (
	"kule/internal/state"
	"kule/internal/store"
)

// Move is what the scheduler wants done with a task.
type Move string

const (
	MoveLaunch  Move = "launch"
	MoveQueue   Move = "queue"
	MoveRelease Move = "release" // out of the queue, back to ready
)

// Decision is one step of a scheduling round.
type Decision struct {
	Task store.Task
	Move Move
}

// Decide applies the scheduler rules in docs/04-durum-makinesi.md. tasks must
// be in phase and position order, as store.Tasks returns them.
func Decide(p store.Plan, tasks []store.Task) []Decision {
	free := p.MaxParallel
	for _, t := range tasks {
		if state.Occupies(t.State) {
			free--
		}
	}
	active := p.RunState == store.Running && p.AutoAdvance
	var out []Decision
	for _, t := range tasks {
		queued := t.State.Status == state.Queued
		switch {
		case !queued && (t.State.Status != state.Ready || t.State.Reason != ""):
			// Not startable, or it waits for the user to start it again.
		case !active && queued:
			out = append(out, Decision{t, MoveRelease})
		case !active:
		case free > 0:
			free--
			out = append(out, Decision{t, MoveLaunch})
		case !queued:
			out = append(out, Decision{t, MoveQueue})
		}
	}
	return out
}
