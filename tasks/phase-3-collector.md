# Phase 3 · collector and hooks

Goal: turning events from real agent sessions into task state. The core of version 1 works once this phase is done.

Before you start the adapter tasks (3b, 3c), read the official documentation linked at the top of `docs/05` again; hook systems change often.

### 3a · Collector
- **Status:** done
- **Depends on:** 1b
- **Branch:** `task/3a-collector`
- **Read:** `docs/02-architecture.md` (collector, security notes), `docs/05-agent-integration.md` (section 1)
- **Do:**
  - `internal/collector`: an HTTP server on `127.0.0.1:<port>`. The port comes from `config.yaml`, 4317 by default.
  - Token: `~/.kule/token` is generated on first start (`0600`); every request is checked for `Authorization: Bearer`, with a constant-time comparison.
  - `POST /v1/events/{agent}`: writes the raw body to the `events` table (`kind = "raw"`), then passes it to a registered handler (the `Handler` interface). The handler is connected in 3e; empty for now.
  - `GET /v1/health`.
  - Body size limit (1 MB), method check, 404 for an unknown agent.
  - Spool: on startup `~/.kule/spool/events.jsonl` is read line by line, processed the same way, and the file is emptied. A corrupt line is skipped and logged.
  - If the port is taken, a clear error is returned (the interface will show it as a strip).
- **Acceptance:**
  - A request with no token or a wrong one gets a 401 and nothing is written.
  - A test confirms that it does not bind to any interface other than loopback.
  - 1000 events in the spool file are imported on startup in their original order.
- **Verify:** `go test -race ./internal/collector/...`
- **Note:** The `X-Kule-Event` id keeps the same event from being counted twice. The spool is in the shared `internal/spool` package (kulectl writes, the collector reads). Raw events that were left uninterpreted are processed again on startup.

### 3b · Claude Code adapter
- **Status:** done
- **Depends on:** 1c
- **Branch:** `task/3b-claude-adapter`
- **Read:** `docs/05-agent-integration.md` (sections 2 and 5), https://code.claude.com/docs/en/hooks
- **Do:**
  - Collect real data first: run a short Claude Code session with a temporary hook (a one-line script that writes stdin to a file) and save one payload of each event type under `testdata/hooks/claude/`. Clean out personal paths and prompt texts.
  - `internal/agents/claude`: `Normalize(raw) (state.Event, error)`. The mapping follows the table in `docs/05`.
  - Event summary (`summary`): the text that appears as a single line in the interface. `PostToolUse` → tool name; `PermissionRequest` → the command for `Bash`, the path for file tools.
  - `PermissionResponse(decision)`: the JSON in `docs/05`.
  - `HookConfig()`: produces the `hooks` object that goes into the settings file (writing it to the file is in 3d).
  - An unknown event name is not an error; it returns `kind = "ignored"`.
- **Acceptance:**
  - Every payload under `testdata/hooks/claude/` has a normalize test.
  - The Claude Code items in section 5 of `docs/05` that were tested in this task are checked off and the results are written in the document (in particular the last message field in the `Stop` payload).
  - The package depends on no internal package other than `internal/state`.
- **Verify:** `go test ./internal/agents/claude/...`
- **Note:** The payloads come from a real `claude -p` (haiku) session. No interactive session was opened because it asks for folder trust; that approval belongs to the user. The JSON that is the same for both agents is in `internal/agents/hookjson`; the adapter depends on no internal package other than this and `internal/state`.

### 3c · Codex adapter
- **Status:** done
- **Depends on:** 1c
- **Branch:** `task/3c-codex-adapter`
- **Read:** `docs/05-agent-integration.md` (sections 3 and 5), https://developers.openai.com/codex/hooks
- **Do:**
  - The same scope as 3b, for Codex: collect sample payloads under `testdata/hooks/codex/`, `Normalize`, `PermissionResponse`, `HookConfig`.
  - Hook trust: test whether the hooks run in sessions opened in different directories after the user-level `hooks.json` has been installed and trusted with `/hooks`.
- **Acceptance:**
  - Every sample payload has a normalize test.
  - The trust behavior is written in section 5 of `docs/05`. If it differs from what was expected (if approval is asked again in every directory), update decision V-05 in `docs/07`.
  - It implements the same interface as 3b (`agents.Adapter`).
- **Verify:** `go test ./internal/agents/codex/...`
- **Note:** The Codex login on this machine is invalid and the `/opt/homebrew` installation is missing its native binary; the payloads were captured from a separate copy of `codex` 0.180.0 with a local fake model server. Hook and folder trust were tested in interactive mode and are not asked again in worktrees (V-05 holds).

### 3d · `kulectl hook`, `run`, `install-hooks`
- **Status:** done
- **Depends on:** 3a
- **Branch:** `task/3d-kulectl-hook`
- **Read:** `docs/05-agent-integration.md` (sections 1, 2, 3; the `kulectl hook` contract)
- **Do:**
  - `kulectl hook <agent>`: the five rules in the contract. POST to the collector with a 300 ms timeout; if that fails, a locked append to the spool file.
  - `kulectl run <task> [-- command]`: runs the task's agent in the current directory (`exec`) with `KULE_TASK_ID` and `KULE_PLAN_ID` in the environment. The plan is found by looking for `kule.yaml` from the current directory upwards.
  - `kulectl install-hooks [--agent claude|codex] [--scope project|user]` and `uninstall-hooks`: reads the settings file, makes a backup (`.kule-backup-<time>`), adds/removes only kule's entries and leaves existing hooks alone. The default scope is as in V-05.
  - After installing, it tells the user what to do next (for Codex, trust with `/hooks`).
  - The `--decide` flag is recognized but does not wait for a decision in this task: it sends the event and exits without output (the bridge is in 6a).
- **Acceptance:**
  - With the collector down, `kulectl hook` finishes in under 50 ms, with code 0 and empty stdout; the event is in the spool.
  - Broken JSON, empty stdin, a spool directory that cannot be written to: code 0 and empty stdout in all cases.
  - Running `install-hooks` twice does not duplicate the entries; `uninstall-hooks` returns the file to what it was before the installation (including the user's own hooks).
  - Whether the environment variable reaches the hook has been tested with a real session, and the result is written in section 5 of `docs/05`.
- **Verify:** `go test ./cmd/kulectl/... && echo '{}' | go run ./cmd/kulectl hook claude; test $? -eq 0`
- **Note:** `kulectl hook` takes a median of 6 ms while the application is closed. The hook command points to the `~/.kule/bin/kulectl` link, not to `PATH`. Settings file operations are in `internal/hooks` (7b will use them too). If the application is open and an event takes longer than 300 ms, it goes to the spool, which 3e empties regularly.

### 3e · Event pipeline
- **Status:** done
- **Depends on:** 3a, 3b, 3c, 1d
- **Branch:** `task/3e-pipeline`
- **Read:** `docs/04-state-machine.md` (matching a session to a task, replay), `docs/02-architecture.md` (overview)
- **Do:**
  - Collector handler: raw event → adapter `Normalize` → find/create the session → match the task (four-step rule) → `state.Reduce` → write the state and the event in a single transaction → emit the effects.
  - Effect executor: `UnblockDependents` (produce `deps_satisfied` for dependent tasks whose dependencies are all done), `Notify` (write to a channel for now; 4b will consume it), `RunVerify` and `Launch` (only logged for now; phase 5).
  - In `internal/app`, start the collector when the application starts and stop it cleanly on exit.
  - `kulectl replay`: replays the `events` table from the start, compares the result with `tasks.status` and prints the differences.
  - Unmatched sessions appear in a separate field of the snapshot (if needed, add `unmatchedSessions` to `PlanSnapshot`; update Go, TS and the sample data together).
- **Acceptance:**
  - End-to-end test: the payloads in `testdata/hooks/claude/` are POSTed to the collector in order; the task goes through `ready → running → waiting → running → ...` and the snapshot changes.
  - If the same event arrives twice (spool + live), the state is not corrupted.
  - `kulectl replay` finds no differences in a clean database.
- **Verify:** `go test -race ./internal/... && go run ./cmd/kulectl replay --help`
- **Note:** When a task has opened a new session, the late close of the old one is ignored. If the port is taken, the application stays open and events are picked up from the spool every 2 s. Of the unmatched sessions, only those in the project's directory are shown. The `UnmatchedSessions` field already existed from 1d.

### 3f · End-to-end trial
- **Status:** done
- **Depends on:** 3d, 3e, 2d
- **Branch:** `task/3f-e2e`
- **Read:** `docs/01-product.md` (usage flow, measure of success), `docs/05-agent-integration.md` (section 5)
- **Do:**
  - Prepare a small trial repository and a `kule.yaml` with three tasks under `testdata/demo/`.
  - Go through the scenario with a real Claude Code session and a real Codex session: install the hooks, `kulectl run 1a`, cause a permission request, end the turn, run the check by hand, mark it as done, see the next task open up.
  - Fix every mismatch you find, or write it as a **Note** on the relevant task.
  - Update the list in section 5 of `docs/05`: check off what was tested and write down the results.
  - Add a "how to use version 1" section to `README.md` (installation, connecting the hooks, `kulectl run`).
- **Acceptance:**
  - The scenario works from start to finish with both agents; the window shows the right state at every step.
  - A turn made while the application is closed shows up as the right state when the application is opened.
  - If any item in section 5 of `docs/05` is left untested, the reason is written down.
- **Verify:** `go test ./... && (cd frontend && npm test -- --run) && task build`
- **Note:** Claude Code: a permission request, the end of a turn, a turn while the application was closed and marking as done were tried with a real `claude -p` (haiku) in a copy of `testdata/demo`; an interactive session was not tried because it asks for folder trust. Codex: the real 0.180.0 binary, an interactive session, a fake local model (the login on this machine is invalid). The window was watched in a browser through a server build of the same backend.
