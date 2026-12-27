package engine

import (
	"context"
	"path/filepath"
	"slices"
	"time"

	"kule/internal/agents"
	"kule/internal/state"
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
