# Phase 1 · core

Goal: business logic that can be tested without the interface or an agent. 1a, 1b and 1c are independent of each other and can be done at the same time.

### 1a · Plan parser and validator
- **Status:** done
- **Depends on:** 0b
- **Branch:** `task/1a-plan-parser`
- **Read:** `docs/03-data-model.md` (section 1)
- **Do:**
  - `internal/plan`: `Load(path) (*Plan, error)`, which reads the `kule.yaml` file.
  - Apply the defaults: `defaults.agent`, `defaults.verify`, the default dependency within a phase (the previous task); if `needs` is written, it overrides the default.
  - Validation: duplicate id, undefined reference, cycle, unknown agent, missing `prompt`. Every error carries its line in the file (use `yaml.Node`).
  - `TopoOrder()` and `Dependents(key)` helpers.
  - `kulectl plan validate [path]`: prints the errors and exits with 1 if there are any; otherwise prints the number of tasks and the longest chain.
- **Acceptance:**
  - The sample plan in `docs/03` loads without errors.
  - Each of the five error kinds in the error table has test data and an expected message.
  - `needs: []` means "no dependencies"; if `needs` is not written at all, the default applies. The two are tested separately.
  - Ids written without quotes, such as `1`, `0b` and `1e3`, are read as text (tested).
- **Verify:** `go test ./internal/plan/... && go run ./cmd/kulectl plan validate testdata/plans/example.yaml`
- **Note:** Path characters (`/`, `..`) are rejected in ids, because the id becomes a directory, branch and session name. `LongestChain()` was added for the longest chain.

### 1b · Database layer
- **Status:** done
- **Depends on:** 0b
- **Branch:** `task/1b-store`
- **Read:** `docs/03-data-model.md` (section 2), `docs/02-architecture.md` (local files)
- **Do:**
  - `internal/store`: opening SQLite (WAL, `foreign_keys=on`, `busy_timeout`), forward-only migrations from embedded SQL files.
  - The whole schema in `docs/03` as the first migration.
  - Store functions: add/read projects, plans and tasks, `AppendEvent`, `UpdateTaskState`, add/find a session (`agent` + `agent_session`), add/resolve a permission request, add/finish a check run.
  - Appending an event and updating the task state happen in a single transaction.
  - The data directory is `~/.kule/`; a temporary directory in tests. Directory `0700`, files `0600`.
- **Acceptance:**
  - The migration runs on an empty database; it does not run again the second time it is opened.
  - There is no function that updates or deletes rows in the `events` table.
  - Two connections can read and write at the same time (concurrency test).
- **Verify:** `go test -race ./internal/store/...`
- **Note:** `internal/config` was added for the `~/.kule` paths and `config.yaml`. The data directory can be changed with `KULE_HOME` for tests and trials. The `events` table is also protected by a trigger.

### 1c · State machine
- **Status:** done
- **Depends on:** 0b
- **Branch:** `task/1c-state-machine`
- **Read:** `docs/04-state-machine.md` (all of it)
- **Do:**
  - `internal/state`: the `Event`, `TaskState` and `Effect` types and `Reduce(task, ev, now) (TaskState, []Effect)`.
  - Define the transition table as data (a table instead of a pile of `switch` statements in code); the tests are generated from the same table.
  - `IsAttention(status)`, `HoldsSlot(status)`, `IsStale(task, now, after)` helpers.
  - The package has no file, network or clock access; time comes in as a parameter.
- **Acceptance:**
  - There is a test case for every row of the transition table in `docs/04`.
  - (state, event) pairs that are not in the table do not change the state and produce no effects; a property test that goes through all pairs covers this.
  - Replay test: running a sequence of events through `Reduce` from the start gives the expected final state.
  - `turn_completed` does not produce `waiting` if `done_reported` arrived in the same turn.
- **Verify:** `go test ./internal/state/...`
- **Note:** The rows added to the table are listed under K-11; the `stopped` / `launch_failed` reasons keep the scheduler from reopening the task right away.

### 1d · Plan loading and snapshot builder
- **Status:** done
- **Depends on:** 1a, 1b, 1c
- **Branch:** `task/1d-snapshot`
- **Read:** `docs/03-data-model.md` (notes in section 2, section 3), `docs/06-interface.md` ("your turn" sentences and button tables)
- **Do:**
  - `store.SyncPlan(project, plan)`: writes the contents of `kule.yaml` to the database. Tasks are matched by `key`; existing state is kept, new ones are added, deleted ones are marked `removed`. New tasks without dependencies start as `ready`, the others as `blocked`.
  - `internal/snapshot.Build(store, planID, now) (PlanSnapshot, error)`.
  - The `attention` field: the sentence and the primary/secondary action, produced from the table in `docs/06`. If the sentences are to be translated in the interface rather than the backend, send a key + parameters instead of a sentence and update `docs/03`; write which one you chose in the **Note**.
  - `waitingFor`: the first unfinished dependency of a `blocked` task.
  - `kulectl status`: prints the snapshot as a table in the terminal.
- **Acceptance:**
  - When the sample plan is loaded and the events that lead to the state in the design are added, the output of `Build` is the same as `testdata/snapshot.json` (except for the time fields).
  - When the plan file changes and is loaded again, finished tasks stay finished.
- **Verify:** `go test ./internal/snapshot/... ./internal/store/... && go run ./cmd/kulectl status --help`
- **Note:** A kind + detail is sent instead of a sentence (K-10); the interface builds the sentence. If the bridge is not holding the request, the permission task arrives with the kind `permission_terminal` (buttons: go to terminal / stop).
