package engine

import (
	"fmt"
	"os"
	"time"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/hooks"
	"kule/internal/i18n"
	"kule/internal/snapshot"
)

const (
	environmentStep = 5 * time.Second
	// heardWithin is how long an old event still proves that hooks work.
	heardWithin = 24 * time.Hour
)

// hookPaths are the settings files that may hold the agent's hooks, the
// preferred one first.
func (e *Engine) hookPaths(a agents.Adapter, project string) []string {
	user := a.SettingsPath(e.opts.Home, project, true)
	if project == "" {
		return []string{user}
	}
	local := a.SettingsPath(e.opts.Home, project, false)
	if a.UserHooks() {
		return []string{user, local}
	}
	return []string{local, user}
}

// hookStatus tells whether the agent's hooks are written down and whether they
// have been seen to work since. Codex, for one, skips hooks it does not trust
// without a word, so a settings file alone proves nothing.
func (e *Engine) hookStatus(a agents.Adapter, project string, now time.Time) (snapshot.HookStatus, error) {
	heard, err := e.store.LastAgentEvent(a.Name())
	if err != nil {
		return snapshot.HookMissing, err
	}
	for _, path := range e.hookPaths(a, project) {
		if !hooks.Installed(a, path) {
			continue
		}
		info, err := os.Stat(path)
		if !heard.IsZero() && (now.Sub(heard) < heardWithin || err == nil && heard.After(info.ModTime())) {
			return snapshot.HookOK, nil
		}
		return snapshot.HookWaiting, nil
	}
	return snapshot.HookMissing, nil
}

func (e *Engine) hookStatuses(project string, now time.Time) (map[string]snapshot.HookStatus, error) {
	out := map[string]snapshot.HookStatus{}
	for name, a := range agents.All {
		status, err := e.hookStatus(a, project, now)
		if err != nil {
			return nil, err
		}
		out[name] = status
	}
	return out, nil
}

// InstallHooks connects an agent to kule.
func (e *Engine) InstallHooks(agent string) (snapshot.HookChange, error) {
	a, project, err := e.connectable(agent)
	if err != nil {
		return snapshot.HookChange{}, err
	}
	if !a.UserHooks() && project == "" {
		return snapshot.HookChange{}, i18n.Err("add a project first: the hook goes into the settings file of the project")
	}
	e.mu.Lock()
	wait := e.cfg.PermissionWait
	e.mu.Unlock()
	path := e.hookPaths(a, project)[0]
	res, err := hooks.Install(a, path, config.HookCommand(e.paths, agent), hooks.PermissionTimeout(wait), time.Now())
	if err != nil {
		return snapshot.HookChange{}, err
	}
	e.touch()
	return snapshot.HookChange{Path: res.Path, Backup: res.Backup, Changed: res.Changed}, nil
}

// UninstallHooks takes kule's entries out of every settings file it may have
// written to.
func (e *Engine) UninstallHooks(agent string) (snapshot.HookChange, error) {
	a, project, err := e.connectable(agent)
	if err != nil {
		return snapshot.HookChange{}, err
	}
	var out snapshot.HookChange
	for _, path := range e.hookPaths(a, project) {
		res, err := hooks.Uninstall(a, path, time.Now())
		if err != nil {
			return out, err
		}
		if res.Changed || out.Path == "" {
			out = snapshot.HookChange{Path: res.Path, Backup: res.Backup, Changed: res.Changed}
		}
	}
	e.touch()
	return out, nil
}

func (e *Engine) connectable(agent string) (agents.Adapter, string, error) {
	a := agents.All[agent]
	if a == nil {
		return nil, "", i18n.Err("unknown agent: %s", agent)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return a, e.project.Path, nil
}

// LinkKulectl makes kulectl available in the user's terminal.
func (e *Engine) LinkKulectl() (snapshot.KulectlLink, error) {
	r, err := e.runner()
	if err != nil {
		return snapshot.KulectlLink{}, err
	}
	link, onPath, err := config.OfferKulectl(e.paths, e.opts.Home, r.ShellPath())
	if err != nil {
		return snapshot.KulectlLink{}, err
	}
	e.checkTools()
	e.touch()
	return snapshot.KulectlLink{Path: link, OnPath: onPath}, nil
}

// watchEnvironment notices tools and hooks that appear or vanish while kule is
// open: the user installs tmux, or edits a settings file.
func (e *Engine) watchEnvironment() {
	tick := time.NewTicker(environmentStep)
	defer tick.Stop()
	seen := ""
	for {
		e.checkTools()
		e.mu.Lock()
		project, tools := e.project.Path, e.tools
		e.mu.Unlock()
		statuses, err := e.hookStatuses(project, e.now())
		if err != nil && e.ctx.Err() == nil {
			e.log.Error("hook status", "error", err)
		}
		if now := fmt.Sprint(statuses, tools); now != seen {
			seen = now
			e.touch()
		}
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// tools says which command line programs the user's shell can find.
type tools struct{ tmux, kulectl bool }

func (e *Engine) checkTools() {
	r, err := e.runner()
	if err != nil {
		e.log.Error("tools", "error", err)
		return
	}
	found := tools{tmux: r.Has("tmux"), kulectl: r.Has("kulectl")}
	e.mu.Lock()
	e.tools = found
	e.mu.Unlock()
}
