package engine

import (
	"errors"

	"kule/internal/i18n"
	"kule/internal/state"
	"kule/internal/store"
)

var errPlanChanged = i18n.Err("the plan has changed. choose what happens to the finished tasks first")

// mustBeSettled refuses new work while it is open whether the finished tasks
// belong to the plan as it reads now.
func (e *Engine) mustBeSettled(planID int64) error {
	plan, err := e.store.Plan(planID)
	if err == nil && plan.Changed {
		return errPlanChanged
	}
	return err
}

// Progress answers what becomes of the open plan's finished tasks: "keep"
// them, "reset" everything, or "ask" the user first.
func (e *Engine) Progress(choice string) error {
	_, row, err := e.current()
	if err != nil {
		return err
	}
	switch choice {
	case "ask":
		return e.store.SetPlanChanged(row.ID, true)
	case "keep":
		if err := e.store.SetPlanChanged(row.ID, false); err != nil {
			return err
		}
		e.schedule(row.ID)
		return nil
	case "reset":
		return e.reset(row)
	}
	return i18n.Err("invalid choice: %s", choice)
}

// reset closes the plan's sessions, moves its worktrees out of the way and
// starts every task over. Branches and uncommitted work survive.
func (e *Engine) reset(row store.Plan) error {
	if err := e.store.SetPlanChanged(row.ID, true); err != nil { // nothing new starts meanwhile
		return err
	}
	tasks, err := e.store.AllTasks(row.ID)
	if err != nil {
		return err
	}
	results := make(chan error, len(tasks))
	for _, t := range tasks {
		e.interrupt(t.ID)
		e.inOrder(t.ID, func() { results <- e.putAside(t.ID) })
	}
	for range tasks {
		select {
		case <-e.ctx.Done():
			return e.ctx.Err()
		case one := <-results:
			err = errors.Join(err, one)
		}
	}
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if _, err := e.emit(t.ID, state.Event{Kind: state.UserAction, Action: state.Reset, Summary: "reset"}); err != nil {
			return err
		}
	}
	return e.store.ForgetProgress(row.ID, e.now())
}

func (e *Engine) putAside(taskID int64) error {
	t, err := e.store.Task(taskID) // a launch may just have recorded its worktree
	if err != nil || t.Worktree == "" && t.TmuxName == "" {
		return err
	}
	r, err := e.runner()
	if err != nil {
		return err
	}
	j, err := e.job(t)
	if err != nil {
		return err
	}
	if err := errors.Join(e.store.EndTaskSessions(t.ID, e.now()), r.Kill(e.ctx, j), r.SetAside(e.ctx, j, t.Worktree)); err != nil {
		return i18n.Err("%s could not be reset: %w", t.Key, err)
	}
	return nil
}
