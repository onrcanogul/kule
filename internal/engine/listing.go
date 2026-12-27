package engine

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"kule/internal/agents"
	"kule/internal/i18n"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

const listingStep = 5 * time.Second // how often the agents' own session lists are read

func (e *Engine) watchListings() {
	tick := time.NewTicker(listingStep)
	defer tick.Stop()
	failed := map[string]string{}
	for {
		for _, name := range agents.Names() {
			text := ""
			if err := e.syncListing(name); err != nil && e.ctx.Err() == nil {
				text = err.Error()
			}
			if text != "" && text != failed[name] { // the same trouble is told once
				e.log.Warn("session list", "agent", name, "error", text)
			}
			failed[name] = text
		}
		if err := e.readProgress(); err != nil && e.ctx.Err() == nil {
			e.log.Error("session progress", "error", err)
		}
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// syncListing makes the sessions of the user's projects match the agent's list.
func (e *Engine) syncListing(agent string) error {
	r, err := e.runner()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(e.ctx, 20*time.Second)
	defer cancel()
	read := e.now()
	list, listErr := agents.All[agent].Listing(e.opts.Home, func(args ...string) (string, error) { return r.Output(ctx, args...) })
	if len(list) == 0 {
		return listErr
	}
	projects, err := e.store.Projects()
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(x state.Listed) bool {
		for _, p := range projects {
			// What runs in kule's own worktrees belongs to a task.
			if within(x.Cwd, p.Path) && !within(x.Cwd, filepath.Join(p.Path, ".kule")) {
				return false
			}
		}
		return true
	})
	e.events.Lock()
	defer e.events.Unlock()
	if err := e.store.SyncSessions(agent, list, read); err != nil {
		return err
	}
	return listErr
}

// progress is how far a current session has come, by its own record.
type progress struct {
	seen        time.Time // the session's last event when it was read
	done, total int
	step        string
	message     string
}

func (p progress) show(x *snapshot.UnmatchedSession) {
	x.StepsDone, x.StepsTotal, x.Step, x.LastMessage = p.done, p.total, p.step, p.message
}

// readProgress reads the records of current sessions that moved since the last
// time. Old sessions are read only when the user opens one.
func (e *Engine) readProgress() error {
	sessions, err := e.store.OpenSessions()
	if err != nil {
		return err
	}
	fresh, changed := map[int64]progress{}, false
	for _, x := range sessions {
		if x.TaskID != 0 || !snapshot.Current(x, e.now()) {
			continue
		}
		e.mu.Lock()
		p, known := e.progress[x.ID]
		e.mu.Unlock()
		if x.Status == state.Idle && e.now().Sub(x.SeenAt) < recordDelay {
			fresh[x.ID] = p // its last words may not be on disk yet
			continue
		}
		if !known || !p.seen.Equal(x.SeenAt) {
			d, err := agents.All[x.Agent].Detail(e.opts.Home, x.AgentSession)
			if err != nil {
				return err
			}
			p, changed = progress{seen: x.SeenAt, total: len(d.Steps), message: state.OneLine(d.Reply, 200)}, true
			for _, s := range d.Steps {
				switch s.Status {
				case state.StepDone:
					p.done++
				case state.StepActive:
					p.step = s.Text
				}
			}
			if err := e.judge(x, d); err != nil {
				return err
			}
		}
		fresh[x.ID] = p
	}
	e.mu.Lock()
	e.progress = fresh
	e.mu.Unlock()
	if changed {
		e.touch()
	}
	return nil
}

// recordDelay is how long after a turn its transcript counts as complete.
const recordDelay = 2 * time.Second

// judge records how a session's turn ended and tells the user when it is over
// or needs them.
func (e *Engine) judge(x store.Session, d state.SessionDetail) error {
	var o state.Outcome // none while it works or asks for permission
	if x.Status == state.Idle {
		o = state.Judge(d)
	}
	news, err := e.store.SetOutcome(x.ID, o)
	if err != nil || !news || e.now().Sub(x.SeenAt) > noticeMaxAge {
		return err
	}
	return errors.Join(e.notifySession(x, o), e.report(x, d, o))
}

// ShelveSession moves a session between the current and the old ones.
func (e *Engine) ShelveSession(id int64, current bool) error {
	if current {
		return e.store.ShelveSession(id, 1)
	}
	return e.store.ShelveSession(id, -1)
}

// NoteSession keeps the user's own line about a session.
func (e *Engine) NoteSession(id int64, note string) error {
	return e.store.NoteSession(id, state.OneLine(note, 200))
}

var errNoLink = i18n.Err("this session is not in the claude app")

// SessionDetail returns what the agent recorded about a session.
func (e *Engine) SessionDetail(id int64) (state.SessionDetail, error) {
	x, err := e.store.Session(id)
	if err != nil {
		return state.SessionDetail{}, err
	}
	return agents.All[x.Agent].Detail(e.opts.Home, x.AgentSession)
}

// OpenSession shows a session in the agent's own app.
func (e *Engine) OpenSession(id int64) error {
	x, err := e.store.Session(id)
	if err != nil {
		return err
	}
	link := agents.All[x.Agent].Link(e.opts.Home, x.AgentSession)
	if link == "" {
		return errNoLink
	}
	r, err := e.runner()
	if err != nil {
		return err
	}
	_, err = r.Output(e.ctx, "/usr/bin/open", link)
	return err
}
