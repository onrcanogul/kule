package engine

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"kule/internal/i18n"
	"kule/internal/plan"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

const (
	planName  = "kule.yaml"
	watchStep = 500 * time.Millisecond
)

// fileStamp tells whether kule.yaml changed since it was last read.
type fileStamp struct {
	exists bool
	size   int64
	mod    time.Time
}

func stampOf(path string) fileStamp {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{exists: true, size: info.Size(), mod: info.ModTime()}
}

func (e *Engine) openLast() error {
	p, err := e.store.LastProject()
	if errors.Is(err, store.ErrNotFound) {
		e.mu.Lock()
		e.project, e.planID, e.planFile = store.Project{}, 0, fileStamp{}
		e.problem = &snapshot.Problem{Kind: snapshot.ProblemNoProject, Errors: []snapshot.PlanError{}}
		e.mu.Unlock()
		return nil
	}
	if err != nil {
		return err
	}
	return e.load(p)
}

// load reads the project's plan file and makes the project current. A broken
// file is not an error: the last valid plan stays and the problem is shown.
func (e *Engine) load(p store.Project) error {
	path := filepath.Join(p.Path, planName)
	stamp := stampOf(path)
	var problem *snapshot.Problem
	var planID int64

	parsed, err := plan.Load(path)
	var invalid plan.Errors
	switch {
	case err == nil:
		row, err := e.store.SyncPlan(p.ID, parsed, e.now())
		if err != nil {
			return err
		}
		planID = row.ID
	case errors.As(err, &invalid):
		problem = &snapshot.Problem{Kind: snapshot.ProblemPlanInvalid}
		for _, x := range invalid {
			problem.Errors = append(problem.Errors, snapshot.PlanError{File: planName, Line: x.Line, Message: x.Message})
		}
	case !isDir(p.Path):
		problem = &snapshot.Problem{Kind: snapshot.ProblemProjectMissing, Errors: []snapshot.PlanError{}}
	case errors.Is(err, os.ErrNotExist):
		problem = &snapshot.Problem{Kind: snapshot.ProblemPlanMissing, Errors: []snapshot.PlanError{}}
	default:
		problem = &snapshot.Problem{Kind: snapshot.ProblemPlanInvalid, Errors: []snapshot.PlanError{{File: planName, Message: err.Error()}}}
	}
	if problem != nil {
		row, err := e.store.PlanByProject(p.ID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
		planID = row.ID
	}
	e.mu.Lock()
	e.project, e.planID, e.planFile, e.problem = p, planID, stamp, problem
	e.mu.Unlock()
	if problem == nil {
		e.schedule(planID)
	}
	e.touch()
	return nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// watchPlan reloads the plan when kule.yaml is saved, created or removed.
func (e *Engine) watchPlan() {
	tick := time.NewTicker(watchStep)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-tick.C:
		}
		if err := e.reloadIfChanged(); err != nil {
			e.log.Error("plan reload", "error", err)
		}
	}
}

func (e *Engine) reloadIfChanged() error {
	e.mu.Lock()
	p, known, problem := e.project, e.planFile, e.problem
	e.mu.Unlock()
	if p.ID == 0 {
		return nil
	}
	missing := problem != nil && problem.Kind == snapshot.ProblemProjectMissing
	if stampOf(filepath.Join(p.Path, planName)) == known && missing != isDir(p.Path) {
		return nil
	}
	return e.load(p)
}

// AddProject registers the git repository containing dir and opens it.
func (e *Engine) AddProject(dir string) error {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return i18n.Err("%s is not a git repository. kule needs git because every task runs on a branch of its own", filepath.Base(dir))
	}
	root := strings.TrimSpace(string(out))
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	p, err := e.store.AddProject(filepath.Base(root), root, e.now())
	if err != nil {
		return err
	}
	return e.load(p)
}

// CreatePlan writes the commented example plan into the open project.
func (e *Engine) CreatePlan() error {
	e.mu.Lock()
	p := e.project
	e.mu.Unlock()
	if p.ID == 0 {
		return i18n.Err("no project is open")
	}
	f, err := os.OpenFile(filepath.Join(p.Path, planName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return e.load(p) // someone was faster; show theirs
	}
	if err != nil {
		return i18n.Err("the example plan could not be written: %w", err)
	}
	_, err = f.Write(plan.Example(i18n.Current()))
	if err := errors.Join(err, f.Close()); err != nil {
		return i18n.Err("the example plan could not be written: %w", err)
	}
	return e.load(p)
}

// EditPlan opens the project's plan file in the user's editor.
func (e *Engine) EditPlan() error {
	e.mu.Lock()
	p := e.project
	e.mu.Unlock()
	if p.ID == 0 {
		return i18n.Err("no project is open")
	}
	path := filepath.Join(p.Path, planName)
	if _, err := os.Stat(path); err != nil {
		return i18n.Err("%s not found", path)
	}
	return e.opts.OpenFile(path)
}

// OpenProject switches to a known project.
func (e *Engine) OpenProject(path string) error {
	p, err := e.projectAt(path)
	if err != nil {
		return err
	}
	if err := e.store.OpenProject(p.ID, e.now()); err != nil {
		return err
	}
	return e.load(p)
}

// RemoveProject takes a project off the list. Its files are not touched.
func (e *Engine) RemoveProject(path string) error {
	p, err := e.projectAt(path)
	if err != nil {
		return err
	}
	if err := e.mustBeIdle(p); err != nil {
		return err
	}
	if err := e.store.RemoveProject(p.ID); err != nil {
		return err
	}
	return e.openLast()
}

// mustBeIdle keeps agents from running on where nobody sees them.
func (e *Engine) mustBeIdle(p store.Project) error {
	row, err := e.store.PlanByProject(p.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	tasks, err := e.store.Tasks(row.ID)
	if err != nil {
		return err
	}
	var open []string
	for _, t := range tasks {
		if state.Occupies(t.State) && t.State.Reason != state.ReasonSessionClosed {
			open = append(open, t.Key)
		}
	}
	if len(open) > 0 && isDir(p.Path) {
		return i18n.Err("stop the open tasks first: %s", strings.Join(open, ", "))
	}
	return nil
}

func (e *Engine) projectAt(path string) (store.Project, error) {
	projects, err := e.store.Projects()
	if err != nil {
		return store.Project{}, err
	}
	for _, p := range projects {
		if p.Path == path {
			return p, nil
		}
	}
	return store.Project{}, i18n.Err("the project is not in the list")
}

// following returns the open project. Following sessions takes no plan.
func (e *Engine) following() (store.Project, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.project.ID == 0 {
		return store.Project{}, i18n.Err("no project is open")
	}
	return e.project, nil
}

// current returns the open project and its plan.
func (e *Engine) current() (store.Project, store.Plan, error) {
	e.mu.Lock()
	project, planID := e.project, e.planID
	e.mu.Unlock()
	if planID == 0 {
		return project, store.Plan{}, i18n.Err("no plan is loaded")
	}
	row, err := e.store.Plan(planID)
	return project, row, err
}
