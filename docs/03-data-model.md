# 03 · Data model

There are three shapes: the plan file the user writes, the database the app keeps, and the snapshot that goes to the interface.

## 1. Plan file: `kule.yaml`

It sits in the project root and is committed to the repository.

```yaml
version: 1
name: backend v1

settings:
  max_parallel: 3        # how many agents run at the same time
  base: develop          # branch the tasks start from; the main branch if omitted (K-28)
  auto_advance: true     # start a task by itself once its dependencies are done
  auto_verify: true      # run the check by itself when the agent says "I'm done"

defaults:
  agent: claude          # claude | codex
  verify: go test ./...

phases:
  - id: 1
    name: authentication
    tasks:
      - id: 1a
        title: User schema and migration
        prompt: |
          Write the User model and its migration under internal/user.
          Add the tests.
        verify: go test ./internal/user/...
      - id: 1b
        title: JWT login endpoint
        prompt: |
          ...
        verify: go test ./internal/auth/...
      - id: 1c
        title: Refresh token flow
        prompt: |
          ...

  - id: 2
    name: orders
    tasks:
      - id: 2a
        title: Order aggregate
        agent: codex
        prompt: |
          ...
      - id: 2b
        title: Stock reservation
        needs: [2a, 1a]    # overrides the default: can also depend on a task in another phase
        prompt: |
          ...
```

### Rules

- An `id` is unique within the plan. The format is free, but `<phase><letter>` is recommended: `1a`, `2b`.
- Ids are always read as text: `id: 1` and `id: "1"` are the same. For values that YAML takes for numbers (`1`, `0b`, `1e3`), the reader uses the raw value.
- **Default dependency:** every task in a phase depends on the task before it. The first task of a phase has no dependency.
- `base` is only for tasks that do not depend on another task; a dependent task is branched off the branch of the task it depends on. If the branch does not exist, the task is not opened; it does not silently fall back to the main branch.
- If `needs` is given, it replaces the default. An empty list (`needs: []`) means "depends on nothing".
- Phases do not depend on each other; they move forward in parallel. If an order between phases is needed, it is set up at task level with `needs`.
- If `agent` or `verify` is not given, `defaults` is used. If there is no `verify` at all, the task finishes without a check and always asks for a review.
- `prompt` is required.

### Tasks added by kule

An approved proposal (K-38) is written to the end of `phases`; the rest of the file, comments included, does not change. New phases get the number after the highest one in use, tasks the letters `a`, `b`, ... Ids of tasks that were once deleted from the file count as in use, because the database still knows their state. Without a `kule.yaml` a new one is created, with `base` set to the branch that is checked out. The result is parsed before it is written; if `phases` is written as `[...]`, kule does not touch the file and says so.

### Validation errors

`kulectl plan validate` reports these errors with file and line number:

| Error | Example message |
|---|---|
| duplicate id | `kule.yaml:31: task id "2a" is already used on line 24` |
| unknown reference | `kule.yaml:35: unknown task in "needs": "9z"` |
| cycle | `cycle: 2b → 1a → 2b` |
| unknown agent | `kule.yaml:28: unknown agent "gemini" (claude, codex)` |
| missing field | `kule.yaml:40: the task has no "prompt"` |

## 2. Database: SQLite

Source: `internal/store/migrations/`. Below is the schema after all migrations; the comments are only here.

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL,
  path        TEXT NOT NULL UNIQUE,
  removed     INTEGER NOT NULL DEFAULT 0,
  opened_at   TEXT,
  created_at  TEXT NOT NULL,
  approval    TEXT NOT NULL DEFAULT 'ask'          -- what runs without asking: ask, safe, all
);

CREATE TABLE plans (
  id             INTEGER PRIMARY KEY,
  project_id     INTEGER NOT NULL UNIQUE REFERENCES projects(id),
  name           TEXT NOT NULL,
  file_hash      TEXT NOT NULL,
  file_settings  TEXT NOT NULL,
  max_parallel   INTEGER NOT NULL DEFAULT 3,
  auto_advance   INTEGER NOT NULL DEFAULT 1,
  auto_verify    INTEGER NOT NULL DEFAULT 1,
  base           TEXT NOT NULL DEFAULT '', -- branch the tasks start from; the main branch if empty (K-28)
  run_state      TEXT NOT NULL DEFAULT 'idle',
  changed        INTEGER NOT NULL DEFAULT 0, -- do the finished tasks belong to this plan? (K-22)
  trusted_hash   TEXT NOT NULL DEFAULT '',
  started_at     TEXT,
  created_at     TEXT NOT NULL
);

CREATE TABLE tasks (
  id             INTEGER PRIMARY KEY,
  plan_id        INTEGER NOT NULL REFERENCES plans(id),
  key            TEXT NOT NULL,
  phase_key      TEXT NOT NULL,
  phase_name     TEXT NOT NULL,
  phase_position INTEGER NOT NULL,
  position       INTEGER NOT NULL,
  title          TEXT NOT NULL,
  prompt         TEXT NOT NULL,
  agent          TEXT NOT NULL,
  agent_override TEXT NOT NULL DEFAULT '',
  verify_cmd     TEXT NOT NULL DEFAULT '',
  status         TEXT NOT NULL DEFAULT 'blocked',
  status_reason  TEXT NOT NULL DEFAULT '',
  done_in_turn   INTEGER NOT NULL DEFAULT 0,
  removed        INTEGER NOT NULL DEFAULT 0,
  branch         TEXT NOT NULL DEFAULT '',
  base           TEXT NOT NULL DEFAULT '',
  worktree       TEXT NOT NULL DEFAULT '',
  tmux_name      TEXT NOT NULL DEFAULT '',
  last_message   TEXT NOT NULL DEFAULT '',
  since          TEXT,
  last_event_at  TEXT,
  started_at     TEXT,
  finished_at    TEXT,
  UNIQUE (plan_id, key)
);

CREATE TABLE task_deps (
  task_id   INTEGER NOT NULL REFERENCES tasks(id),
  needs_id  INTEGER NOT NULL REFERENCES tasks(id),
  position  INTEGER NOT NULL,
  PRIMARY KEY (task_id, needs_id)
);

CREATE TABLE sessions (
  id            INTEGER PRIMARY KEY,
  task_id       INTEGER REFERENCES tasks(id),
  agent         TEXT NOT NULL,
  agent_session TEXT NOT NULL,
  cwd           TEXT NOT NULL DEFAULT '',
  tmux_name     TEXT NOT NULL DEFAULT '',
  started_at    TEXT NOT NULL,
  ended_at      TEXT,
  title         TEXT NOT NULL DEFAULT '',          -- for sessions without a task (K-29)
  status        TEXT NOT NULL DEFAULT 'waiting', -- running, waiting, idle
  reason        TEXT NOT NULL DEFAULT 'turn_ended',
  seen_at       TEXT,
  listed        INTEGER NOT NULL DEFAULT 0,        -- in the agent's own list: 1 present, 0 unknown, -1 archived
  shelf         INTEGER NOT NULL DEFAULT 0,        -- 1 in progress, -1 old, 0 automatic
  note          TEXT NOT NULL DEFAULT '',          -- the user's note
  outcome       TEXT NOT NULL DEFAULT '',          -- how the last turn ended: asks, waits, done; empty while working
  outcome_text  TEXT NOT NULL DEFAULT '',          -- the sentence it was read from
  UNIQUE (agent, agent_session)
);
CREATE INDEX sessions_task ON sessions(task_id, id);

-- Append only: no update or delete is ever issued against this table.
CREATE TABLE events (
  id          INTEGER PRIMARY KEY,
  uid         TEXT UNIQUE,
  received_at TEXT NOT NULL,
  agent       TEXT NOT NULL,
  session_id  INTEGER REFERENCES sessions(id),
  task_id     INTEGER REFERENCES tasks(id),
  kind        TEXT NOT NULL,
  summary     TEXT NOT NULL DEFAULT '',
  raw         TEXT NOT NULL
);
CREATE INDEX events_task ON events(task_id, id);
CREATE INDEX events_agent ON events(agent, received_at);

CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;
CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;

CREATE TABLE permission_requests (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER REFERENCES tasks(id),
  session_id  INTEGER REFERENCES sessions(id),
  tool_name   TEXT NOT NULL,
  detail      TEXT NOT NULL,
  raw         TEXT NOT NULL,
  decision    TEXT,                                -- allow, deny, ask, expired, auto
  created_at  TEXT NOT NULL,
  expires_at  TEXT NOT NULL,
  decided_at  TEXT
);
CREATE INDEX permission_open ON permission_requests(task_id) WHERE decision IS NULL;

CREATE TABLE verify_runs (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER NOT NULL REFERENCES tasks(id),
  command     TEXT NOT NULL,
  exit_code   INTEGER,
  summary     TEXT NOT NULL DEFAULT '',
  log_path    TEXT NOT NULL DEFAULT '',
  started_at  TEXT NOT NULL,
  finished_at TEXT
);
CREATE INDEX verify_task ON verify_runs(task_id, id);

-- The manager is a conversation with another agent that decides what the user's
-- sessions do next. thread is that agent's id for it, empty before the first answer.
CREATE TABLE managers (
  project_id INTEGER PRIMARY KEY REFERENCES projects(id),
  thread     TEXT NOT NULL DEFAULT '',
  name       TEXT NOT NULL DEFAULT '',
  auto       INTEGER NOT NULL DEFAULT 0,
  asked_at   TEXT,
  link       TEXT NOT NULL DEFAULT '', -- of a chat the user carries the messages to; else empty
  copied_at  TEXT,                     -- when that chat's question was last handed out
  told       TEXT NOT NULL DEFAULT ''  -- what it has seen of the work sheet: a JSON object from row to checksum
);

-- What went back and forth. kind: report (a session to the manager), user (the
-- user to the manager), message (the manager to a session), note (the manager
-- to the user). status: proposed, queued, done, dropped or replaced.
CREATE TABLE relays (
  id         INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id),
  session_id INTEGER REFERENCES sessions(id),
  kind       TEXT NOT NULL,
  text       TEXT NOT NULL,
  status     TEXT NOT NULL,
  auto       INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  settled_at TEXT
);
CREATE INDEX relays_project ON relays(project_id, id);

-- What was decided for a project, by the manager or the user. A decision is never
-- deleted: one that was changed or taken back keeps its place with settled_at.
-- replaced_by is the decision that took its place, empty for one taken back.
CREATE TABLE decisions (
  id          INTEGER PRIMARY KEY,
  project_id  INTEGER NOT NULL REFERENCES projects(id),
  text        TEXT NOT NULL,
  why         TEXT NOT NULL DEFAULT '',
  by_user     INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT NOT NULL,
  settled_at  TEXT,
  replaced_by INTEGER REFERENCES decisions(id)
);
CREATE INDEX decisions_project ON decisions(project_id, id);

-- The Excel file that says what is done in a project and what is left. kule only
-- writes into one it has made itself (own).
CREATE TABLE worksheets (
  project_id INTEGER PRIMARY KEY REFERENCES projects(id),
  path       TEXT NOT NULL,
  own        INTEGER NOT NULL DEFAULT 0
);

-- What the manager said about the work, in the order it has to be written into
-- kule's own file. Kept afterwards, so that a lost file can be made again. item
-- is the id of a row, empty for a new one.
CREATE TABLE work_updates (
  id         INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id),
  item       TEXT NOT NULL,
  area       TEXT NOT NULL,
  title      TEXT NOT NULL,
  status     TEXT NOT NULL,
  priority   TEXT NOT NULL,
  depends    TEXT NOT NULL,
  note       TEXT NOT NULL,
  created_at TEXT NOT NULL,
  written_at TEXT
);
CREATE INDEX work_updates_project ON work_updates(project_id, id);
```

Notes:

- An event is two rows: first the raw row with `kind = 'raw'`, then the normalized row derived from it (`uid = 'raw:<id>'`). Because the table is never updated, the interpretation goes into a separate row; the uniqueness of `uid` prevents the same event from being processed twice.
- `file_settings`: the last `settings` values in the file. A setting changed from the interface is kept until that setting changes in the file.
- `agent_override`: the agent chosen with `change agent`; it is not written to `kule.yaml`.
- `relays`: a newer report or proposal for the same session replaces the open one (`replaced`). `auto` marks a message that went out without the user.
- `work_updates` only carries the manager's rows into the file. What the work looks like now is in the file (K-44); if it is lost, a new one is filled from this table.
- Times are UTC, as RFC 3339 text.
- `tasks.status` is derived data: it must be possible to recompute it by replaying the `events` table from the start. The test for this is written in task 1c.
- When the plan file changes, tasks are matched by `key`: existing tasks keep their status, new tasks are added, and tasks deleted from the file are not deleted from the database but marked as `removed`.
- Exception: if the prompt of a finished task or the name of the plan changes, `plans.changed` is set (K-22). No new task starts until the user chooses "carry on" or "start over".

## 3. Interface contract: `PlanSnapshot`

The only data shape between the backend and the interface. It is sent again in full on every state change; the data is small, so no diff is computed.

```ts
export const TASK_STATUSES = [
  'blocked', 'ready', 'queued', 'running', 'waiting', 'verifying', 'review', 'failed', 'done',
] as const;
export type TaskStatus = (typeof TASK_STATUSES)[number];

export type AgentName = 'claude' | 'codex';

export type ActionId =
  | 'allow' | 'deny' | 'askInTerminal' | 'runVerify' | 'openDiff' | 'retry' | 'openLog'
  | 'openTerminal' | 'restart' | 'stop' | 'startNow' | 'changeAgent' | 'markDone' | 'rerun';

export type RunState = 'idle' | 'running' | 'paused';

export interface PlanSnapshot {
  project: Project;
  projects: Project[];
  problem?: Problem;
  plan: PlanView;
  draft?: PlanDraft;
  manager?: Manager;
  decisions: Decision[]; // oldest first
  workSheet: WorkSheet;
  phases: PhaseView[];
  attention: string[];
  agents: AgentView[];
  unmatchedSessions: UnmatchedSession[];
  approvals: Approvals;
  language: 'en' | 'tr'; // of the window and of everything the Go side says
  collector: { online: boolean; port: number; error?: string };
  environment: {
    kulectlInPath: boolean;
    tmux: boolean;
    notifications: 'granted' | 'denied' | 'unknown' | 'off';
    hooks: Record<AgentName, HookStatus>;
  };
  generatedAt: string;
}

export type HookStatus = 'missing' | 'waiting' | 'ok';

// A request for new tasks and what came of it (K-38). Kept in memory, not in the database.
export interface Manager {
  name?: string;
  auto: boolean; // its messages go out without the user's approval
  listening: boolean; // false: the sessions' hooks cannot take messages yet
  askedAt?: string; // while its answer is awaited
  web: boolean; // a chat on chatgpt.com, the user carries question and answer
  unasked: number; // how much it has not heard yet
  copied: boolean; // the question was handed out
  error?: string;
  relays: Relay[]; // oldest first
}

export interface Relay {
  id: number; // goes back with the answer
  kind: 'report' | 'user' | 'message' | 'note';
  session?: number;
  sessionName?: string;
  text: string;
  status: 'proposed' | 'queued' | 'done' | 'dropped' | 'replaced';
  auto: boolean;
  at: string;
}

export interface Decision {
  id: number;
  text: string;
  why?: string;
  by: 'manager' | 'user';
  status: 'holds' | 'changed' | 'takenBack';
  at: string;
  replacedBy?: number; // the id of the one that changed it
}

export interface WorkSheet {
  name?: string; // empty while none is connected
  own: boolean; // made by kule, which keeps it up to date
  open: number;
  total: number;
  at?: string; // when it was last changed
  error?: string;
  found: string[]; // files that could be connected
}

export interface PlanDraft {
  id: number; // goes back with the answer
  status: 'working' | 'ready' | 'failed';
  request: string;
  startedAt: string;
  error?: string; // with ready: the last change did not work, the proposal still stands
  phases: DraftPhase[];
}

export interface DraftPhase {
  key: string;
  name: string;
  tasks: DraftTask[];
}

export interface DraftTask {
  key: string;
  title: string;
  prompt: string;
  verifyCmd?: string;
  needs: string[]; // empty: the task before it in the phase
}

export interface Project {
  name: string;
  path: string;
}

export interface Problem {
  kind: 'no_project' | 'project_missing' | 'plan_missing' | 'plan_invalid';
  errors: { file: string; line: number; message: string }[];
}

export interface PlanView {
  name: string;
  runState: RunState;
  maxParallel: number;
  autoAdvance: boolean;
  activeSessions: number;
  doneCount: number;
  totalCount: number;
  startedAt?: string;
  finishedAt?: string;
  changed?: boolean; // do the finished tasks belong to this plan? no task starts until this is answered
  pendingCommands?: string[];
}

export interface PhaseView {
  key: string;
  name: string;
  doneCount: number;
  tasks: TaskView[];
}

export interface TaskView {
  key: string;
  title: string;
  status: TaskStatus;
  statusReason?: string;
  since?: string;
  agent: AgentName;
  needs: string[];
  waitingFor?: string;
  mergeHint?: string[];
  branch?: string;
  verifyCmd?: string;
  lastVerify?: { passed: boolean; summary: string; at: string };
  lastEvent?: TaskEvent;
  lastMessage?: string;
  attention?: Attention;
  stale: boolean;
}

export interface TaskEvent {
  at: string;
  kind: string;
  summary: string;
}

export interface Attention {
  kind: 'permission' | 'permission_terminal' | 'turn_ended' | 'session_closed' | 'no_signal' | 'review' | 'failed';
  detail?: string; // for a permission: the whole request, line breaks included
  tool?: string;
  permissionId?: number; // goes back with the answer
  primary: ActionId;
  secondary: ActionId;
  since: string;
  expiresAt?: string;
}

export interface AgentView {
  name: AgentName;
  openSessions: number;
  taskKeys: string[];
}

export interface UnmatchedSession {
  id: number;
  agent: AgentName;
  title?: string;
  cwd: string;
  status: 'running' | 'waiting' | 'idle';
  statusReason?: string;
  stale: boolean;
  startedAt: string;
  lastEventAt: string;
  current: boolean;
  note?: string;
  stepsDone: number;
  stepsTotal: number;
  step?: string;
  lastMessage?: string;
  request?: SessionRequest; // the oldest open one
  outcome?: Outcome; // how its last turn ended; missing while it works
}

export interface Outcome {
  kind: 'asks' | 'waits' | 'done'; // the user has to answer, something else has to happen first, finished
  text: string; // the agent's words it was read from
}

export interface SessionRequest {
  id: number; // goes back with the answer
  tool: string;
  detail: string; // the whole request, line breaks included
  expiresAt: string;
}

export type ApprovalMode = 'ask' | 'safe' | 'all';

// Approvals is what runs without asking, and how the last requests ended.
export interface Approvals {
  mode: ApprovalMode;
  recent: Answered[];
}

export interface Answered {
  id: number;
  taskKey?: string;
  session?: string; // title, for a session outside the plan
  agent: AgentName;
  detail: string;
  decision: 'allow' | 'deny' | 'ask' | 'expired' | 'auto';
  at: string;
}

// SessionDetail is read on demand for the session the user looks at.
export interface SessionDetail {
  branch?: string;
  prompt?: string;
  promptAt?: string;
  reply?: string;
  replyAt?: string;
  recap?: string; // its own summary of the last turn
  ask?: string; // the question it marked as open for the user
  activity?: string;
  steps: SessionStep[];
}

export interface SessionStep {
  text: string;
  status: 'done' | 'active' | 'pending';
}
```

On the Go side the same fields are defined in `internal/snapshot` with `json` tags. `testdata/snapshot.json` is the sample data of `design/main-window.png` (shop-api, 9 tasks, 4 phases) expressed in this type, and it is used in both the Go and the interface tests.

Methods exposed to the interface (Wails services):

```ts
getSnapshot(): Promise<PlanSnapshot>
act(taskKey: string, action: ActionId): Promise<void>
setMaxParallel(n: number): Promise<void>
setAutoAdvance(on: boolean): Promise<void>
answerSession(permission: number, allow: boolean): Promise<void>   // request of a session outside the plan
setApproval(mode: ApprovalMode): Promise<void>
setLanguage(language: Language): Promise<void>                   // written to config.yaml
showSession(id: number): Promise<void>                           // in the main window
setRunState(state: 'running' | 'paused'): Promise<void>
getTaskEvents(taskKey: string, limit: number): Promise<TaskEvent[]>
getTaskText(taskKey: string, kind: 'diff' | 'log'): Promise<string>   // read-only viewer
```

Notes:

- `attention` carries a **kind + detail**, not a sentence; the interface builds the sentence from `frontend/src/i18n`. `lastEvent` also carries a `kind` + a short detail.
- `since`: the moment the task entered its current status.
- If `problem` is set, the interface shows an error screen; saving a plan with errors does not delete running tasks, and `phases` stays as it was in the last valid plan.

Event: `snapshot:changed` (payload: `PlanSnapshot`).
