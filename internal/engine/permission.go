package engine

import (
	"context"
	"errors"
	"time"

	"kule/internal/agents"
	"kule/internal/approval"
	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/state"
	"kule/internal/store"
)

// question is a permission request that an agent holds open.
type question struct {
	taskID    int64 // zero for a session outside the plan
	sessionID int64
	answer    chan collector.Decision // receives exactly one value
}

const (
	expired    = "expired"
	autoAnswer = "auto" // allowed by the user's rule, nobody was asked
)

// Request says who waits for an answer.
type Request struct {
	Project string // path
	TaskKey string // empty for a session outside the plan
	Held    bool   // kule can answer it; otherwise only the agent's own window can
}

// HandlePermission records a permission request and waits for the user, unless
// their rule already allows it. The request ends unanswered when time runs out
// or the agent hangs up; the agent then asks, or has already asked, itself.
func (e *Engine) HandlePermission(ctx context.Context, in collector.Incoming) collector.Decision {
	ev, session, task, err := e.interpret(in, true)
	if err != nil {
		e.log.Error("permission request", "raw", in.RawID, "agent", in.Agent, "error", err)
		return collector.Ask
	}
	project, err := e.asker(session, task)
	if err != nil || project.ID == 0 {
		if err != nil {
			e.log.Error("permission request", "agent", in.Agent, "error", err)
		}
		return collector.Ask
	}
	e.mu.Lock()
	bridge, wait := e.cfg.PermissionBridge, e.cfg.PermissionWait
	e.mu.Unlock()
	now := e.now()
	asks := ev.Question
	if asks == "" {
		asks = ev.Summary
	}
	request := store.Permission{
		TaskID: task.ID, SessionID: session.ID, Tool: ev.Tool, Detail: asks, Raw: string(in.Body), CreatedAt: now, ExpiresAt: now.Add(wait),
	}
	if ev.Auto {
		id, err := e.store.AddPermission(request)
		if err == nil {
			_, err = e.store.DecidePermission(id, autoAnswer, now)
		}
		if err != nil { // what is allowed unseen must at least be on record
			e.log.Error("permission request", "agent", in.Agent, "error", err)
			return collector.Ask
		}
		e.touch()
		return collector.Allow
	}
	if ev.Kind != state.PermissionRequested || task.ID != 0 && task.State.Status != state.Waiting {
		return collector.Ask
	}
	surface := func(held bool) {
		if task.ID == 0 { // a task has its own notice
			title := i18n.T("%s needs permission", sessionName(session))
			if !held {
				title = i18n.T("%s waits for your answer", sessionName(session))
			}
			e.tell(config.NotifyAttention, Notice{Session: session.ID, Project: project.Path, Title: title, Body: state.OneLine(asks, 2*noticeLength)})
		}
		if e.opts.Surface != nil {
			e.opts.Surface(Request{Project: project.Path, TaskKey: task.Key, Held: held})
		}
	}
	if !bridge || !agents.All[in.Agent].CanDecide(ev) {
		surface(false) // the question itself can only be answered at the agent
		return collector.Ask
	}

	id, err := e.store.AddPermission(request)
	if err != nil {
		e.log.Error("permission request", "agent", in.Agent, "error", err)
		return collector.Ask
	}
	q := &question{taskID: task.ID, answer: make(chan collector.Decision, 1)}
	if task.ID == 0 {
		q.sessionID = session.ID
	}
	e.mu.Lock()
	e.asked[id] = q
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.asked, id)
		e.mu.Unlock()
	}()
	e.touch()
	surface(true)

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case d := <-q.answer:
		return d
	case <-timer.C:
	case <-ctx.Done():
	case <-e.ctx.Done():
	}
	first, err := e.store.DecidePermission(id, expired, e.now())
	if err != nil {
		e.log.Error("permission request", "agent", in.Agent, "error", err)
		return collector.Ask
	}
	if !first { // the user was faster by a hair
		return <-q.answer
	}
	e.settle(id, q, state.Event{Kind: state.PermissionExpired})
	return collector.Ask
}

// asker finds the project a request comes from, zero when kule does not know it.
func (e *Engine) asker(x store.Session, t store.Task) (project store.Project, err error) {
	projects, err := e.store.Projects()
	if err != nil {
		return project, err
	}
	plans, err := e.store.Plans()
	if err != nil {
		return project, err
	}
	owner := map[int64]int64{}
	for _, p := range plans {
		owner[p.ID] = p.ProjectID
	}
	for _, p := range projects {
		if t.ID != 0 && owner[t.PlanID] == p.ID || t.ID == 0 && within(x.Cwd, p.Path) && len(p.Path) > len(project.Path) {
			project = p
		}
	}
	return project, nil
}

// allowedByRule reports whether the user lets this request pass unasked.
func (e *Engine) allowedByRule(agent string, ev state.Event, x store.Session, t store.Task) (bool, error) {
	project, err := e.asker(x, t)
	if err != nil || project.ID == 0 {
		return false, err
	}
	e.mu.Lock()
	bridge := e.cfg.PermissionBridge
	e.mu.Unlock()
	return bridge && ev.Tool != "" && agents.All[agent].CanDecide(ev) &&
		approval.Allows(approval.Mode(project.Approval), ev.Tool, ev.Question, !ev.Cut), nil
}

// SetApproval changes what runs in the open project without asking. Allowing
// everything includes the requests that are open right now.
func (e *Engine) SetApproval(mode string) error {
	if !approval.Mode(mode).Valid() {
		return i18n.Err("unknown approval mode: %s", mode)
	}
	project, _, err := e.current()
	if err != nil {
		return err
	}
	if err := e.store.SetApproval(project.ID, mode); err != nil {
		return err
	}
	e.touch()
	if approval.Mode(mode) != approval.All {
		return nil
	}
	return e.allowOpen(project)
}

// allowOpen allows every open request of a project.
func (e *Engine) allowOpen(project store.Project) error {
	rows, err := e.store.PendingPermissions()
	if err != nil {
		return err
	}
	for _, p := range rows {
		var x store.Session
		var t store.Task
		if p.TaskID != 0 {
			t, err = e.store.Task(p.TaskID)
		} else {
			x, err = e.store.Session(p.SessionID)
		}
		if err != nil {
			return err
		}
		from, err := e.asker(x, t)
		if err != nil {
			return err
		}
		if from.ID != project.ID {
			continue
		}
		if err := e.answer(p.TaskID, collector.Allow, p.ID); err != nil && !errors.Is(err, errSettled) {
			return err
		}
	}
	return nil
}

// settle moves the asker on once its last open request is gone.
func (e *Engine) settle(id int64, q *question, ev state.Event) {
	e.mu.Lock()
	delete(e.asked, id)
	e.mu.Unlock()
	if e.stillAsking(q.taskID, q.sessionID) {
		e.touch()
		return
	}
	var err error
	if q.taskID != 0 {
		_, err = e.emit(q.taskID, ev)
	} else {
		err = e.settleSession(q.sessionID, ev)
	}
	if err != nil {
		e.log.Error("permission outcome not recorded", "error", err)
	}
}

func (e *Engine) settleSession(id int64, ev state.Event) error {
	e.events.Lock()
	defer e.events.Unlock()
	now := e.now()
	if _, err := e.store.AppendEvent(store.EventRow{SessionID: id, ReceivedAt: now, Agent: self, Kind: string(ev.Kind), Summary: ev.Summary, Raw: "{}"}); err != nil {
		return err
	}
	x, err := e.store.Session(id)
	if err != nil {
		return err
	}
	status, reason := state.Watch(x.Status, x.Reason, ev.Kind)
	if err := e.store.SeeSession(id, "", status, reason, now); err != nil {
		return err
	}
	e.touch()
	return nil
}

// stillAsking reports whether the task, or the session outside the plan, has
// open requests. An agent hangs up the moment its own window answers, so an
// open one is really unanswered.
func (e *Engine) stillAsking(taskID, sessionID int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, q := range e.asked {
		if q.taskID == taskID && q.sessionID == sessionID {
			return true
		}
	}
	return false
}

// AnswerSession answers a request of a session outside the plan.
func (e *Engine) AnswerSession(permission int64, allow bool) error {
	d := collector.Deny
	if allow {
		d = collector.Allow
	}
	return e.answer(0, d, permission)
}

// answer passes the user's decision on to the request they were looking at.
func (e *Engine) answer(taskID int64, d collector.Decision, id int64) error {
	rows, err := e.store.PendingPermissions()
	if err != nil {
		return err
	}
	for _, p := range rows {
		if p.TaskID != taskID || p.ID != id {
			continue
		}
		e.mu.Lock()
		q := e.asked[p.ID]
		e.mu.Unlock()
		if q == nil {
			continue
		}
		first, err := e.store.DecidePermission(p.ID, string(d), e.now())
		if err != nil {
			return err
		}
		if !first {
			continue
		}
		q.answer <- d
		ev := state.Event{Kind: state.PermissionResolved, Summary: string(d)}
		if d == collector.Ask {
			ev = state.Event{Kind: state.PermissionExpired}
		}
		e.settle(p.ID, q, ev)
		return nil
	}
	return errSettled
}

var errSettled = i18n.Err("this request is no longer open here, answer it in the window of the agent")
