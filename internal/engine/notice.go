package engine

import (
	"path/filepath"
	"slices"
	"time"

	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/state"
	"kule/internal/store"
)

const (
	noticeGap    = 60 * time.Second // per task
	noticeMaxAge = time.Minute      // older events waited in the spool; the window shows the result
	noticeLength = 120              // characters of body text
	staleStep    = 30 * time.Second
	launchGrace  = 60 * time.Second // from an open session to its first hook
)

// Notice is one system notification.
type Notice struct {
	TaskID  int64
	Session int64  // set instead of TaskID for a session outside the plan
	Project string // path, so a click can open the right project
	TaskKey string
	Title   string
	Body    string
}

var agentNames = map[string]string{"claude": "claude code", "codex": "codex"}

// compose writes the notification for a task that waits for the user, as
// listed in docs/06-interface.md. detail belongs to the event that caused it.
func compose(t store.Task, detail string) (title, body string) {
	agent := agentNames[t.Agent]
	switch {
	case t.State.Status == state.Review:
		return i18n.T("%s is done, your review", t.Key), t.Title
	case t.State.Status == state.Failed:
		return i18n.T("%s: check failed", t.Key), or(detail, t.Title)
	case t.State.Reason == state.ReasonPermission || t.State.Reason == state.ReasonPermissionTerminal:
		return i18n.T("%s needs permission", t.Key), or(detail, t.Title)
	case t.State.Reason == state.ReasonSessionClosed:
		return i18n.T("%s needs an answer", t.Key), i18n.T("the %s session closed", agent)
	case t.State.Reason == state.ReasonNoSignal:
		return i18n.T("%s needs an answer", t.Key), i18n.T("%s opened but has not reported, look at its terminal", agent)
	default:
		return i18n.T("%s needs an answer", t.Key), or(t.State.LastMessage, i18n.T("%s stopped and waits for your answer", agent))
	}
}

func or(text, fallback string) string {
	if text = state.OneLine(text, noticeLength); text != "" {
		return text
	}
	return fallback
}

// notify reports that a task started waiting for the user at the given time.
func (e *Engine) notify(t store.Task, detail string, at time.Time) {
	if e.now().Sub(at) > noticeMaxAge {
		return
	}
	title, body := compose(t, detail)
	e.send(t, title, body, config.NotifyAttention)
}

// notifySession tells that a session outside the plan finished its turn or
// has a question. One that waits for something else is only shown.
func (e *Engine) notifySession(x store.Session, o state.Outcome) error {
	name := sessionName(x)
	title, level := i18n.T("%s is done", name), config.NotifyAll
	switch o.Kind {
	case state.OutcomeAsks:
		title, level = i18n.T("%s waits for your answer", name), config.NotifyAttention
	case state.OutcomeDone:
	default:
		return nil
	}
	project, err := e.asker(x, store.Task{})
	if err != nil {
		return err
	}
	e.tell(level, Notice{Session: x.ID, Project: project.Path, Title: title, Body: state.OneLine(o.Text, 2*noticeLength)})
	return nil
}

func sessionName(x store.Session) string {
	if x.Title != "" {
		return x.Title
	}
	return agentNames[x.Agent] + " · " + filepath.Base(x.Cwd)
}

// tell delivers a notice unless the user chose a quieter level.
func (e *Engine) tell(level string, n Notice) {
	e.mu.Lock()
	wanted := e.cfg.Notifications == config.NotifyAll || e.cfg.Notifications == level
	e.mu.Unlock()
	if wanted && e.opts.Notify != nil {
		e.opts.Notify(n)
	}
}

// notifyDone tells that a task passed its check. It is not held back by an
// earlier notice of the task: a task is done once.
func (e *Engine) notifyDone(t store.Task) error {
	plan, err := e.store.Plan(t.PlanID)
	if err != nil {
		return err
	}
	project, err := e.projectByID(plan.ProjectID)
	if err != nil {
		return err
	}
	tasks, err := e.store.Tasks(t.PlanID)
	if err != nil {
		return err
	}
	n := Notice{TaskID: t.ID, Project: project.Path, TaskKey: t.Key, Title: i18n.T("%s is done", t.Key), Body: t.Title}
	if !slices.ContainsFunc(tasks, func(x store.Task) bool { return x.State.Status != state.Done }) {
		n.Title, n.Body = i18n.T("the plan is finished"), plan.Name
	}
	e.tell(config.NotifyAll, n)
	return nil
}

// send delivers a notification unless the user chose a quieter level or the
// task had one a moment ago.
func (e *Engine) send(t store.Task, title, body, level string) {
	plan, err := e.store.Plan(t.PlanID)
	if err != nil {
		e.log.Error("notification", "task", t.Key, "error", err)
		return
	}
	project, err := e.projectByID(plan.ProjectID)
	if err != nil {
		e.log.Error("notification", "task", t.Key, "error", err)
		return
	}
	now := e.now()
	e.mu.Lock()
	wanted := e.cfg.Notifications == config.NotifyAll || e.cfg.Notifications == level
	last, seen := e.noticed[t.ID]
	allowed := wanted && (!seen || now.Sub(last) >= noticeGap)
	if allowed {
		e.noticed[t.ID] = now
	}
	e.mu.Unlock()
	if allowed && e.opts.Notify != nil {
		e.opts.Notify(Notice{TaskID: t.ID, Project: project.Path, TaskKey: t.Key, Title: title, Body: body})
	}
}

func (e *Engine) projectByID(id int64) (store.Project, error) {
	projects, err := e.store.Projects()
	if err != nil {
		return store.Project{}, err
	}
	for _, p := range projects {
		if p.ID == id {
			return p, nil
		}
	}
	return store.Project{}, store.ErrNotFound
}

// SetNotifications records whether the system lets kule notify: granted,
// denied or unknown.
func (e *Engine) SetNotifications(status string) {
	e.mu.Lock()
	e.notifications = status
	e.mu.Unlock()
	e.touch()
}

// WantsNotifications is false when config.yaml turns them off.
func (e *Engine) WantsNotifications() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cfg.Notifications != config.NotifyOff
}

func (e *Engine) watchSilence() {
	tick := time.NewTicker(staleStep)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
			if err := e.checkSilence(true); err != nil {
				e.log.Error("silence check", "error", err)
			}
		}
	}
}

// checkSilence finds running agents that stopped reporting and says so once
// per silence. An agent that never reported at all, because it asks something
// before its hooks run, becomes the user's turn. The flag itself is part of every snapshot.
func (e *Engine) checkSilence(announce bool) error {
	plans, err := e.store.Plans()
	if err != nil {
		return err
	}
	e.mu.Lock()
	after := e.cfg.StaleAfter
	e.mu.Unlock()
	now, changed := e.now(), false
	for _, p := range plans {
		tasks, err := e.store.Tasks(p.ID)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			if announce && e.neverReported(t, now) {
				if _, err := e.emit(t.ID, state.Event{Kind: state.LaunchSilent}); err != nil {
					return err
				}
				continue
			}
			last := t.State.LastEventAt
			e.mu.Lock()
			known := e.silent[t.ID].Equal(last) && !last.IsZero()
			e.mu.Unlock()
			if known || !state.IsStale(t.State, now, after) {
				continue
			}
			e.mu.Lock()
			e.silent[t.ID] = last
			e.mu.Unlock()
			changed = true
			if announce {
				minutes := int(now.Sub(last).Minutes())
				e.send(t, i18n.T("%s has been silent for %d minutes", t.Key, minutes), t.Title, config.NotifyAll)
			}
		}
	}
	sessions, err := e.store.OpenSessions()
	if err != nil {
		return err
	}
	for _, x := range sessions {
		// Fell silent since the last look: show it, nobody is told.
		over := now.Sub(x.SeenAt) - after
		changed = changed || x.TaskID == 0 && x.Status == state.Running && over >= 0 && over < 2*staleStep
	}
	if changed {
		e.touch()
	}
	return nil
}

// neverReported finds launches whose session is open while no hook has fired:
// the agent may be asking whether to trust the folder, or its hooks are off.
func (e *Engine) neverReported(t store.Task, now time.Time) bool {
	if t.State.Status != state.Ready || t.State.Reason != state.ReasonLaunching {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	since := t.State.Since
	if opened := e.opened[t.ID]; opened.After(since) {
		since = opened
	}
	return e.launching[t.ID] == nil && now.Sub(since) >= launchGrace
}
