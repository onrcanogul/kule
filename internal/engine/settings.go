package engine

import (
	"errors"
	"fmt"

	"kule/internal/plan"
	"kule/internal/snapshot"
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
	if runState == store.Running {
		if err := errors.Join(e.mustBeSettled(row.ID), e.mustBeTrusted(row.ID)); err != nil {
			return err
		}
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
