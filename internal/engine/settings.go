package engine

import (
	"errors"
	"fmt"

	"kule/internal/collector"
	"kule/internal/plan"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

func (e *Engine) SetMaxParallel(n int) error {
	if n < 1 || n > plan.MaxParallelLimit {
		return fmt.Errorf("aynı anda çalışan agent sayısı 1 ile %d arasında olmalı", plan.MaxParallelLimit)
	}
	_, row, err := e.current()
	if err != nil {
		return err
	}
	if err := e.store.SetMaxParallel(row.ID, n); err != nil {
		return err
	}
	e.schedule(row.ID)
	return nil
}

func (e *Engine) SetAutoAdvance(on bool) error {
	_, row, err := e.current()
	if err != nil {
		return err
	}
	if err := e.store.SetAutoAdvance(row.ID, on); err != nil {
		return err
	}
	e.schedule(row.ID)
	return nil
}

func (e *Engine) SetRunState(runState string) error {
	if runState != store.Running && runState != store.Paused {
		return fmt.Errorf("geçersiz plan durumu: %s", runState)
	}
	_, row, err := e.current()
	if err != nil {
		return err
	}
	if err := e.store.SetRunState(row.ID, runState, e.now()); err != nil {
		return err
	}
	e.schedule(row.ID)
	return nil
}

// TaskEvents returns the newest events of a task, newest first.
func (e *Engine) TaskEvents(key string, limit int) ([]snapshot.TaskEvent, error) {
	t, err := e.task(key)
	if err != nil {
		return nil, err
	}
	rows, err := e.store.TaskEvents(t.ID, min(max(limit, 1), 500))
	out := make([]snapshot.TaskEvent, 0, len(rows))
	for _, r := range rows {
		out = append(out, snapshot.TaskEvent{At: store.FormatTime(r.ReceivedAt), Kind: r.Kind, Summary: r.Summary})
	}
	return out, err
}

func (e *Engine) task(key string) (store.Task, error) {
	_, row, err := e.current()
	if err != nil {
		return store.Task{}, err
	}
	t, err := e.store.TaskByKey(row.ID, key)
	if errors.Is(err, store.ErrNotFound) {
		return t, fmt.Errorf("planda %s görevi yok", key)
	}
	return t, err
}

// Act performs a user action on a task.
func (e *Engine) Act(key string, action snapshot.ActionID) error {
	t, err := e.task(key)
	if err != nil {
		return err
	}
	switch action {
	case snapshot.ActionAllow:
		return e.answer(t, collector.Allow)
	case snapshot.ActionDeny:
		return e.answer(t, collector.Deny)
	case snapshot.ActionAskInTerminal:
		return e.answer(t, collector.Ask)
	}
	if action != snapshot.ActionMarkDone {
		return errors.New("bu eylem henüz yok")
	}
	ev := state.Event{Kind: state.UserAction, Action: state.MarkDone, Summary: string(action)}
	if state.Match(t.State, ev) == nil {
		return errors.New("bu görevde şu an yapılamaz")
	}
	_, err = e.emit(t.ID, ev)
	return err
}
