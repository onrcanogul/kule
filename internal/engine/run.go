package engine

import (
	"context"
	"errors"
	"maps"
	"os"
	"time"

	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/runner"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// Runner is what the engine needs from internal/runner. Tests replace it.
type Runner interface {
	Launch(ctx context.Context, j runner.Job) (runner.Workspace, error)
	SendPrompt(ctx context.Context, j runner.Job, text string) (w runner.Workspace, opened bool, err error)
	Kill(ctx context.Context, j runner.Job) error
	SetAside(ctx context.Context, j runner.Job, worktree string) error
	Sessions(ctx context.Context) (map[string]bool, error)
	Verify(ctx context.Context, project string, c runner.Check) (runner.CheckResult, error)
	CancelVerify(taskID int64)
	OpenTerminal(ctx context.Context, j runner.Job, terminal string) error
	Has(program string) bool
	// Output runs a program of the user's and returns what it prints.
	Output(ctx context.Context, args ...string) (string, error)
	// Ask does the same in a folder, with text on the standard input.
	Ask(ctx context.Context, dir, text string, args ...string) (string, error)
	// Talk keeps a program open after writing text to it and returns the first
	// line it prints that contains mark.
	Talk(ctx context.Context, text, mark string, args ...string) (string, error)
	ShellPath() string
	Diff(ctx context.Context, project, worktree, base, branch string) (string, error)
}

const (
	sessionStep  = 15 * time.Second // how often tmux is asked which sessions live
	failureLines = 40               // of verify output sent back to the agent
	failureBytes = 8 << 10
)

// schedule starts and queues tasks of a plan as far as its settings allow.
func (e *Engine) schedule(planID int64) {
	e.scheduling.Lock()
	defer e.scheduling.Unlock()
	if err := e.decide(planID); err != nil {
		e.log.Error("schedule", "plan", planID, "error", err)
	}
}

func (e *Engine) decide(planID int64) error {
	if e.ctx.Err() != nil {
		return nil
	}
	plan, err := e.store.Plan(planID)
	if err != nil {
		return err
	}
	if pending, err := e.pendingCommands(planID); err != nil || len(pending) > 0 || plan.Changed {
		return err
	}
	tasks, err := e.store.Tasks(planID)
	if err != nil {
		return err
	}
	for _, d := range runner.Decide(plan, tasks) {
		ev := state.Event{Kind: state.SlotQueued}
		switch d.Move {
		case runner.MoveLaunch:
			ev = state.Event{Kind: state.UserAction, Action: state.Start, Summary: string(snapshot.ActionStartNow)}
		case runner.MoveRelease:
			ev = state.Event{Kind: state.SlotReleased}
		}
		if _, err := e.emit(d.Task.ID, ev); err != nil {
			return err
		}
	}
	return nil
}

// job collects what the runner has to know about a task.
func (e *Engine) job(t store.Task) (runner.Job, error) {
	plan, err := e.store.Plan(t.PlanID)
	if err != nil {
		return runner.Job{}, err
	}
	project, err := e.projectByID(plan.ProjectID)
	if err != nil {
		return runner.Job{}, err
	}
	tasks, err := e.store.Tasks(t.PlanID)
	if err != nil {
		return runner.Job{}, err
	}
	base := ""
	branches := map[string]string{}
	for _, x := range tasks {
		branches[x.Key] = x.Branch
	}
	for _, x := range tasks {
		if x.ID == t.ID && len(x.Needs) > 0 {
			base = branches[x.Needs[0]]
		}
	}
	e.mu.Lock()
	cfg := e.cfg
	e.mu.Unlock()
	return runner.Job{
		Project: project.Path, Plan: plan.Name, PlanID: plan.ID, TaskID: t.ID, Key: t.Key, Title: t.Title, Prompt: t.Prompt,
		Verify: t.VerifyCmd, Agent: t.Agent, Branch: t.Branch, Base: base, PlanBase: plan.Base, Tmux: t.TmuxName, Command: cfg.Agents[t.Agent].Command, Wait: cfg.PermissionWait,
	}, nil
}

// launch opens a session for a task that the state machine already counts as
// started, and reports back when that does not work.
func (e *Engine) launch(t store.Task) {
	e.open(t, func(ctx context.Context, r Runner, j runner.Job) (runner.Workspace, bool, error) {
		if err := e.store.EndTaskSessions(t.ID, e.now()); err != nil {
			return runner.Workspace{}, false, err
		}
		w, err := r.Launch(ctx, j)
		return w, true, err
	})
}

// sendFailure hands the output of the last check to the agent.
func (e *Engine) sendFailure(t store.Task) {
	text := i18n.T("The check command failed. Find the problem, fix it and report again when you are done: kulectl task done")
	run, err := e.store.LastVerify(t.ID)
	if err == nil {
		if tail, err := runner.Tail(run.LogPath, failureLines, failureBytes); err == nil {
			text += "\n\n" + i18n.T("Command: %s\nEnd of the output:\n%s", run.Command, tail)
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		e.log.Error("last check", "task", t.Key, "error", err)
	}
	e.open(t, func(ctx context.Context, r Runner, j runner.Job) (runner.Workspace, bool, error) {
		return r.SendPrompt(ctx, j, text)
	})
}

// inOrder runs session work of one task strictly one after the other, so that
// "stop, then start again" never ends with the new session being killed.
func (e *Engine) inOrder(taskID int64, fn func()) {
	done := make(chan struct{})
	e.mu.Lock()
	previous := e.last[taskID]
	e.last[taskID] = done
	e.mu.Unlock()
	e.background(func() {
		defer close(done)
		if previous != nil {
			<-previous
		}
		fn()
	})
}

// interrupt cuts short whatever would keep a stop from taking effect at once.
func (e *Engine) interrupt(taskID int64) {
	e.mu.Lock()
	if cancel := e.launching[taskID]; cancel != nil {
		cancel() // the launch cleans up after itself
	}
	e.mu.Unlock()
	e.background(func() {
		if r, err := e.runner(); err == nil {
			r.CancelVerify(taskID)
		}
	})
}

// open runs one session-opening step and records where the task runs now.
func (e *Engine) open(t store.Task, step func(context.Context, Runner, runner.Job) (runner.Workspace, bool, error)) {
	ctx, cancel := context.WithCancel(e.ctx)
	defer cancel()
	e.mu.Lock()
	e.launching[t.ID] = cancel
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.launching, t.ID)
		e.mu.Unlock()
	}()
	err := func() error {
		r, err := e.runner()
		if err != nil {
			return err
		}
		j, err := e.job(t)
		if err != nil {
			return err
		}
		w, opened, err := step(ctx, r, j)
		if err != nil || !opened {
			return err
		}
		e.mu.Lock()
		e.opened[t.ID] = e.now()
		e.mu.Unlock()
		return e.store.SetWorkspace(t.ID, w.Branch, w.Base, w.Path, w.Tmux)
	}()
	if err == nil {
		return
	}
	e.log.Error("session not opened", "task", t.Key, "error", err)
	applied, applyErr := e.emit(t.ID, state.Event{Kind: state.LaunchFailed, Summary: state.OneLine(err.Error(), 300)})
	if applyErr != nil {
		e.log.Error("failed launch not recorded", "task", t.Key, "error", applyErr)
		return
	}
	if applied.Task.State.Reason == state.ReasonLaunchFailed && applied.Before.Reason != state.ReasonLaunchFailed {
		e.send(applied.Task, i18n.T("%s could not start", t.Key), or(err.Error(), t.Title), config.NotifyAttention)
	}
}

// kill closes whatever the task has running.
func (e *Engine) kill(t store.Task) {
	r, err := e.runner()
	if err != nil {
		e.log.Error("session not closed", "task", t.Key, "error", err)
		return
	}
	j, err := e.job(t)
	if err == nil {
		err = errors.Join(e.store.EndTaskSessions(t.ID, e.now()), r.Kill(e.ctx, j))
	}
	if err != nil {
		e.log.Error("session not closed", "task", t.Key, "error", err)
	}
}

// verify runs the task's check and reports the outcome.
func (e *Engine) verify(t store.Task) {
	res, err := e.check(t)
	switch {
	case errors.Is(err, runner.ErrCheckCancelled):
		return // stopped by the user, or kule is closing and will run it again
	case err != nil:
		e.log.Error("check", "task", t.Key, "error", err)
	}
	ev := state.Event{Kind: state.VerifyPassed, Summary: res.Summary}
	if res.ExitCode != 0 {
		ev.Kind = state.VerifyFailed
	}
	if _, err := e.emit(t.ID, ev); err != nil {
		e.log.Error("check result not recorded", "task", t.Key, "error", err)
	}
}

func (e *Engine) check(t store.Task) (runner.CheckResult, error) {
	failed := func(err error) (runner.CheckResult, error) {
		return runner.CheckResult{ExitCode: -1, Summary: state.OneLine(i18n.T("could not run: %s", err), 200)}, err
	}
	if err := e.mustBeTrusted(t.PlanID); err != nil {
		return failed(err)
	}
	r, err := e.runner()
	if err != nil {
		return failed(err)
	}
	j, err := e.job(t)
	if err != nil {
		return failed(err)
	}
	e.mu.Lock()
	timeout := e.cfg.VerifyTimeout
	e.mu.Unlock()
	now := e.now()
	c := runner.Check{TaskID: t.ID, Dir: j.Project, Command: t.VerifyCmd, Log: runner.CheckLog(j.Project, t.Key, now), Timeout: timeout}
	if info, err := os.Stat(t.Worktree); err == nil && info.IsDir() {
		c.Dir = t.Worktree
	}
	id, err := e.store.StartVerify(store.VerifyRun{TaskID: t.ID, Command: c.Command, LogPath: c.Log, StartedAt: now})
	if err != nil {
		return failed(err)
	}
	if _, err := e.emit(t.ID, state.Event{Kind: state.VerifyStarted, Summary: c.Command}); err != nil {
		return failed(err)
	}
	res, err := r.Verify(e.ctx, j.Project, c)
	for errors.Is(err, runner.ErrCheckRunning) { // a stopped one is still going down
		select {
		case <-e.ctx.Done():
			return res, runner.ErrCheckCancelled
		case <-time.After(50 * time.Millisecond):
		}
		res, err = r.Verify(e.ctx, j.Project, c)
	}
	if errors.Is(err, runner.ErrCheckCancelled) {
		return res, err
	}
	if err != nil {
		res, _ = failed(err)
	}
	return res, errors.Join(err, e.store.FinishVerify(id, res.ExitCode, res.Summary, e.now()))
}

// resume picks up after a restart: checks that were cut off run again, dead
// sessions are noticed and free slots are filled.
func (e *Engine) resume() {
	plans, err := e.store.Plans()
	if err != nil {
		e.log.Error("resume", "error", err)
		return
	}
	for _, p := range plans {
		tasks, err := e.store.Tasks(p.ID)
		if err != nil {
			e.log.Error("resume", "plan", p.Name, "error", err)
			continue
		}
		for _, t := range tasks {
			if t.State.Status == state.Verifying {
				e.background(func() { e.verify(t) })
			}
		}
	}
	e.reconcile()
	for _, p := range plans {
		e.schedule(p.ID)
	}
}

func (e *Engine) watchSessions() {
	tick := time.NewTicker(sessionStep)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
			e.reconcile()
		}
	}
}

// reconcile finds tasks whose tmux session is gone although no hook said so.
// Sessions opened outside kule have no tmux name and are left alone.
func (e *Engine) reconcile() {
	if err := e.findDead(); err != nil && e.ctx.Err() == nil {
		e.log.Error("sessions", "error", err)
	}
	e.keepSheets()
}

func (e *Engine) findDead() error {
	open, err := e.withSessions()
	if err != nil || len(open) == 0 {
		return err
	}
	r, err := e.runner()
	if err != nil {
		return err
	}
	alive, err := r.Sessions(e.ctx)
	if err != nil {
		return err
	}
	for _, t := range open {
		if alive[t.TmuxName] {
			continue
		}
		ev := state.Event{Kind: state.SessionEnded, Summary: i18n.T("the session was closed")}
		if t.State.Status == state.Ready {
			ev = state.Event{Kind: state.LaunchFailed, Summary: i18n.T("the session closed while opening")}
		}
		if err := e.store.EndTaskSessions(t.ID, e.now()); err != nil {
			return err
		}
		if _, err := e.emit(t.ID, ev); err != nil {
			return err
		}
	}
	return nil
}

// withSessions lists the tasks that should have a session and are not being
// opened right now. The marks are read first: a task that finishes opening
// meanwhile is left for the next look.
func (e *Engine) withSessions() ([]store.Task, error) {
	e.starting.Lock()
	defer e.starting.Unlock()
	e.mu.Lock()
	launching := maps.Clone(e.launching)
	e.mu.Unlock()
	plans, err := e.store.Plans()
	if err != nil {
		return nil, err
	}
	var open []store.Task
	for _, p := range plans {
		tasks, err := e.store.Tasks(p.ID)
		if err != nil {
			return nil, err
		}
		for _, t := range tasks {
			starts := t.State.Status == state.Ready && t.State.Reason == state.ReasonLaunching
			session := t.State.Status == state.Running || t.State.Status == state.Waiting && t.State.Reason != state.ReasonSessionClosed
			if launching[t.ID] == nil && (starts || session && t.TmuxName != "") {
				open = append(open, t)
			}
		}
	}
	return open, nil
}
