package engine

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"kule/internal/agents"
	"kule/internal/collector"
	"kule/internal/state"
	"kule/internal/store"
)

const self = collector.Self // agent name on events kule itself produces

// HandleEvent interprets one stored hook event: normalize, find the session
// and its task, run the state machine, perform the effects.
func (e *Engine) HandleEvent(in collector.Incoming) error {
	_, _, _, err := e.interpret(in, false)
	return err
}

// interpret returns the normalized event with its session and task; the task is
// zero when the session matches none. live means the agent waits for an answer:
// a request the user's rules allow then counts as resolved on arrival.
func (e *Engine) interpret(in collector.Incoming, live bool) (state.Event, store.Session, store.Task, error) {
	e.events.Lock() // events of one session must not overtake each other
	defer e.events.Unlock()

	row := store.EventRow{UID: store.RawUID(in.RawID), ReceivedAt: in.At, Agent: in.Agent}
	if in.Agent == self {
		ev, task, err := e.interpretDone(in, row)
		return ev, store.Session{}, task, err
	}
	ev, err := agents.All[in.Agent].Normalize(in.Body)
	if err != nil {
		e.log.Warn("unreadable hook payload", "raw", in.RawID, "agent", in.Agent, "error", err)
		row.Kind, row.Raw = string(state.Ignored), "{}"
		_, err := e.store.AppendEvent(row)
		return state.Event{Kind: state.Ignored}, store.Session{}, store.Task{}, err
	}
	if live {
		e.leaveListening(in.Agent, ev)
	}
	session, task, err := e.attach(in, &ev)
	if err != nil {
		return ev, session, task, err
	}
	row.SessionID = session.ID
	if live && ev.Kind == state.PermissionRequested {
		allowed, err := e.allowedByRule(in.Agent, ev, session, task)
		if err != nil {
			return ev, session, task, err
		}
		if allowed {
			ev.Kind, ev.Auto = state.PermissionResolved, true
		}
	}
	if ev.Kind == state.SessionEnded && session.ID != 0 {
		if err := e.store.EndSession(session.ID, in.At); err != nil {
			return ev, session, task, err
		}
	}
	if session.ID != 0 {
		status, reason := state.Watch(session.Status, session.Reason, ev.Kind)
		if busy := ev.Kind == state.ToolUsed || ev.Kind == state.PermissionResolved; busy && e.stillAsking(0, session.ID) {
			status, reason = session.Status, session.Reason // parallel work inside the agent
		}
		if err := e.store.SeeSession(session.ID, ev.Title, status, reason, in.At); err != nil {
			return ev, session, task, err
		}
	}
	if task.ID == 0 {
		row.Kind, row.Summary, row.Raw = string(ev.Kind), ev.Summary, "{}"
		_, err := e.store.AppendEvent(row)
		return ev, session, task, err
	}
	if ev, err = e.refine(ev, session, task); err != nil {
		return ev, session, task, err
	}
	applied, err := e.apply(task.ID, ev, row)
	if err != nil {
		return ev, session, task, err
	}
	e.perform(applied, ev, in.At)
	return ev, session, applied.Task, nil
}

// interpretDone handles `kulectl task done`.
func (e *Engine) interpretDone(in collector.Incoming, row store.EventRow) (state.Event, store.Task, error) {
	ev := state.Event{Kind: state.DoneReported}
	var body struct {
		Cwd string `json:"cwd"`
	}
	if err := json.Unmarshal(in.Body, &body); err != nil {
		return ev, store.Task{}, err
	}
	id, err := e.matchTask(in, body.Cwd)
	if err != nil {
		return ev, store.Task{}, err
	}
	if id == 0 {
		row.Kind, row.Raw = string(state.Ignored), "{}"
		_, err := e.store.AppendEvent(row)
		return ev, store.Task{}, errors.Join(collector.ErrNoTask, err)
	}
	task, err := e.store.Task(id)
	if err != nil {
		return ev, task, err
	}
	if ev, err = e.refine(ev, store.Session{}, task); err != nil {
		return ev, task, err
	}
	applied, err := e.apply(id, ev, row)
	if err != nil {
		return ev, task, err
	}
	e.perform(applied, ev, in.At)
	return ev, applied.Task, nil
}

// attach finds or creates the session and matches it to a task, in the order
// given in docs/04-state-machine.md.
func (e *Engine) attach(in collector.Incoming, ev *state.Event) (store.Session, store.Task, error) {
	var none store.Task
	session, err := e.store.FindSession(in.Agent, ev.AgentSession)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return session, none, err
	}
	if ev.Kind == state.SessionEnded && !session.EndedAt.IsZero() {
		ev.Kind = state.Ignored // kule closed it; this is the agent saying goodbye
		if session.TaskID == 0 {
			return session, none, nil
		}
		task, err := e.store.Task(session.TaskID)
		return session, task, err
	}
	taskID := session.TaskID
	if taskID == 0 {
		if taskID, err = e.matchTask(in, ev.Cwd); err != nil {
			return session, none, err
		}
	}
	if ev.AgentSession != "" {
		session, err = e.store.SaveSession(store.Session{
			TaskID: taskID, Agent: in.Agent, AgentSession: ev.AgentSession, Cwd: ev.Cwd, StartedAt: in.At,
		})
		if err != nil {
			return session, none, err
		}
	}
	if taskID == 0 {
		return session, none, nil
	}
	task, err := e.store.Task(taskID)
	return session, task, err
}

func (e *Engine) matchTask(in collector.Incoming, cwd string) (int64, error) {
	if cwd != "" {
		if real, err := filepath.EvalSymlinks(cwd); err == nil {
			cwd = real
		}
		tasks, err := e.store.TasksWithWorktree()
		if err != nil {
			return 0, err
		}
		for _, t := range tasks {
			if within(cwd, t.Worktree) {
				return t.ID, nil
			}
		}
	}
	if in.Task == "" {
		return 0, nil
	}
	planID, _ := strconv.ParseInt(in.Plan, 10, 64)
	if planID == 0 {
		e.mu.Lock()
		planID = e.planID
		e.mu.Unlock()
	}
	t, err := e.store.TaskByKey(planID, in.Task)
	if errors.Is(err, store.ErrNotFound) {
		return 0, nil
	}
	return t.ID, err
}

func within(path, dir string) bool {
	return dir != "" && (path == dir || strings.HasPrefix(path, dir+string(filepath.Separator)))
}

// refine adds what only the database knows to an event.
func (e *Engine) refine(ev state.Event, session store.Session, task store.Task) (state.Event, error) {
	switch ev.Kind {
	case state.DoneReported:
		plan, err := e.store.Plan(task.PlanID)
		if err != nil {
			return ev, err
		}
		pending, err := e.pendingCommands(task.PlanID)
		if err != nil {
			return ev, err
		}
		ev.Verify = plan.AutoVerify && task.VerifyCmd != "" && len(pending) == 0
	case state.SessionEnded, state.TurnCompleted:
		// A replaced session says goodbye after its successor has started.
		latest, err := e.store.LatestSession(task.ID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return ev, err
		}
		if session.ID != 0 && latest.ID != session.ID && latest.EndedAt.IsZero() {
			ev.Kind = state.Ignored
		}
	case state.ToolUsed, state.PermissionResolved:
		// While a request is open, other tools are parallel work inside the
		// agent and say nothing about the request.
		if e.stillAsking(task.ID, 0) {
			ev.Kind = state.Ignored
		}
	case state.PermissionRequested:
		// The agent's reminder about a request that is already on screen.
		waiting := task.State.Reason == state.ReasonPermission || task.State.Reason == state.ReasonPermissionTerminal
		if ev.Tool == "" && waiting {
			ev.Kind = state.Ignored
		}
	}
	return ev, nil
}

// emit applies an event that kule itself produced.
func (e *Engine) emit(taskID int64, ev state.Event) (store.Applied, error) {
	now := e.now()
	applied, err := e.apply(taskID, ev, store.EventRow{ReceivedAt: now, Agent: self})
	if err != nil {
		return applied, err
	}
	e.perform(applied, ev, now)
	return applied, nil
}

// apply records an event. A task whose session is about to be opened is marked
// in the same step, so that findDead never sees it without its mark.
func (e *Engine) apply(taskID int64, ev state.Event, row store.EventRow) (store.Applied, error) {
	e.starting.Lock()
	defer e.starting.Unlock()
	applied, err := e.store.Apply(taskID, ev, row)
	if err != nil {
		return applied, err
	}
	if slices.Contains(applied.Effects, state.EffectLaunch) || slices.Contains(applied.Effects, state.EffectSendPrompt) {
		e.mu.Lock()
		e.launching[taskID] = func() {}
		e.mu.Unlock()
	}
	return applied, nil
}

// perform carries out what the state machine asked for. at is when the event
// happened, which can be long ago for events that waited in the spool.
func (e *Engine) perform(a store.Applied, ev state.Event, at time.Time) {
	if a.Task.State.Status == state.Done && a.Before.Status != state.Done && ev.Kind != state.UserAction { // the user knows what they did
		if err := e.notifyDone(a.Task); err != nil {
			e.log.Error("notification", "task", a.Task.Key, "error", err)
		}
	}
	for _, effect := range a.Effects {
		switch effect {
		case state.EffectUnblockDependents:
			if err := e.store.SettleDeps(a.Task.PlanID, e.now()); err != nil {
				e.log.Error("dependents not unblocked", "task", a.Task.Key, "error", err)
			}
		case state.EffectNotify:
			e.notify(a.Task, ev.Summary, at)
		case state.EffectSchedule:
			e.schedule(a.Task.PlanID)
		case state.EffectLaunch:
			e.inOrder(a.Task.ID, func() { e.launch(a.Task) })
		case state.EffectSendPrompt:
			e.inOrder(a.Task.ID, func() { e.sendFailure(a.Task) })
		case state.EffectRunVerify:
			e.background(func() { e.verify(a.Task) })
		case state.EffectKillSession:
			e.interrupt(a.Task.ID)
			e.inOrder(a.Task.ID, func() { e.kill(a.Task) })
		}
	}
}
