// Package engine is kule without a window: it owns the store, the loaded
// project and everything that happens to it. internal/app puts Wails on top.
package engine

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/runner"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// changeDelay groups bursts of database writes into one snapshot.
const changeDelay = 30 * time.Millisecond

// Options configure an engine. Zero values mean the real thing.
type Options struct {
	// Language is used when config.yaml names none.
	Language string
	Paths    config.Paths
	Log      *slog.Logger
	Now      func() time.Time
	// OpenFile shows a file in the user's editor.
	OpenFile func(path string) error
	// Notify shows a system notification.
	Notify func(Notice)
	// Surface brings the window forward because an agent waits for an answer.
	Surface func(Request)
	// Home is where agents keep the user's own settings.
	Home string
	// Runner opens sessions and runs checks.
	Runner Runner
}

type Engine struct {
	opts  Options
	paths config.Paths
	log   *slog.Logger
	store *store.Store

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	changed chan struct{}

	events     sync.Mutex            // held while one hook event is interpreted
	scheduling sync.Mutex            // held during one scheduling round
	starting   sync.Mutex            // held while a task is recorded as starting and marked so
	delivering sync.Mutex            // held while messages are handed to a session
	sheeting   sync.Mutex            // guards sheets, and held while a work sheet is read or written
	sheets     map[int64]*sheetState // by project id
	runner     func() (Runner, error)

	mu       sync.Mutex // guards everything below
	cfg      config.Config
	project  store.Project // zero when none is open
	planID   int64
	planFile fileStamp
	problem  *snapshot.Problem
	listener func(snapshot.PlanSnapshot)

	server       *collector.Server // nil while the port is not open
	collectorErr string

	notifications string              // what the system allows
	tools         tools               // assumed present until the user's shell has been asked
	noticed       map[int64]time.Time // task id -> last notification
	silent        map[int64]time.Time // task id -> last event before an announced silence

	progress map[int64]progress // of current sessions, by row id

	asked map[int64]*question // open permission requests by row id

	drafts  map[int64]*draft // proposals for new tasks, by project id
	draftID int64            // of the newest one

	consults    map[int64]*consultation // with the manager, by project id
	managerPath string                  // the manager's program, once found
	boxes       map[string]*mailbox     // idle sessions waiting for a message, by agent/session

	closed    bool
	launching map[int64]context.CancelFunc // sessions being opened, by task id
	opened    map[int64]time.Time          // when a task's session was opened
	last      map[int64]chan struct{}      // closed when a task's latest session work is over
}

// New opens the database and the last project. Nothing runs until Start.
func New(opts Options) (*Engine, error) {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Home == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		opts.Home = home
	}
	if err := opts.Paths.Ensure(); err != nil {
		return nil, err
	}
	cfg, err := config.Load(opts.Paths)
	if err != nil {
		// A typo in config.yaml must not keep the app from opening.
		opts.Log.Error("config", "error", err)
	}
	if cfg.Language == "" {
		cfg.Language = opts.Language
	}
	i18n.Use(cfg.Language)
	st, err := store.Open(opts.Paths.DB())
	if err != nil {
		return nil, err
	}
	e := &Engine{opts: opts, paths: opts.Paths, log: opts.Log, store: st, cfg: cfg, changed: make(chan struct{}, 1),
		notifications: "unknown", tools: tools{tmux: true, kulectl: true}, noticed: map[int64]time.Time{}, silent: map[int64]time.Time{},
		consults: map[int64]*consultation{}, boxes: map[string]*mailbox{}, sheets: map[int64]*sheetState{}, drafts: map[int64]*draft{}, launching: map[int64]context.CancelFunc{}, asked: map[int64]*question{}, progress: map[int64]progress{}, last: map[int64]chan struct{}{}, opened: map[int64]time.Time{}}
	e.ctx, e.cancel = context.WithCancel(context.Background())
	// Asking the login shell for PATH takes a moment, so it waits until needed.
	e.runner = sync.OnceValues(func() (Runner, error) {
		if opts.Runner != nil {
			return opts.Runner, nil
		}
		return runner.NewLauncher(e.ctx, e.paths)
	})
	st.Subscribe(e.touch)
	if err := e.openLast(); err != nil {
		return nil, errors.Join(err, e.Close())
	}
	return e, nil
}

// Start begins background work. onChange receives a fresh snapshot after every
// change and must not block for long.
func (e *Engine) Start(onChange func(snapshot.PlanSnapshot)) {
	e.mu.Lock()
	e.listener = onChange
	e.mu.Unlock()
	if err := e.store.ExpirePermissions(e.now()); err != nil { // nobody holds these any more
		e.log.Error("old permission requests", "error", err)
	}
	e.listen()
	e.loop(e.publish)
	e.loop(e.watchPlan)
	e.loop(e.watchSpool)
	if err := e.checkSilence(false); err != nil { // old silences are on screen already
		e.log.Error("silence check", "error", err)
	}
	e.loop(e.watchSilence)
	e.background(e.resume)
	e.background(e.askAgain)
	e.loop(e.watchSessions)
	e.loop(e.watchListings)
	e.loop(e.watchEnvironment)
	e.touch()
}

func (e *Engine) loop(fn func()) {
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		fn()
	}()
}

// background runs fn unless the engine is closing.
func (e *Engine) background(fn func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.closed {
		e.loop(fn)
	}
}

// Close stops background work and closes the database.
func (e *Engine) Close() error {
	e.cancel()
	e.mu.Lock()
	e.closed = true
	server := e.server
	e.mu.Unlock()
	var err error
	if server != nil {
		err = server.Close()
	}
	e.wg.Wait()
	return errors.Join(err, e.store.Close())
}

func (e *Engine) now() time.Time { return e.opts.Now() }

// touch requests a new snapshot.
func (e *Engine) touch() {
	select {
	case e.changed <- struct{}{}:
	default:
	}
}

func (e *Engine) publish() {
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-e.changed:
		}
		select {
		case <-e.ctx.Done():
			return
		case <-time.After(changeDelay):
		}
		snap, err := e.Snapshot()
		if err != nil {
			e.log.Error("snapshot", "error", err)
			continue
		}
		e.mu.Lock()
		fn := e.listener
		e.mu.Unlock()
		if fn != nil {
			fn(snap)
		}
	}
}

// recentAnswers is how many settled requests the window lists.
const recentAnswers = 5

// answered lists how the project's last permission requests ended.
func (e *Engine) answered(snap *snapshot.PlanSnapshot, project store.Project, planID int64) error {
	rows, err := e.store.AnsweredPermissions(100)
	for _, a := range rows {
		mine := a.TaskKey != "" && a.PlanID == planID || a.TaskKey == "" && within(a.Cwd, project.Path)
		if mine && len(snap.Approvals.Recent) < recentAnswers {
			snap.Approvals.Recent = append(snap.Approvals.Recent, snapshot.Answered{
				ID: a.ID, TaskKey: a.TaskKey, Session: a.Session, Agent: a.Agent, Detail: state.OneLine(a.Detail, 200), Decision: a.Decision, At: store.FormatTime(a.At),
			})
		}
	}
	return err
}

// Snapshot builds the current view of the open project.
func (e *Engine) Snapshot() (snapshot.PlanSnapshot, error) {
	e.mu.Lock()
	project, planID, problem, cfg := e.project, e.planID, e.problem, e.cfg
	online, collectorErr, notifications, tools := e.server != nil, e.collectorErr, e.notifications, e.tools
	e.mu.Unlock()

	snap := snapshot.Empty(e.now())
	if planID != 0 {
		var err error
		if snap, err = snapshot.Build(e.store, planID, e.now(), cfg.StaleAfter); err != nil {
			return snap, err
		}
		if snap.Plan.PendingCommands, err = e.pendingCommands(planID); err != nil {
			return snap, err
		}
	}
	if planID == 0 && project.ID != 0 {
		var err error
		if snap.Unmatched, err = snapshot.Unmatched(e.store, e.now(), cfg.StaleAfter); err != nil {
			return snap, err
		}
	}
	projects, err := e.store.Projects()
	if err != nil {
		return snap, err
	}
	for _, p := range projects {
		snap.Projects = append(snap.Projects, snapshot.Project{Name: p.Name, Path: p.Path})
		if p.ID == project.ID {
			snap.Approvals.Mode = p.Approval
		}
	}
	snap.Unmatched = slices.DeleteFunc(snap.Unmatched, func(x snapshot.UnmatchedSession) bool {
		return !within(x.Cwd, project.Path)
	})
	e.mu.Lock()
	for i := range snap.Unmatched {
		e.progress[snap.Unmatched[i].ID].show(&snap.Unmatched[i])
	}
	e.mu.Unlock()
	if err := e.answered(&snap, project, planID); err != nil {
		return snap, err
	}
	snap.Project = snapshot.Project{Name: project.Name, Path: project.Path}
	snap.Problem = problem
	snap.Draft = e.draftView(project.ID)
	if snap.Manager, err = e.managerView(project); err != nil {
		return snap, err
	}
	if snap.Decisions, err = e.decisionsView(project.ID); err != nil {
		return snap, err
	}
	if snap.WorkSheet, err = e.sheetView(project); err != nil {
		return snap, err
	}
	snap.Collector = snapshot.Collector{Online: online, Port: cfg.Port, Error: collectorErr}
	statuses, err := e.hookStatuses(project.Path, e.now())
	if err != nil {
		return snap, err
	}
	snap.Environment = snapshot.Environment{KulectlInPath: tools.kulectl, Tmux: tools.tmux, Notifications: notifications, Hooks: statuses}
	return snap, nil
}
