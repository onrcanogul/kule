package snapshot

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"kule/internal/approval"
	"kule/internal/i18n"
	"kule/internal/state"
	"kule/internal/store"
)

// forgetAfter hides a session without a task that has gone quiet: an agent
// that was closed with its window or crashed never says so.
const forgetAfter = 24 * time.Hour

// currentFor is how long a session at rest counts as work in progress.
const currentFor = 12 * time.Hour

// Current tells work in progress from old sessions: what moved lately or has
// an open question, unless the user said otherwise.
func Current(x store.Session, now time.Time) bool {
	if x.Status != state.Idle || x.Shelf != 0 {
		return x.Status != state.Idle || x.Shelf > 0
	}
	return x.Outcome.Kind == state.OutcomeAsks || now.Sub(x.SeenAt) <= currentFor
}

// Build assembles the UI's view of one plan. Fields that do not come from the
// database (collector, environment, problem, projects, hook status) are left
// for the app to fill in.
func Build(st *store.Store, planID int64, now time.Time, staleAfter time.Duration) (PlanSnapshot, error) {
	snap := Empty(now)
	plan, err := st.Plan(planID)
	if err != nil {
		return snap, err
	}
	tasks, err := st.Tasks(planID)
	if err != nil {
		return snap, err
	}
	lastEvents, err := st.LastTaskEvents(planID)
	if err != nil {
		return snap, err
	}
	pending, asking, err := openRequests(st)
	if err != nil {
		return snap, err
	}
	sessions, err := st.OpenSessions()
	if err != nil {
		return snap, err
	}

	snap.Plan = Plan{
		Name: plan.Name, RunState: plan.RunState, Changed: plan.Changed, MaxParallel: plan.MaxParallel, AutoAdvance: plan.AutoAdvance,
		TotalCount: len(tasks), StartedAt: store.FormatTime(plan.StartedAt),
	}
	status := map[string]state.Status{}
	for _, t := range tasks {
		status[t.Key] = t.State.Status
	}
	agents := map[string]*AgentView{}
	agentOf := map[int64]string{}
	var finished time.Time
	var waiting []store.Task

	for _, t := range tasks {
		view, err := taskView(st, t, status, lastEvents, pending, now, staleAfter)
		if err != nil {
			return snap, err
		}
		if len(snap.Phases) == 0 || snap.Phases[len(snap.Phases)-1].Key != t.PhaseKey {
			snap.Phases = append(snap.Phases, PhaseView{Key: t.PhaseKey, Name: t.PhaseName})
		}
		phase := &snap.Phases[len(snap.Phases)-1]
		phase.Tasks = append(phase.Tasks, view)

		if t.State.Status == state.Done {
			phase.DoneCount++
			snap.Plan.DoneCount++
			if t.State.FinishedAt.After(finished) {
				finished = t.State.FinishedAt
			}
		}
		if state.Occupies(t.State) {
			snap.Plan.ActiveSessions++
		}
		if state.IsAttention(t.State.Status) {
			waiting = append(waiting, t)
		}
		if agents[t.Agent] == nil {
			agents[t.Agent] = &AgentView{Name: t.Agent, TaskKeys: []string{}}
		}
		if state.HoldsSlot(t.State.Status) || state.IsAttention(t.State.Status) {
			agents[t.Agent].TaskKeys = append(agents[t.Agent].TaskKeys, t.Key)
			agentOf[t.ID] = t.Agent
		}
	}
	if snap.Plan.TotalCount > 0 && snap.Plan.DoneCount == snap.Plan.TotalCount {
		snap.Plan.FinishedAt = store.FormatTime(finished)
	}
	slices.SortStableFunc(waiting, func(a, b store.Task) int { return a.State.Since.Compare(b.State.Since) })
	for _, t := range waiting {
		snap.Attention = append(snap.Attention, t.Key)
	}
	counted := map[int64]bool{}
	for _, x := range sessions {
		if name := agentOf[x.TaskID]; name != "" && !counted[x.TaskID] {
			counted[x.TaskID] = true
			agents[name].OpenSessions++
		}
	}
	snap.Unmatched = unmatched(sessions, asking, now, staleAfter)
	for _, a := range agents {
		snap.Agents = append(snap.Agents, *a)
	}
	slices.SortFunc(snap.Agents, func(a, b AgentView) int { return cmp.Compare(a.Name, b.Name) })
	return snap, nil
}

// Unmatched lists the sessions outside the plan. They are shown without one too.
func Unmatched(st *store.Store, now time.Time, staleAfter time.Duration) ([]UnmatchedSession, error) {
	_, asking, err := openRequests(st)
	if err != nil {
		return nil, err
	}
	sessions, err := st.OpenSessions()
	if err != nil {
		return nil, err
	}
	return unmatched(sessions, asking, now, staleAfter), nil
}

func unmatched(sessions []store.Session, asking map[int64]store.Permission, now time.Time, staleAfter time.Duration) []UnmatchedSession {
	list := []UnmatchedSession{}
	for _, x := range sessions {
		if x.TaskID != 0 {
			continue
		}
		quiet := now.Sub(x.SeenAt)
		if quiet > forgetAfter && !x.Listed {
			continue
		}
		view := UnmatchedSession{
			ID: x.ID, Agent: x.Agent, Title: x.Title, Cwd: x.Cwd, Current: Current(x, now), Note: x.Note, Status: x.Status, StatusReason: x.Reason,
			Stale: x.Status == state.Running && quiet >= staleAfter, StartedAt: store.FormatTime(x.StartedAt), LastEventAt: store.FormatTime(x.SeenAt),
		}
		if x.Status == state.Idle && x.Outcome.Kind != "" {
			view.Outcome = &Outcome{Kind: x.Outcome.Kind, Text: x.Outcome.Text}
		}
		if p, ok := asking[x.ID]; ok {
			view.Status, view.StatusReason = state.Waiting, state.ReasonPermission
			view.Request = &SessionRequest{ID: p.ID, Tool: p.Tool, Detail: p.Detail, ExpiresAt: store.FormatTime(p.ExpiresAt)}
		}
		list = append(list, view)
	}
	rank := func(x UnmatchedSession) int {
		switch {
		case x.NeedsUser():
			return 0
		case x.Status == state.Running:
			return 1
		case x.Outcome != nil && x.Outcome.Kind == state.OutcomeWaits:
			return 2
		}
		return 3
	}
	slices.SortStableFunc(list, func(a, b UnmatchedSession) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(b.LastEventAt, a.LastEventAt))
	})
	return list
}

// Empty is the snapshot shown before any plan is loaded. Lists are never null.
func Empty(now time.Time) PlanSnapshot {
	return PlanSnapshot{
		Projects: []Project{}, Phases: []PhaseView{}, Attention: []string{}, Decisions: []Decision{}, WorkSheet: WorkSheet{Found: []string{}}, Agents: []AgentView{},
		Environment: Environment{Hooks: map[string]HookStatus{}},
		Language:    i18n.Current(),
		Approvals:   Approvals{Mode: string(approval.Ask), Recent: []Answered{}},
		Unmatched:   []UnmatchedSession{}, Plan: Plan{RunState: store.Idle, MaxParallel: 3, AutoAdvance: true},
		GeneratedAt: store.FormatTime(now),
	}
}

// openRequests returns the oldest open request per task and, for sessions
// outside the plan, per session.
func openRequests(st *store.Store) (tasks, sessions map[int64]store.Permission, err error) {
	list, err := st.PendingPermissions()
	tasks, sessions = map[int64]store.Permission{}, map[int64]store.Permission{}
	for _, p := range list {
		by, id := tasks, p.TaskID
		if id == 0 {
			by, id = sessions, p.SessionID
		}
		if _, seen := by[id]; !seen { // oldest first
			by[id] = p
		}
	}
	return tasks, sessions, err
}

func taskView(st *store.Store, t store.Task, status map[string]state.Status, lastEvents map[int64]store.EventRow,
	pending map[int64]store.Permission, now time.Time, staleAfter time.Duration) (TaskView, error) {
	v := TaskView{
		Key: t.Key, Title: t.Title, Status: t.State.Status, StatusReason: t.State.Reason,
		Agent: t.Agent, Needs: t.Needs, Branch: t.Branch, VerifyCmd: t.VerifyCmd, LastMessage: t.State.LastMessage,
		Stale: state.IsStale(t.State, now, staleAfter),
	}
	if v.Needs == nil {
		v.Needs = []string{}
	}
	if t.State.Status != state.Blocked {
		v.Since = store.FormatTime(t.State.Since)
	} else {
		for _, need := range t.Needs {
			if status[need] != state.Done {
				v.WaitingFor = need
				break
			}
		}
	}
	if len(t.Needs) > 1 && t.Worktree != "" && t.State.Status != state.Done {
		v.MergeHint = t.Needs[1:]
	}
	if e, ok := lastEvents[t.ID]; ok {
		v.LastEvent = &TaskEvent{At: store.FormatTime(e.ReceivedAt), Kind: e.Kind, Summary: e.Summary}
	}
	switch run, err := st.LastVerify(t.ID); {
	case err == nil:
		v.LastVerify = &VerifyResult{Passed: run.ExitCode == 0, Summary: run.Summary, At: store.FormatTime(run.FinishedAt)}
	case !errors.Is(err, store.ErrNotFound):
		return v, err
	}
	if state.IsAttention(t.State.Status) {
		a, err := attention(st, t, v.LastVerify, pending)
		if err != nil {
			return v, err
		}
		v.Attention = &a
	}
	return v, nil
}

// attention implements the sentence and button table in docs/06-interface.md.
func attention(st *store.Store, t store.Task, verify *VerifyResult, pending map[int64]store.Permission) (Attention, error) {
	a := Attention{Since: store.FormatTime(t.State.Since)}
	switch {
	case t.State.Status == state.Review:
		a.Kind, a.Primary, a.Secondary = AttentionReview, ActionRunVerify, ActionOpenDiff
		if t.VerifyCmd == "" {
			a.Primary = ActionMarkDone
		}
	case t.State.Status == state.Failed:
		a.Kind, a.Primary, a.Secondary = AttentionFailed, ActionRetry, ActionOpenLog
		if verify != nil {
			a.Detail = verify.Summary
		}
	case t.State.Reason == state.ReasonSessionClosed:
		a.Kind, a.Primary, a.Secondary = AttentionSessionClosed, ActionRestart, ActionMarkDone
	case t.State.Reason == state.ReasonNoSignal:
		a.Kind, a.Primary, a.Secondary = AttentionNoSignal, ActionOpenTerminal, ActionStop
	case t.State.Reason == state.ReasonPermission, t.State.Reason == state.ReasonPermissionTerminal:
		if p, ok := pending[t.ID]; ok {
			a.Kind, a.Primary, a.Secondary = AttentionPermission, ActionAllow, ActionDeny
			a.PermissionID, a.Tool = p.ID, p.Tool
			a.Detail, a.ExpiresAt = p.Detail, store.FormatTime(p.ExpiresAt)
			return a, nil
		}
		// Nobody is holding the hook open, so only the terminal can answer.
		a.Kind, a.Primary, a.Secondary = AttentionPermissionTerminal, ActionOpenTerminal, ActionStop
		events, err := st.TaskEvents(t.ID, 20)
		if err != nil {
			return a, err
		}
		for _, e := range events {
			if e.Kind == string(state.PermissionRequested) {
				a.Detail = e.Summary
				break
			}
		}
	default:
		a.Kind, a.Primary, a.Secondary = AttentionTurnEnded, ActionOpenTerminal, ActionMarkDone
	}
	return a, nil
}
