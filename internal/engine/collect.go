package engine

import (
	"errors"
	"fmt"
	"time"

	"kule/internal/agents"
	"kule/internal/collector"
	"kule/internal/config"
)

// spoolStep is how often events that missed the collector are picked up.
const spoolStep = 2 * time.Second

func (e *Engine) collectorOptions() (collector.Options, error) {
	token, err := config.Token(e.paths)
	return collector.Options{
		Token: token, Agents: agents.Names(), Store: e.store, Handler: e, Log: e.log, Now: e.opts.Now,
	}, err
}

// listen catches up with missed events, then opens the port. A busy port is
// reported in the snapshot; the app keeps running and reads the spool.
func (e *Engine) listen() {
	opts, err := e.collectorOptions()
	if err == nil {
		if err := collector.Recover(e.paths.Spool(), opts); err != nil {
			e.log.Error("spool", "error", err)
		}
		e.mu.Lock()
		port := e.cfg.Port
		e.mu.Unlock()
		err = e.serve(port, opts)
	}
	if err != nil {
		e.log.Error("collector", "error", err)
	}
}

func (e *Engine) serve(port int, opts collector.Options) error {
	server, err := collector.Listen(port, opts)
	e.mu.Lock()
	defer e.mu.Unlock()
	if err != nil {
		e.collectorErr = err.Error()
		return err
	}
	e.server, e.collectorErr = server, ""
	return nil
}

// TryNextPort moves the collector to the first free port after the busy one.
func (e *Engine) TryNextPort() error {
	e.mu.Lock()
	port, running := e.cfg.Port, e.server != nil
	e.mu.Unlock()
	if running {
		return errors.New("bağlantı zaten açık")
	}
	opts, err := e.collectorOptions()
	if err != nil {
		return err
	}
	for next := port + 1; next <= port+20; next++ {
		if err = e.serve(next, opts); errors.Is(err, collector.ErrPortBusy) {
			continue
		}
		if err != nil {
			return err
		}
		if err := config.SetPort(e.paths, next); err != nil {
			return err
		}
		e.mu.Lock()
		e.cfg.Port = next
		e.mu.Unlock()
		e.touch()
		return nil
	}
	return fmt.Errorf("%d ile %d arasında boş port yok", port+1, port+20)
}

func (e *Engine) watchSpool() {
	tick := time.NewTicker(spoolStep)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
		}
		opts, err := e.collectorOptions()
		if err == nil {
			err = collector.DrainSpool(e.paths.Spool(), opts)
		}
		if err != nil {
			e.log.Error("spool", "error", err)
		}
	}
}

// BindSession attaches an unmatched session to a task by hand.
func (e *Engine) BindSession(sessionID int64, key string) error {
	t, err := e.task(key)
	if err != nil {
		return err
	}
	return e.store.BindSession(sessionID, t.ID)
}

// UnbindSession takes a session the user attached away from its task again.
func (e *Engine) UnbindSession(sessionID int64) error {
	return e.store.UnbindSession(sessionID)
}
