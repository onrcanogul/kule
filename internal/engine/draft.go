package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/plan"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// draftTimeout is long because the agent looks through the project first.
const draftTimeout = 10 * time.Minute

// draft is a request for new tasks. It lives in memory only: until the user
// accepts it, it is nothing but an answer on screen.
type draft struct {
	id      int64
	request string
	status  snapshot.DraftStatus
	err     error
	started time.Time
	answer  plan.Draft // as given, to be changed later
	tasks   plan.Draft // with the ids they get in the plan
	cancel  context.CancelFunc
	before  *draft // the proposal this one is meant to replace
}

// plannerRules tells the agent what kule does with its answer. The user never
// sees it, so it is not translated.
const plannerRules = `Split the request below into tasks for coding agents. Look through this repository first: read CLAUDE.md, the README and the code that the request touches. You cannot change anything here.

How the tasks are run:
- Phases run at the same time. Tasks inside a phase run one after another, in the order given.
- Each task is done by a fresh agent in its own git worktree. It sees only its own prompt and the repository, not this request and not the other prompts.
- A task starts from the commits of the task it builds on: the one before it in its phase, or the first id in "needs" when that is given. It does not see the work of any other unfinished task.
- Two phases must not change the same files.

Rules for the answer:
- Use as few tasks as the request needs. One task is a good answer for a small request. Split only where work can run at the same time or where a result should be checked before going on.
- "id": short and unique, such as 1a, 1b, 2a. "needs" lists ids of this answer, and only when a task has to wait for another phase.
- "title": at most six words.
- "prompt": everything the agent has to know: the goal, the files to look at, the limits, and when it is finished. Keep every limit that the request states.
- "verify": one shell command, run at the root of the worktree, that exits with 0 only if the task is done. Use the test and build commands of this project. Leave it out when no command can tell; the user then looks at the work. Never put a sentence there.
- "name": a short name for the whole request.
- Do not repeat work that kule.yaml already lists, if that file exists.
- Write names, titles and prompts in the language of the request.
`

// DraftPlan has the planner split a request into tasks. When a proposal is
// already there, text says what to change about it.
func (e *Engine) DraftPlan(text string) error {
	if text = strings.TrimSpace(text); text == "" {
		return i18n.Err("write what you want done first")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	p, problem := e.project, e.problem
	if p.ID == 0 {
		return i18n.Err("no project is open")
	}
	if problem != nil && problem.Kind != snapshot.ProblemPlanMissing {
		return i18n.Err("kule.yaml has errors, fix them first")
	}
	if e.closed {
		return e.ctx.Err()
	}
	old := e.drafts[p.ID]
	if old != nil && old.status == snapshot.DraftWorking {
		return i18n.Err("a proposal is already being written")
	}
	request, question := text, plannerRules+"\nThe request:\n"+text
	if old != nil && old.status == snapshot.DraftReady {
		before, err := json.Marshal(old.answer)
		if err != nil {
			return err
		}
		request = old.request + "\n\n" + text
		question = plannerRules + "\nThe request:\n" + old.request + "\n\nYour answer so far:\n" + string(before) +
			"\n\nChange it as follows and give the whole answer again:\n" + text
	}
	ctx, cancel := context.WithTimeout(e.ctx, draftTimeout)
	e.draftID++
	d := &draft{id: e.draftID, request: request, status: snapshot.DraftWorking, started: e.now(), cancel: cancel}
	if old != nil && old.status == snapshot.DraftReady {
		d.before = old
	}
	e.drafts[p.ID] = d
	e.wg.Go(func() {
		defer cancel()
		answer, tasks, err := e.propose(ctx, p, question)
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = i18n.Err("claude did not answer within %d minutes", int(draftTimeout.Minutes()))
		}
		e.mu.Lock()
		dropped := e.drafts[p.ID] != d
		d.answer, d.tasks, d.err, d.status = answer, tasks, err, snapshot.DraftReady
		switch {
		case err != nil && d.before != nil: // still good, only not changed
			d.request, d.answer, d.tasks = d.before.request, d.before.answer, d.before.tasks
		case err != nil:
			d.status = snapshot.DraftFailed
		}
		d.before = nil
		e.mu.Unlock()
		if dropped || e.ctx.Err() != nil {
			return
		}
		if err != nil {
			e.log.Error("plan proposal", "project", p.Path, "error", err)
		}
		e.touch()
		e.announceDraft(p, tasks, err)
	})
	e.touch()
	return nil
}

func (e *Engine) propose(ctx context.Context, p store.Project, question string) (answer, tasks plan.Draft, err error) {
	r, err := e.runner()
	if err != nil {
		return answer, tasks, err
	}
	printed, runErr := r.Ask(ctx, p.Path, question, agents.Planner.PlanCommand(plan.DraftSchema)...)
	if runErr != nil && strings.TrimSpace(printed) == "" {
		return answer, tasks, runErr
	}
	raw, err := agents.Planner.PlanAnswer(printed)
	if err != nil {
		return answer, tasks, errors.Join(err, runErr)
	}
	if answer, err = plan.ParseDraft(raw); err != nil {
		return answer, tasks, err
	}
	// A proposal that would not fit the file is not worth showing.
	tasks, _, err = e.fit(p, answer)
	return answer, tasks, err
}

// fit gives a proposal its ids and returns the plan file with it.
func (e *Engine) fit(p store.Project, answer plan.Draft) (tasks plan.Draft, file []byte, err error) {
	raw, err := os.ReadFile(filepath.Join(p.Path, planName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return tasks, nil, err
	}
	var used []string
	if raw != nil {
		now, err := plan.Parse(planName, raw)
		if err != nil {
			return tasks, nil, err
		}
		for _, phase := range now.Phases {
			used = append(used, phase.Key)
			for _, t := range phase.Tasks {
				used = append(used, t.Key)
			}
		}
	}
	row, err := e.store.PlanByProject(p.ID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return tasks, nil, err
	}
	known, err := e.store.AllTasks(row.ID)
	if err != nil {
		return tasks, nil, err
	}
	for _, t := range known {
		used = append(used, t.Key)
	}
	if tasks, err = answer.Number(used); err != nil {
		return tasks, nil, err
	}
	base := ""
	if raw == nil { // where the user works now, which need not be the main branch (K-28)
		if out, err := exec.Command("git", "-C", p.Path, "symbolic-ref", "--quiet", "--short", "HEAD").Output(); err == nil {
			base = strings.TrimSpace(string(out))
		}
	}
	file, err = tasks.Append(raw, base)
	return tasks, file, err
}

// AcceptDraft writes a proposal into the plan and, with start, starts the plan.
// The user saw the check commands in the proposal, so they count as approved
// unless others are still waiting for that.
func (e *Engine) AcceptDraft(id int64, start bool) error {
	e.mu.Lock()
	p := e.project
	d := e.drafts[p.ID]
	if d == nil || d.id != id || d.status != snapshot.DraftReady {
		e.mu.Unlock()
		return i18n.Err("the proposal has changed, look at it again")
	}
	delete(e.drafts, p.ID) // a second click finds nothing
	e.mu.Unlock()
	keep := func(err error) error {
		e.mu.Lock()
		if e.drafts[p.ID] == nil {
			e.drafts[p.ID] = d
		}
		e.mu.Unlock()
		e.touch()
		return err
	}
	shown, err := e.approved(p)
	if err != nil {
		return keep(err)
	}
	tasks, file, err := e.fit(p, d.answer)
	if err != nil {
		return keep(err)
	}
	if err := os.WriteFile(filepath.Join(p.Path, planName), file, 0o644); err != nil {
		return keep(i18n.Err("kule.yaml could not be written: %w", err))
	}
	if err := e.load(p); err != nil {
		return err
	}
	row, err := e.store.PlanByProject(p.ID)
	if err != nil {
		return err
	}
	if shown != nil {
		if err := e.trustShown(row.ID, append(shown, tasks.Commands()...)); err != nil {
			return err
		}
	}
	if start {
		return e.SetRunState(store.Running)
	}
	e.schedule(row.ID)
	return nil
}

// approved returns the check commands the user has approved so far, or nil
// when some are still waiting for that.
func (e *Engine) approved(p store.Project) ([]string, error) {
	row, err := e.store.PlanByProject(p.ID)
	if errors.Is(err, store.ErrNotFound) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if pending, err := e.pendingCommands(row.ID); err != nil || len(pending) > 0 {
		return nil, err
	}
	tasks, err := e.store.Tasks(row.ID)
	return append([]string{}, verifyCommands(tasks)...), err
}

// trustShown approves the commands of a plan if the user saw all of them.
func (e *Engine) trustShown(planID int64, shown []string) error {
	pending, err := e.pendingCommands(planID)
	if err != nil || slices.ContainsFunc(pending, func(c string) bool { return !slices.Contains(shown, c) }) {
		return err
	}
	return e.store.Trust(planID, commandsHash(pending))
}

// DropDraft throws a proposal away. While a change to one is being written, it
// only gives up the change.
func (e *Engine) DropDraft(id int64) error {
	e.mu.Lock()
	if d := e.drafts[e.project.ID]; d != nil && d.id == id {
		d.cancel()
		delete(e.drafts, e.project.ID)
		if d.before != nil {
			e.drafts[e.project.ID] = d.before
		}
	}
	e.mu.Unlock()
	e.touch()
	return nil
}

func (e *Engine) draftView(projectID int64) *snapshot.Draft {
	e.mu.Lock()
	defer e.mu.Unlock()
	d := e.drafts[projectID]
	if d == nil {
		return nil
	}
	view := &snapshot.Draft{ID: d.id, Status: d.status, Request: d.request, StartedAt: store.FormatTime(d.started), Phases: []snapshot.DraftPhase{}}
	if d.err != nil {
		view.Error = d.err.Error()
	}
	tasks := d.tasks
	if d.before != nil {
		tasks = d.before.tasks // stays on screen until the change is there
	}
	for _, p := range tasks.Phases {
		phase := snapshot.DraftPhase{Key: p.Key, Name: p.Name}
		for _, t := range p.Tasks {
			phase.Tasks = append(phase.Tasks, snapshot.DraftTask{
				Key: t.Key, Title: t.Title, Prompt: t.Prompt, VerifyCmd: strings.TrimSpace(t.Verify), Needs: append([]string{}, t.Needs...),
			})
		}
		view.Phases = append(view.Phases, phase)
	}
	return view
}

// announceDraft tells the user, who has gone elsewhere meanwhile.
func (e *Engine) announceDraft(p store.Project, d plan.Draft, failed error) {
	e.mu.Lock()
	wanted := e.cfg.Notifications != config.NotifyOff
	e.mu.Unlock()
	if !wanted || e.opts.Notify == nil {
		return
	}
	n := Notice{Project: p.Path, Title: i18n.T("the new plan waits for your approval"), Body: d.Name}
	if failed != nil {
		n.Title, n.Body = i18n.T("the new plan could not be prepared"), state.OneLine(failed.Error(), noticeLength)
	}
	e.opts.Notify(n)
}
