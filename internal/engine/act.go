package engine

import (
	"context"
	"errors"
	"slices"
	"time"

	"kule/internal/agents"
	"kule/internal/collector"
	"kule/internal/i18n"
	"kule/internal/runner"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

var errNotNow = i18n.Err("not possible for this task right now")

// transitions are the actions that go through the state machine.
var transitions = map[snapshot.ActionID]state.Action{
	snapshot.ActionStartNow:  state.Start,
	snapshot.ActionStop:      state.Stop,
	snapshot.ActionRetry:     state.Retry,
	snapshot.ActionRestart:   state.Restart,
	snapshot.ActionRerun:     state.Rerun,
	snapshot.ActionRunVerify: state.RunVerify,
	snapshot.ActionMarkDone:  state.MarkDone,
}

// answers are the actions that settle an open permission request.
var answers = map[snapshot.ActionID]collector.Decision{
	snapshot.ActionAllow:         collector.Allow,
	snapshot.ActionDeny:          collector.Deny,
	snapshot.ActionAskInTerminal: collector.Ask,
}

// possible reports why an action makes no sense for a task, or nil.
func possible(t store.Task, action snapshot.ActionID) error {
	started := !slices.Contains([]state.Status{state.Blocked, state.Ready, state.Queued}, t.State.Status)
	launching := t.State.Reason == state.ReasonLaunching
	if to, ok := transitions[action]; ok {
		switch {
		case state.Match(t.State, state.Event{Kind: state.UserAction, Action: to}) == nil:
			return errNotNow
		case action == snapshot.ActionRunVerify && t.VerifyCmd == "":
			return i18n.Err("this task has no check command")
		case action == snapshot.ActionRetry && t.Worktree == "":
			return i18n.Err("this task was opened outside kule. give the output to the agent there or mark it as done")
		}
		return nil
	}
	if _, ok := answers[action]; ok {
		if t.State.Status != state.Waiting || t.State.Reason != state.ReasonPermission {
			return errNotNow
		}
		return nil
	}
	switch action {
	case snapshot.ActionOpenTerminal:
		if !started && !launching {
			return errNotNow
		}
		if t.TmuxName == "" && !launching {
			return i18n.Err("this session was opened outside kule, look at its own terminal")
		}
	case snapshot.ActionOpenDiff, snapshot.ActionOpenLog:
		if !started && t.Worktree == "" {
			return errNotNow
		}
	case snapshot.ActionChangeAgent:
		if started || launching {
			return i18n.Err("the agent of a started task cannot be changed")
		}
	default:
		return i18n.Err("unknown action")
	}
	return nil
}

// Act performs a user action on a task. permission is the id of the request
// that was on screen when the user answered it; other actions ignore it.
func (e *Engine) Act(key string, action snapshot.ActionID, permission int64) error {
	t, err := e.task(key)
	if err != nil {
		return err
	}
	if err := possible(t, action); err != nil {
		return err
	}
	if to, ok := transitions[action]; ok {
		if action != snapshot.ActionStop && action != snapshot.ActionMarkDone {
			if err := e.mustBeTrusted(t.PlanID); err != nil {
				return err
			}
		}
		if action == snapshot.ActionStartNow {
			if err := e.mustBeSettled(t.PlanID); err != nil {
				return err
			}
		}
		applied, err := e.emit(t.ID, state.Event{Kind: state.UserAction, Action: to, Summary: string(action)})
		if err == nil && applied.Effects == nil {
			return errNotNow // something else happened to the task in between
		}
		return err
	}
	if d, ok := answers[action]; ok {
		return e.answer(t.ID, d, permission)
	}
	switch action {
	case snapshot.ActionOpenTerminal:
		return e.openTerminal(t)
	case snapshot.ActionChangeAgent:
		return e.changeAgent(t)
	}
	return i18n.Err("this action is shown in the window")
}

func (e *Engine) openTerminal(t store.Task) error {
	r, err := e.runner()
	if err != nil {
		return err
	}
	j, err := e.job(t)
	if err != nil {
		return err
	}
	e.mu.Lock()
	terminal := e.cfg.Terminal
	e.mu.Unlock()
	ctx, cancel := context.WithTimeout(e.ctx, 10*time.Second)
	defer cancel()
	return r.OpenTerminal(ctx, j, terminal)
}

// changeAgent switches to the next agent. Only kule remembers it; the plan
// file stays as the user wrote it.
func (e *Engine) changeAgent(t store.Task) error {
	names := agents.Names()
	next := names[(slices.Index(names, t.Agent)+1)%len(names)]
	if err := e.store.SetAgent(t.ID, next); err != nil {
		return err
	}
	_, err := e.emit(t.ID, state.Event{Kind: state.UserAction, Summary: string(snapshot.ActionChangeAgent)})
	return err
}

const (
	maxText  = 2 << 20 // bytes shown in the viewer
	maxLines = 20_000
)

// TaskText returns the diff of a task or the output of its last check.
func (e *Engine) TaskText(key, kind string) (string, error) {
	action := map[string]snapshot.ActionID{"diff": snapshot.ActionOpenDiff, "log": snapshot.ActionOpenLog}[kind]
	t, err := e.task(key)
	if err != nil {
		return "", err
	}
	if err := possible(t, action); err != nil {
		return "", err
	}
	if action == snapshot.ActionOpenLog {
		run, err := e.store.LastVerify(t.ID)
		if errors.Is(err, store.ErrNotFound) {
			return "", i18n.Err("no check has run for this task yet")
		}
		if err != nil {
			return "", err
		}
		return runner.Tail(run.LogPath, maxLines, maxText)
	}
	r, err := e.runner()
	if err != nil {
		return "", err
	}
	j, err := e.job(t)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(e.ctx, 30*time.Second)
	defer cancel()
	text, err := r.Diff(ctx, j.Project, t.Worktree, t.Base, t.Branch)
	if len(text) > maxText {
		text = text[:maxText] + "\n… " + i18n.T("(the rest is not shown)")
	}
	return text, err
}
