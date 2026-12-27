package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"kule/internal/state"
)

type Project struct {
	ID       int64
	Name     string
	Path     string
	Approval string // what runs there without asking: ask, safe or all
}

type Plan struct {
	ID          int64
	ProjectID   int64
	Name        string
	FileHash    string
	MaxParallel int
	AutoAdvance bool
	AutoVerify  bool
	RunState    string
	TrustedHash string
	StartedAt   time.Time
	Base        string // branch that tasks start from; empty for the main branch
	Changed     bool   // the user has to say what becomes of finished tasks
}

// Plan run states.
const (
	Idle    = "idle"
	Running = "running"
	Paused  = "paused"
)

type Task struct {
	ID        int64
	PlanID    int64
	Key       string
	PhaseKey  string
	PhaseName string
	Title     string
	Prompt    string
	Agent     string // effective agent, override included
	VerifyCmd string
	Removed   bool
	Branch    string
	Base      string
	Worktree  string
	TmuxName  string
	Needs     []string
	State     state.TaskState
}

type Session struct {
	ID           int64
	TaskID       int64 // zero when unmatched
	Agent        string
	AgentSession string
	Cwd          string
	TmuxName     string
	StartedAt    time.Time
	EndedAt      time.Time
	Title        string
	Status       state.Status // see state.Watch
	Reason       string
	SeenAt       time.Time     // last event
	Shelf        int           // where the user put it: 1 current, -1 old, 0 undecided
	Note         string        // the user's own
	Outcome      state.Outcome // of the last turn
	Listed       bool          // in the agent's own session list
}

type EventRow struct {
	ID         int64
	UID        string
	ReceivedAt time.Time
	Agent      string
	SessionID  int64
	TaskID     int64
	Kind       string
	Summary    string
	Raw        string
}

type Permission struct {
	ID        int64
	TaskID    int64
	SessionID int64
	Tool      string
	Detail    string
	Raw       string
	Decision  string // empty while pending
	CreatedAt time.Time
	ExpiresAt time.Time
}

type VerifyRun struct {
	ID         int64
	TaskID     int64
	Command    string
	ExitCode   int
	Summary    string
	LogPath    string
	StartedAt  time.Time
	FinishedAt time.Time
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// --- projects ---

// AddProject registers path, or restores it when it was removed before.
func (s *Store) AddProject(name, path string, now time.Time) (Project, error) {
	p := Project{Name: name, Path: path}
	err := s.write(func(tx *sql.Tx) error {
		return tx.QueryRow(`INSERT INTO projects (name, path, opened_at, created_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (path) DO UPDATE SET removed = 0, name = excluded.name, opened_at = excluded.opened_at
			RETURNING id, approval`, name, path, FormatTime(now), FormatTime(now)).Scan(&p.ID, &p.Approval)
	})
	return p, err
}

// Projects lists known projects by name.
func (s *Store) Projects() ([]Project, error) {
	return query(s.db, func(r *sql.Rows, p *Project) error { return r.Scan(&p.ID, &p.Name, &p.Path, &p.Approval) },
		`SELECT id, name, path, approval FROM projects WHERE removed = 0 ORDER BY name, path`)
}

// LastProject returns the most recently opened project.
func (s *Store) LastProject() (Project, error) {
	var p Project
	err := s.db.QueryRow(`SELECT id, name, path, approval FROM projects WHERE removed = 0
		ORDER BY opened_at DESC, id DESC LIMIT 1`).Scan(&p.ID, &p.Name, &p.Path, &p.Approval)
	return p, one(err)
}

// SetApproval changes what runs in a project without asking.
func (s *Store) SetApproval(id int64, mode string) error {
	return s.exec(`UPDATE projects SET approval = ? WHERE id = ?`, mode, id)
}

// OpenProject remembers the project as the current one.
func (s *Store) OpenProject(id int64, now time.Time) error {
	return s.exec(`UPDATE projects SET opened_at = ? WHERE id = ?`, FormatTime(now), id)
}

// RemoveProject hides a project from the list; files and history stay.
func (s *Store) RemoveProject(id int64) error {
	return s.exec(`UPDATE projects SET removed = 1 WHERE id = ?`, id)
}

func (s *Store) exec(q string, args ...any) error {
	return s.write(func(tx *sql.Tx) error {
		_, err := tx.Exec(q, args...)
		return err
	})
}

// --- plans ---

const planColumns = `id, project_id, name, file_hash, max_parallel, auto_advance, auto_verify, run_state, trusted_hash, started_at, changed, base`

func scanPlan(row interface{ Scan(...any) error }, p *Plan) error {
	return row.Scan(&p.ID, &p.ProjectID, &p.Name, &p.FileHash, &p.MaxParallel, &p.AutoAdvance, &p.AutoVerify,
		&p.RunState, &p.TrustedHash, stamp{&p.StartedAt}, &p.Changed, &p.Base)
}

func (s *Store) Plan(id int64) (Plan, error) {
	var p Plan
	return p, one(scanPlan(s.db.QueryRow(`SELECT `+planColumns+` FROM plans WHERE id = ?`, id), &p))
}

func (s *Store) PlanByProject(projectID int64) (Plan, error) {
	var p Plan
	return p, one(scanPlan(s.db.QueryRow(`SELECT `+planColumns+` FROM plans WHERE project_id = ?`, projectID), &p))
}

// Plans lists the plans of every listed project.
func (s *Store) Plans() ([]Plan, error) {
	return query(s.db, func(r *sql.Rows, p *Plan) error { return scanPlan(r, p) },
		`SELECT `+planColumns+` FROM plans WHERE project_id IN (SELECT id FROM projects WHERE removed = 0) ORDER BY id`)
}

func (s *Store) SetMaxParallel(planID int64, n int) error {
	return s.exec(`UPDATE plans SET max_parallel = ? WHERE id = ?`, n, planID)
}

func (s *Store) SetAutoAdvance(planID int64, on bool) error {
	return s.exec(`UPDATE plans SET auto_advance = ? WHERE id = ?`, on, planID)
}

// SetRunState changes the run state and stamps the first start.
func (s *Store) SetRunState(planID int64, runState string, now time.Time) error {
	return s.exec(`UPDATE plans SET run_state = ?1,
		started_at = CASE WHEN ?1 = 'running' THEN COALESCE(started_at, ?2) ELSE started_at END
		WHERE id = ?3`, runState, FormatTime(now), planID)
}

// SetPlanChanged opens or closes the question what becomes of finished tasks.
func (s *Store) SetPlanChanged(planID int64, changed bool) error {
	return s.exec(`UPDATE plans SET changed = ? WHERE id = ?`, changed, planID)
}

// AllTasks lists every task the plan ever had, without Needs.
func (s *Store) AllTasks(planID int64) ([]Task, error) {
	return query(s.db, func(r *sql.Rows, t *Task) error { return scanTask(r, t) },
		`SELECT `+taskColumns+` FROM tasks WHERE plan_id = ? ORDER BY id`, planID)
}

// ForgetProgress puts a plan back to where it was before its first start.
// Task states change through events; this is the rest.
func (s *Store) ForgetProgress(planID int64, now time.Time) error {
	return s.write(func(tx *sql.Tx) error {
		for _, q := range []string{
			`UPDATE tasks SET branch = '', base = '', worktree = '', tmux_name = '', agent_override = '' WHERE plan_id = ?`,
			`DELETE FROM verify_runs WHERE task_id IN (SELECT id FROM tasks WHERE plan_id = ?)`,
			`UPDATE plans SET changed = 0, run_state = 'idle', started_at = NULL WHERE id = ?`,
		} {
			if _, err := tx.Exec(q, planID); err != nil {
				return err
			}
		}
		return settleDeps(tx, planID, now)
	})
}

// Trust records that the user approved the verify commands with this hash.
func (s *Store) Trust(planID int64, hash string) error {
	return s.exec(`UPDATE plans SET trusted_hash = ? WHERE id = ?`, hash, planID)
}

// --- tasks ---

const taskColumns = `id, plan_id, key, phase_key, phase_name, title, prompt,
	CASE agent_override WHEN '' THEN agent ELSE agent_override END,
	verify_cmd, removed, branch, base, worktree, tmux_name,
	status, status_reason, done_in_turn, last_message, since, last_event_at, started_at, finished_at`

func scanTask(row interface{ Scan(...any) error }, t *Task) error {
	return row.Scan(&t.ID, &t.PlanID, &t.Key, &t.PhaseKey, &t.PhaseName, &t.Title, &t.Prompt, &t.Agent,
		&t.VerifyCmd, &t.Removed, &t.Branch, &t.Base, &t.Worktree, &t.TmuxName,
		&t.State.Status, &t.State.Reason, &t.State.DoneInTurn, &t.State.LastMessage,
		stamp{&t.State.Since}, stamp{&t.State.LastEventAt}, stamp{&t.State.StartedAt}, stamp{&t.State.FinishedAt})
}

type querier interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

func query[T any](q querier, scan func(*sql.Rows, *T) error, text string, args ...any) ([]T, error) {
	rows, err := q.Query(text, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// Tasks returns a plan's tasks in phase and position order. Tasks removed from
// the file are included only while they still hold a session.
func (s *Store) Tasks(planID int64) ([]Task, error) { return tasks(s.db, planID) }

func tasks(q querier, planID int64) ([]Task, error) {
	list, err := query(q, func(r *sql.Rows, t *Task) error { return scanTask(r, t) },
		`SELECT `+taskColumns+` FROM tasks
		 WHERE plan_id = ? AND (removed = 0 OR status IN ('running', 'waiting', 'verifying'))
		 ORDER BY phase_position, position, id`, planID)
	if err != nil {
		return nil, err
	}
	type dep struct {
		task int64
		key  string
	}
	deps, err := query(q, func(r *sql.Rows, d *dep) error { return r.Scan(&d.task, &d.key) },
		`SELECT d.task_id, n.key FROM task_deps d
		 JOIN tasks n ON n.id = d.needs_id JOIN tasks t ON t.id = d.task_id
		 WHERE t.plan_id = ? ORDER BY d.task_id, d.position`, planID)
	if err != nil {
		return nil, err
	}
	needs := map[int64][]string{}
	for _, d := range deps {
		needs[d.task] = append(needs[d.task], d.key)
	}
	for i := range list {
		list[i].Needs = needs[list[i].ID]
	}
	return list, nil
}

// Task returns one task by id, without Needs.
func (s *Store) Task(id int64) (Task, error) {
	var t Task
	return t, one(scanTask(s.db.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id), &t))
}

// TaskByKey returns one task by its plan key, without Needs.
func (s *Store) TaskByKey(planID int64, key string) (Task, error) {
	var t Task
	return t, one(scanTask(s.db.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE plan_id = ? AND key = ?`, planID, key), &t))
}

// TasksWithWorktree lists tasks that own a worktree, for matching by directory.
func (s *Store) TasksWithWorktree() ([]Task, error) {
	return query(s.db, func(r *sql.Rows, t *Task) error { return scanTask(r, t) },
		`SELECT `+taskColumns+` FROM tasks WHERE worktree <> ''`)
}

// SetWorkspace records where a task runs.
func (s *Store) SetWorkspace(taskID int64, branch, base, worktree, tmux string) error {
	return s.exec(`UPDATE tasks SET branch = ?, base = ?, worktree = ?, tmux_name = ? WHERE id = ?`,
		branch, base, worktree, tmux, taskID)
}

// SetAgent overrides the agent chosen in the plan file.
func (s *Store) SetAgent(taskID int64, agent string) error {
	return s.exec(`UPDATE tasks SET agent_override = ? WHERE id = ?`, agent, taskID)
}

// --- events ---

// RawUID is the UID of the normalized event derived from a raw one. It keeps
// interpretation idempotent.
func RawUID(rawID int64) string { return fmt.Sprintf("raw:%d", rawID) }

func insertEvent(tx *sql.Tx, e EventRow) (int64, error) {
	var uid any
	if e.UID != "" {
		uid = e.UID
	}
	if e.Raw == "" {
		e.Raw = "{}"
	}
	res, err := tx.Exec(`INSERT INTO events (uid, received_at, agent, session_id, task_id, kind, summary, raw)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (uid) DO NOTHING`,
		uid, FormatTime(e.ReceivedAt), e.Agent, nullID(e.SessionID), nullID(e.TaskID), e.Kind, e.Summary, e.Raw)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return 0, err
	}
	return res.LastInsertId()
}

// AppendEvent stores an event without touching any task. It returns zero when
// an event with the same UID is already stored.
func (s *Store) AppendEvent(e EventRow) (int64, error) {
	var id int64
	err := s.tx(func(tx *sql.Tx) (err error) {
		id, err = insertEvent(tx, e)
		return err
	})
	return id, err
}

// Applied is the outcome of one event.
type Applied struct {
	Before  state.TaskState
	Task    Task
	Effects []state.Effect
}

// Apply runs ev through the state machine, storing the event and the new task
// state in one transaction. row supplies the metadata of the stored event.
func (s *Store) Apply(taskID int64, ev state.Event, row EventRow) (Applied, error) {
	var out Applied
	err := s.write(func(tx *sql.Tx) (err error) {
		out, err = apply(tx, taskID, ev, row)
		return err
	})
	return out, err
}

func apply(tx *sql.Tx, taskID int64, ev state.Event, row EventRow) (Applied, error) {
	var out Applied
	if err := scanTask(tx.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, taskID), &out.Task); err != nil {
		return out, one(err)
	}
	row.TaskID, row.Kind, row.Summary, row.Raw = taskID, string(ev.Kind), ev.Summary, encodeEvent(ev, row.Raw)
	out.Before = out.Task.State
	if id, err := insertEvent(tx, row); err != nil || id == 0 {
		return out, err // zero: this event was applied before
	}
	out.Task.State, out.Effects = state.Reduce(out.Before, ev, row.ReceivedAt)
	return out, updateTaskState(tx, taskID, out.Task.State)
}

func updateTaskState(tx *sql.Tx, id int64, t state.TaskState) error {
	_, err := tx.Exec(`UPDATE tasks SET status = ?, status_reason = ?, done_in_turn = ?, last_message = ?,
		since = ?, last_event_at = ?, started_at = ?, finished_at = ? WHERE id = ?`,
		t.Status, t.Reason, t.DoneInTurn, t.LastMessage,
		nullTime(t.Since), nullTime(t.LastEventAt), nullTime(t.StartedAt), nullTime(t.FinishedAt), id)
	return err
}

// storedEvent is the raw column of a normalized event: enough to replay it,
// plus the untouched agent payload.
type storedEvent struct {
	Action  state.Action    `json:"action,omitempty"`
	Verify  bool            `json:"verify,omitempty"`
	Tool    string          `json:"tool,omitempty"`
	Message string          `json:"message,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func encodeEvent(ev state.Event, payload string) string {
	se := storedEvent{Action: ev.Action, Verify: ev.Verify, Tool: ev.Tool, Message: ev.Message}
	if json.Valid([]byte(payload)) {
		se.Payload = json.RawMessage(payload)
	}
	raw, err := json.Marshal(se)
	if err != nil { // only strings, bools and checked JSON above
		return "{}"
	}
	return string(raw)
}

// DecodeEvent restores a normalized event from its stored row.
func DecodeEvent(row EventRow) (state.Event, error) {
	var se storedEvent
	if err := json.Unmarshal([]byte(row.Raw), &se); err != nil {
		return state.Event{}, err
	}
	return state.Event{Kind: state.Kind(row.Kind), Action: se.Action, Verify: se.Verify, Tool: se.Tool,
		Message: se.Message, Summary: row.Summary}, nil
}

const eventColumns = `id, COALESCE(uid, ''), received_at, agent, COALESCE(session_id, 0), COALESCE(task_id, 0), kind, summary, raw`

func scanEvent(r *sql.Rows, e *EventRow) error {
	return r.Scan(&e.ID, &e.UID, stamp{&e.ReceivedAt}, &e.Agent, &e.SessionID, &e.TaskID, &e.Kind, &e.Summary, &e.Raw)
}

// TaskEvents returns the newest events of a task, newest first.
func (s *Store) TaskEvents(taskID int64, limit int) ([]EventRow, error) {
	return query(s.db, scanEvent, `SELECT `+eventColumns+` FROM events WHERE task_id = ? ORDER BY id DESC LIMIT ?`, taskID, limit)
}

// EventHistory returns every event of a task, oldest first.
func (s *Store) EventHistory(taskID int64) ([]EventRow, error) {
	return query(s.db, scanEvent, `SELECT `+eventColumns+` FROM events WHERE task_id = ? ORDER BY id`, taskID)
}

// LastTaskEvents returns the newest event of each task in a plan. Events of a
// session that no longer belongs to the task do not count.
func (s *Store) LastTaskEvents(planID int64) (map[int64]EventRow, error) {
	rows, err := query(s.db, scanEvent, `SELECT `+eventColumns+` FROM events WHERE id IN (
		SELECT MAX(e.id) FROM events e JOIN tasks t ON t.id = e.task_id
		LEFT JOIN sessions s ON s.id = e.session_id
		WHERE t.plan_id = ? AND (s.id IS NULL OR s.task_id = e.task_id) AND e.kind NOT IN ('ignored', 'deps_satisfied', 'deps_changed', 'slot_queued', 'slot_released')
		GROUP BY e.task_id)`, planID)
	out := map[int64]EventRow{}
	for _, r := range rows {
		out[r.TaskID] = r
	}
	return out, err
}

// LastAgentEvent returns when an agent last sent a hook event.
func (s *Store) LastAgentEvent(agent string) (time.Time, error) {
	var at time.Time
	err := s.db.QueryRow(`SELECT MAX(received_at) FROM events WHERE agent = ? AND kind = 'raw'`, agent).Scan(stamp{&at})
	return at, err
}

// UnprocessedRaw returns raw events that were stored but never interpreted,
// for example because the app stopped in between.
func (s *Store) UnprocessedRaw() ([]EventRow, error) {
	return query(s.db, scanEvent, `SELECT `+eventColumns+` FROM events r WHERE kind = 'raw'
		AND NOT EXISTS (SELECT 1 FROM events n WHERE n.uid = 'raw:' || r.id) ORDER BY id`)
}

// --- sessions ---

const sessionColumns = `id, COALESCE(task_id, 0), agent, agent_session, cwd, tmux_name, started_at, ended_at, title, status, reason, seen_at, shelf, note, outcome, outcome_text, listed = 1`

func scanSession(row interface{ Scan(...any) error }, x *Session) error {
	return row.Scan(&x.ID, &x.TaskID, &x.Agent, &x.AgentSession, &x.Cwd, &x.TmuxName, stamp{&x.StartedAt}, stamp{&x.EndedAt},
		&x.Title, &x.Status, &x.Reason, stamp{&x.SeenAt}, &x.Shelf, &x.Note, &x.Outcome.Kind, &x.Outcome.Text, &x.Listed)
}

// FindSession looks a session up by the agent's own id.
func (s *Store) FindSession(agent, agentSession string) (Session, error) {
	var x Session
	return x, one(scanSession(s.db.QueryRow(`SELECT `+sessionColumns+` FROM sessions WHERE agent = ? AND agent_session = ?`,
		agent, agentSession), &x))
}

// Session returns one session.
func (s *Store) Session(id int64) (Session, error) {
	var x Session
	return x, one(scanSession(s.db.QueryRow(`SELECT `+sessionColumns+` FROM sessions WHERE id = ?`, id), &x))
}

// SaveSession inserts a session or updates the task, directory and tmux name
// of a known one. An event for an ended session reopens it.
func (s *Store) SaveSession(x Session) (Session, error) {
	err := s.write(func(tx *sql.Tx) error {
		return scanSession(tx.QueryRow(`INSERT INTO sessions (task_id, agent, agent_session, cwd, tmux_name, started_at, status, reason)
			VALUES (?, ?, ?, ?, ?, ?, 'idle', '')
			ON CONFLICT (agent, agent_session) DO UPDATE SET
				task_id = COALESCE(excluded.task_id, task_id),
				cwd = CASE excluded.cwd WHEN '' THEN cwd ELSE excluded.cwd END,
				tmux_name = CASE excluded.tmux_name WHEN '' THEN tmux_name ELSE excluded.tmux_name END,
				ended_at = NULL
			RETURNING `+sessionColumns,
			nullID(x.TaskID), x.Agent, x.AgentSession, x.Cwd, x.TmuxName, FormatTime(x.StartedAt)), &x)
	})
	return x, err
}

// ShelveSession keeps a session among the current ones (1) or puts it with the
// old ones (-1) until it works again.
func (s *Store) ShelveSession(id int64, shelf int) error {
	return s.exec(`UPDATE sessions SET shelf = ? WHERE id = ?`, shelf, id)
}

// SetOutcome records how a session's last turn ended. It reports whether that
// is news.
func (s *Store) SetOutcome(id int64, o state.Outcome) (bool, error) {
	var n int64
	err := s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE sessions SET outcome = ?, outcome_text = ? WHERE id = ? AND (outcome <> ? OR outcome_text <> ?)`,
			o.Kind, o.Text, id, o.Kind, o.Text)
		if err == nil {
			n, err = res.RowsAffected()
		}
		return err
	})
	return n == 1, err
}

func (s *Store) NoteSession(id int64, note string) error {
	return s.exec(`UPDATE sessions SET note = ? WHERE id = ?`, note, id)
}

// SeeSession records what a session is called and what it is doing.
func (s *Store) SeeSession(id int64, title string, status state.Status, reason string, now time.Time) error {
	return s.exec(`UPDATE sessions SET title = CASE ? WHEN '' THEN title ELSE ? END, status = ?, reason = ?, seen_at = ?,
		shelf = CASE WHEN ? = 'running' THEN MAX(shelf, 0) ELSE shelf END WHERE id = ?`,
		title, title, status, reason, FormatTime(now), status, id)
}

// EndSession marks a session closed.
func (s *Store) EndSession(id int64, now time.Time) error {
	return s.exec(`UPDATE sessions SET ended_at = COALESCE(ended_at, ?) WHERE id = ?`, FormatTime(now), id)
}

// EndTaskSessions closes every open session of a task, for example after its
// terminal was killed.
func (s *Store) EndTaskSessions(taskID int64, now time.Time) error {
	return s.exec(`UPDATE sessions SET ended_at = ? WHERE task_id = ? AND ended_at IS NULL`, FormatTime(now), taskID)
}

// LatestSession returns the newest session of a task.
func (s *Store) LatestSession(taskID int64) (Session, error) {
	var x Session
	return x, one(scanSession(s.db.QueryRow(`SELECT `+sessionColumns+` FROM sessions WHERE task_id = ? ORDER BY id DESC LIMIT 1`, taskID), &x))
}

// OpenSessions lists sessions that have not ended and those the agent still
// lists, but none the user archived there.
func (s *Store) OpenSessions() ([]Session, error) {
	return query(s.db, func(r *sql.Rows, x *Session) error { return scanSession(r, x) },
		`SELECT `+sessionColumns+` FROM sessions WHERE ended_at IS NULL AND listed >= 0 OR listed = 1 ORDER BY id`)
}

// SyncSessions brings sessions in line with the agent's own list, read at the
// given time. Sessions kule opened for a task are left alone.
func (s *Store) SyncSessions(agent string, list []state.Listed, read time.Time) error {
	rows, err := query(s.db, func(r *sql.Rows, x *Session) error { return scanSession(r, x) },
		`SELECT `+sessionColumns+` FROM sessions WHERE agent = ?`, agent)
	if err != nil {
		return err
	}
	known := map[string]Session{}
	for _, x := range rows {
		known[x.AgentSession] = x
	}
	type change struct {
		Session
		listed int
	}
	var changes []change
	for _, l := range list {
		x, ok := known[l.AgentSession]
		delete(known, l.AgentSession)
		if x.TaskID != 0 || !ok && l.Archived {
			continue
		}
		if !ok {
			x = Session{Agent: agent, AgentSession: l.AgentSession, Cwd: l.Cwd, StartedAt: l.At, Status: state.Idle}
		}
		was := x
		x.Listed = !l.Archived
		if l.Title != "" {
			x.Title = l.Title
		}
		// Hooks are faster than the list, and the list calls a session that
		// asks for permission busy.
		asks := x.Status == state.Waiting && l.Status == state.Running
		if l.Status != "" && !asks && !x.SeenAt.After(read) {
			x.Status, x.Reason = l.Status, l.Reason
		}
		if l.At.After(x.SeenAt) {
			x.SeenAt = l.At
		}
		if ok && x == was {
			continue
		}
		listed := 1
		if l.Archived {
			listed = -1
		}
		changes = append(changes, change{x, listed})
	}
	for _, x := range known { // deleted in the agent
		if x.Listed {
			changes = append(changes, change{x, -1})
		}
	}
	if len(changes) == 0 {
		return nil
	}
	return s.write(func(tx *sql.Tx) error {
		for _, x := range changes {
			if _, err := tx.Exec(`INSERT INTO sessions (agent, agent_session, cwd, started_at, title, status, reason, seen_at, listed)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (agent, agent_session) DO UPDATE SET title = excluded.title, status = excluded.status,
					reason = excluded.reason, seen_at = excluded.seen_at, listed = excluded.listed,
					shelf = CASE WHEN excluded.status = 'running' THEN MAX(shelf, 0) ELSE shelf END`,
				x.Agent, x.AgentSession, x.Cwd, FormatTime(x.StartedAt), x.Title, x.Status, x.Reason, FormatTime(x.SeenAt), x.listed); err != nil {
				return err
			}
		}
		return nil
	})
}

// --- permission requests ---

const permissionColumns = `id, COALESCE(task_id, 0), COALESCE(session_id, 0), tool_name, detail, raw, COALESCE(decision, ''), created_at, expires_at`

func scanPermission(row interface{ Scan(...any) error }, p *Permission) error {
	return row.Scan(&p.ID, &p.TaskID, &p.SessionID, &p.Tool, &p.Detail, &p.Raw, &p.Decision, stamp{&p.CreatedAt}, stamp{&p.ExpiresAt})
}

func (s *Store) AddPermission(p Permission) (int64, error) {
	var id int64
	err := s.write(func(tx *sql.Tx) error {
		return tx.QueryRow(`INSERT INTO permission_requests (task_id, session_id, tool_name, detail, raw, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`, nullID(p.TaskID), nullID(p.SessionID), p.Tool, p.Detail, p.Raw,
			FormatTime(p.CreatedAt), FormatTime(p.ExpiresAt)).Scan(&id)
	})
	return id, err
}

// DecidePermission closes a pending request. It reports false when the request
// was already decided.
func (s *Store) DecidePermission(id int64, decision string, now time.Time) (bool, error) {
	var n int64
	err := s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE permission_requests SET decision = ?, decided_at = ? WHERE id = ? AND decision IS NULL`,
			decision, FormatTime(now), id)
		if err == nil {
			n, err = res.RowsAffected()
		}
		return err
	})
	return n == 1, err
}

// PendingPermissions lists undecided requests, oldest first.
func (s *Store) PendingPermissions() ([]Permission, error) {
	return query(s.db, func(r *sql.Rows, p *Permission) error { return scanPermission(r, p) },
		`SELECT `+permissionColumns+` FROM permission_requests WHERE decision IS NULL ORDER BY id`)
}

// Answered is a settled permission request and who asked.
type Answered struct {
	ID       int64
	PlanID   int64 // of the task that asked
	TaskKey  string
	Session  string // title of the session that asked
	Cwd      string
	Agent    string
	Detail   string
	Decision string
	At       time.Time
}

// AnsweredPermissions lists the last settled requests, newest first.
func (s *Store) AnsweredPermissions(limit int) ([]Answered, error) {
	return query(s.db, func(r *sql.Rows, a *Answered) error {
		return r.Scan(&a.ID, &a.PlanID, &a.TaskKey, &a.Session, &a.Cwd, &a.Agent, &a.Detail, &a.Decision, stamp{&a.At})
	}, `SELECT p.id, COALESCE(t.plan_id, 0), COALESCE(t.key, ''), COALESCE(s.title, ''), COALESCE(s.cwd, ''), COALESCE(s.agent, t.agent, ''),
			p.detail, p.decision, p.decided_at
		FROM permission_requests p LEFT JOIN tasks t ON t.id = p.task_id LEFT JOIN sessions s ON s.id = p.session_id
		WHERE p.decision IS NOT NULL ORDER BY p.id DESC LIMIT ?`, limit)
}

// ExpirePermissions closes requests left open by an earlier run.
func (s *Store) ExpirePermissions(now time.Time) error {
	return s.exec(`UPDATE permission_requests SET decision = 'expired', decided_at = ? WHERE decision IS NULL`, FormatTime(now))
}

// --- verify runs ---

const verifyColumns = `id, task_id, command, COALESCE(exit_code, 0), summary, log_path, started_at, finished_at`

func scanVerify(row interface{ Scan(...any) error }, v *VerifyRun) error {
	return row.Scan(&v.ID, &v.TaskID, &v.Command, &v.ExitCode, &v.Summary, &v.LogPath, stamp{&v.StartedAt}, stamp{&v.FinishedAt})
}

func (s *Store) StartVerify(v VerifyRun) (int64, error) {
	var id int64
	err := s.write(func(tx *sql.Tx) error {
		return tx.QueryRow(`INSERT INTO verify_runs (task_id, command, log_path, started_at) VALUES (?, ?, ?, ?) RETURNING id`,
			v.TaskID, v.Command, v.LogPath, FormatTime(v.StartedAt)).Scan(&id)
	})
	return id, err
}

func (s *Store) FinishVerify(id int64, exitCode int, summary string, now time.Time) error {
	return s.exec(`UPDATE verify_runs SET exit_code = ?, summary = ?, finished_at = ? WHERE id = ?`,
		exitCode, summary, FormatTime(now), id)
}

// LastVerify returns the newest finished run of a task.
func (s *Store) LastVerify(taskID int64) (VerifyRun, error) {
	var v VerifyRun
	return v, one(scanVerify(s.db.QueryRow(`SELECT `+verifyColumns+` FROM verify_runs
		WHERE task_id = ? AND finished_at IS NOT NULL ORDER BY id DESC LIMIT 1`, taskID), &v))
}
