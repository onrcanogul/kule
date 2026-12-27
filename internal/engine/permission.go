package engine

import (
	"context"
	"errors"
	"time"

	"kule/internal/agents"
	"kule/internal/collector"
	"kule/internal/state"
	"kule/internal/store"
)

// question is a permission request that an agent holds open.
type question struct {
	taskID int64
	answer chan collector.Decision // receives exactly one value
}

const expired = "expired"

// HandlePermission records a permission request and waits for the user. The
// request ends unanswered when time runs out or the agent hangs up; the agent
// then asks, or has already asked, in its own terminal.
func (e *Engine) HandlePermission(ctx context.Context, in collector.Incoming) collector.Decision {
	ev, task, err := e.interpret(in)
	if err != nil {
		e.log.Error("permission request", "raw", in.RawID, "agent", in.Agent, "error", err)
		return collector.Ask
	}
	e.mu.Lock()
	bridge, wait := e.cfg.PermissionBridge, e.cfg.PermissionWait
	e.mu.Unlock()
	if ev.Kind != state.PermissionRequested || task.ID == 0 || task.State.Status != state.Waiting ||
		!bridge || !agents.All[in.Agent].CanDecide(ev) {
		return collector.Ask
	}

	now := e.now()
	asks := ev.Question
	if asks == "" {
		asks = ev.Summary
	}
	id, err := e.store.AddPermission(store.Permission{
		TaskID: task.ID, Tool: ev.Tool, Detail: asks, Raw: string(in.Body), CreatedAt: now, ExpiresAt: now.Add(wait),
	})
	if err != nil {
		e.log.Error("permission request", "task", task.Key, "error", err)
		return collector.Ask
	}
	q := &question{taskID: task.ID, answer: make(chan collector.Decision, 1)}
	e.mu.Lock()
	e.asked[id] = q
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.asked, id)
		e.mu.Unlock()
	}()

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
		e.log.Error("permission request", "task", task.Key, "error", err)
		return collector.Ask
	}
	if !first { // the user was faster by a hair
		return <-q.answer
	}
	e.settle(id, q, state.Event{Kind: state.PermissionExpired})
	return collector.Ask
}

// settle moves the task on once its last open request is gone.
func (e *Engine) settle(id int64, q *question, ev state.Event) {
	e.mu.Lock()
	delete(e.asked, id)
	for _, other := range e.asked {
		if other.taskID == q.taskID {
			e.mu.Unlock()
			e.touch()
			return
		}
	}
	e.mu.Unlock()
	if _, err := e.emit(q.taskID, ev); err != nil {
		e.log.Error("permission outcome not recorded", "error", err)
	}
}

// stillAsking reports whether the task has open requests. An agent hangs up
// the moment its terminal answers, so an open one is really unanswered.
func (e *Engine) stillAsking(taskID int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, q := range e.asked {
		if q.taskID == taskID {
			return true
		}
	}
	return false
}

// answer passes the user's decision on to the request they were looking at.
func (e *Engine) answer(t store.Task, d collector.Decision, id int64) error {
	rows, err := e.store.PendingPermissions()
	if err != nil {
		return err
	}
	for _, p := range rows {
		if p.TaskID != t.ID || p.ID != id {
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
	return errors.New("bu istek artık beklemiyor, terminalden cevapla")
}
