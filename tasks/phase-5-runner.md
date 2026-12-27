# Phase 5 · runner

Goal: kule runs the plan itself. The first half of version 2.

Before you start this phase, make sure that the defaults V-01 (tmux), V-02 (macOS only) and V-04 (worktree) in `docs/07-decisions.md` have been approved.

### 5a · Worktree and session manager
- **Status:** done
- **Depends on:** 1b
- **Branch:** `task/5a-sessions`
- **Read:** `docs/05-agent-integration.md` (section 4), `docs/02-architecture.md` (local files)
- **Do:**
  - `internal/runner/worktree`: `Create(project, task, base) (path, branch, error)`, `Remove`, `Exists`. Path `<project>/.kule/worktrees/<task>`, branch `task/<task>-<short-name>`. The short name is derived from the title (lowercase, ASCII, hyphens).
  - If `.kule/` is not in the project's `.gitignore`, suggest adding it (do not add it on your own, ask).
  - `internal/runner/session`: a tmux wrapper. `Start(name, dir, env, cmd)`, `IsAlive`, `Kill`, `SendKeys`, `AttachCommand`. The session name is `kule-<plan>-<task>`.
  - If tmux is missing or its version does not support the `-e` flag, a clear error and a suggestion for installing it.
  - Commands run through an `Exec` interface; tests use a fake implementation. Tests that run real git and tmux are behind `-tags=integration`.
- **Acceptance:**
  - If the worktree already exists it is not created again, the existing one is returned.
  - `Remove` does not delete a dirty worktree; it returns an error.
  - Input sanitizing for session and branch names is tested (spaces, Turkish characters, long titles).
- **Verify:** `go test ./internal/runner/... && go test -tags=integration ./internal/runner/...`
- **Note:** Rolling back a launch that stopped halfway (`Undo`) is here too. Messages to a session are pasted from a tmux buffer instead of `send-keys`, so that a line break does not send the message early. tmux limits a single command to 16 KB, so a very long prompt gives a clear error.

### 5b · Agent launchers and the "done" report
- **Status:** done
- **Depends on:** 5a, 3b, 3c
- **Branch:** `task/5b-launchers`
- **Read:** `docs/05-agent-integration.md` ("launching" in sections 2 and 3, section 4), `docs/04-state-machine.md` (why `turn_completed` alone does not mean done)
- **Do:**
  - First confirm from the output of `claude --help` and `codex --help` how the first prompt is passed in interactive mode; write the result in `docs/05`.
  - Add `LaunchCommand(task, workdir) []string` to the adapters. The command template can be overridden in `config.yaml` (`agents.claude.command`).
  - Prompt suffix: the text in section 4 of `docs/05`, with the task id and the check command.
  - `runner.Launch(task)`: worktree → `.claude/settings.local.json` in the worktree for Claude Code → tmux session. `branch` and `worktree` are written to the task row, `tmux_name` to the session.
  - `kulectl task done`: `POST /v1/tasks/{id}/done` to the collector with `KULE_TASK_ID`; produces a `done_reported` event. If the environment variable is missing, it tries to find the task from `cwd`; if it cannot, an error message and code 1.
  - `runner.SendPrompt(task, text)`: `SendKeys` to a live session; if the session is dead, it starts a new one.
- **Acceptance:**
  - Quotes, line breaks and `$` characters in the prompt reach the agent without leaking into a shell (run with an argument list, not a shell string).
  - If launching fails at any step, the half-finished worktree and session are cleaned up and the task returns to `ready`.
  - The order of all steps is tested with a fake `Exec`.
- **Verify:** `go test ./internal/runner/... ./internal/agents/... ./cmd/kulectl/...`
- **Note:** The existing `agents.Command` was used instead of `LaunchCommand`. The endpoint is `/v1/tasks/done`; the id travels in a header, because the task is usually found from the directory. Running the effects is in 5d.

### 5c · Check runner
- **Status:** done
- **Depends on:** 1d
- **Branch:** `task/5c-verify`
- **Read:** `docs/04-state-machine.md` (transition table, `verifying`), `docs/02-architecture.md` (security notes)
- **Do:**
  - `internal/runner/verify`: runs the task's `verify_cmd` command in the worktree with `sh -c`. In the project root if there is no worktree.
  - The output is streamed to `.kule/verify/<task>-<time>.log`; a `verify_runs` row is opened and closed.
  - Timeout (`config.yaml`, 10 min by default); when it is exceeded, the process group is killed and the result is `failed`.
  - Building the summary: exit code 0 → `passed`; otherwise a short summary from the last meaningful lines (for example `2 tests failed`). A simple counter for Go test output; `exit code {n}` for output it does not recognize.
  - Events: `verify_started`, `verify_passed` / `verify_failed`.
  - Only one check runs at a time for the same task.
- **Acceptance:**
  - Long output (10 MB) is written to the file without bloating memory.
  - Child processes die on timeout too (test: a command that starts `sleep`).
  - The summary builder is tested with Go, npm and unknown output samples.
- **Verify:** `go test -race ./internal/runner/...`
- **Note:** The runner and the summary are here; the `verify_runs` row and the events are connected to the engine in 5d. Processes the command leaves behind are also shut down when it ends.

### 5d · Scheduler
- **Status:** done
- **Depends on:** 5b, 5c, 3e
- **Branch:** `task/5d-scheduler`
- **Read:** `docs/04-state-machine.md` (scheduler rules, transition table)
- **Do:**
  - `internal/runner/scheduler`: the deciding part is a pure function: `Decide(plan, tasks) []Decision` (`Launch` / `Queue`). All five rules are here.
  - The executing part: connects the `Schedule`, `Launch`, `RunVerify`, `KillSession` and `SendPrompt` effects from 3e to real operations.
  - Plan state: `idle → running ↔ paused`. `start plan` triggers the first `Schedule`.
  - When the application is reopened: tasks that are `running` in the database but whose tmux session is dead become `waiting / session_closed`; live sessions are taken over as they are.
  - When `max_parallel` or `auto_advance` changes, the decision is made again.
- **Acceptance:**
  - Table-driven test for `Decide`: paused plan, full slots, `auto_advance` off, lowered limit, failed task.
  - With a limit of 1 and two phases ready, the one that comes first in phase order starts and the other becomes `queued`.
  - When a task becomes `failed`, its dependents do not start and other phases carry on.
  - The reopening scenario is tested.
- **Verify:** `go test -race ./internal/runner/... ./internal/...`
- **Note:** The scheduler and the effects are connected in `internal/engine/run.go`; the tests use a fake runner. The check for dead sessions runs not only at startup but also every 15 seconds. If a task cannot be started, a notification is sent.

### 5e · Connect the plan controls
- **Status:** done
- **Depends on:** 5d, 2d
- **Branch:** `task/5e-plan-controls`
- **Read:** `docs/06-interface.md` (plan pane, edge cases)
- **Do:**
  - The stepper, the switch and the `start plan` / `pause` / `resume` buttons in the plan pane are connected to the real scheduler.
  - `edit plan`: opens the `kule.yaml` file in the default editor. When the file changes, the plan is loaded again (file watching); if there are errors, the "the plan has errors" screen.
  - Card of a `queued` task: `waiting for a slot`.
  - While paused, a one-line explanation in the pane: `paused: running agents carry on, no new task starts.`
  - The `space` shortcut.
- **Acceptance:**
  - When the limit is raised, a waiting task starts within 1 s.
  - A `kule.yaml` saved with errors does not break the running plan; once the errors are fixed it carries on from where it was.
- **Verify:** `go test ./internal/... && (cd frontend && npm test -- --run && npm run build)`
- **Note:** The three-task demo plan completed by itself from start to finish with real tmux and worktrees and a fake agent that sends its hooks through the real `kulectl`. Two bugs found in this trial were fixed: tmux ignored the `-e PATH` value, and tasks starting at the same time overwrote each other in `.git/info/exclude`. The tmux session of a finished task stays open and does not hold a slot.
