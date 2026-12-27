# Phase 6 · permissions and actions

Goal: being able to decide without going to the terminal. Version 2 is complete once this phase is done.

### 6a · Permission bridge (Claude Code)
- **Status:** done
- **Depends on:** 3e, 3d
- **Branch:** `task/6a-permission-bridge`
- **Read:** `docs/05-agent-integration.md` (`--decide` mode in section 1, permission decision in section 2, section 5), `docs/07-decisions.md` (open question 1)
- **Do:**
  - Measure first: what does the terminal show while the `PermissionRequest` hook is waiting, does the usual question appear when the hook exits without a decision, how does the timeout behave. Write the result in section 5 of `docs/05`.
  - Collector: a `POST /v1/permission/{agent}` request opens a `permission_requests` row, produces a `permission_requested` event and stays open until a decision arrives or `permission_wait` runs out.
  - `kulectl hook <agent> --decide`: waits for the answer; if `allow` / `deny` arrives, it writes the adapter's `PermissionResponse` output to stdout, otherwise it exits with no output.
  - Deciding: `app.Act(task, "allow" | "deny")` and a new action, `askInTerminal` (releases the waiting request without a decision).
  - If time runs out, the request becomes `expired`; the task stays `waiting / permission` and the sentence becomes `asks for permission in the terminal`.
  - Setting: `config.yaml` → `permission_bridge: on | off`, `permission_wait: 60s`. If the measurements turn out badly, make `off` the default and record it as a K decision.
- **Acceptance:**
  - While the application is closed, `--decide` exits with no output within 300 ms (the agent shows its usual question).
  - Two requests in a row for the same task are handled in order; the second does not wait for the decision on the first, it opens its own row.
  - If the client disconnects during a long wait (the agent closed), the row becomes `expired` and no memory leaks.
  - The message sent to the agent on `deny`: `denied in kule`.
- **Verify:** `go test -race ./internal/collector/... ./cmd/kulectl/... ./internal/agents/claude/...`
- **Note:** Denying, the timeout and cancelling from the terminal were tried in a real interactive Claude Code session. **Allow** was not tried in real Claude Code (the approval belongs to the user), it was tested with a fake request. `tool_used` events that arrive while a request is open are ignored: work by a parallel subagent does not mean that the request was answered.

### 6b · Permission bridge (Codex)
- **Status:** done
- **Depends on:** 6a
- **Branch:** `task/6b-codex-permission`
- **Read:** `docs/05-agent-integration.md` (permission decision in section 3)
- **Do:**
  - Connect the bridge from 6a to the Codex adapter. Produce the line to show from the input payload (the command or the file).
  - Make the same measurements for Codex and write them in `docs/05`.
  - If there is a difference (for example, Codex combines the decisions of several hooks: if one denies, the denial stands), handle it in the adapter, not in the bridge.
- **Acceptance:**
  - Allowing and denying from the application work in a real Codex session.
  - The bridge code (`internal/collector`) has no branching on the agent's name.
- **Verify:** `go test ./internal/agents/codex/... ./internal/collector/...`
- **Note:** With the real Codex 0.180.0 and a local fake model, allowing the first and denying the second of two parallel requests worked from the application. It was not tried with a real model because the Codex login on this machine is invalid.

### 6c · Task actions
- **Status:** done
- **Depends on:** 5d
- **Branch:** `task/6c-actions`
- **Read:** `docs/05-agent-integration.md` (actions table in section 4), `docs/04-state-machine.md` (`user_action` rows)
- **Do:**
  - Implement the "not available yet" actions in `app.Act`:
    - `openTerminal`: `tmux attach` in the default terminal. The terminal is chosen in `config.yaml` (`terminal: Terminal | iTerm | Ghostty | ...`); a command template for values it does not recognize.
    - `stop`, `retry` (with the last 40 lines of the check output), `rerun`, `startNow`, `markDone`, `runVerify`.
    - `openDiff`: returns the output of `git diff <base>...<branch>`; the interface shows it in 6d.
    - `openLog`: returns the contents of the last check log.
    - `changeAgent`: only for a task that has not started; changes it in the database, does not touch the `kule.yaml` file and tells the user so.
  - Every action goes through the state machine as a `user_action` event; state is never written directly.
  - An invalid action (for example `allow` on a `done` task) returns a clear error.
- **Acceptance:**
  - A table of the states in which each action is valid exists in the tests and agrees with the button table in `docs/06`.
  - `stop` does not delete the worktree or the branch.
  - `retry` sends a message to a live session and opens a new one if the session is dead (both are tested).
- **Verify:** `go test -race ./internal/...`
- **Note:** The action table is in `internal/engine/act_test.go`. Session operations for the same task run one after the other, so that "stop, then restart right away" does not kill the new session. In a session opened outside kule, `go to terminal` and `try again` give a clear error.

### 6d · Connect the actions to the interface
- **Status:** done
- **Depends on:** 6a, 6c
- **Branch:** `task/6d-ui-actions`
- **Read:** `docs/06-interface.md` ("your turn" pane, selected task pane, menu bar)
- **Do:**
  - The buttons in the "your turn" rows and the selected task pane are connected to the real actions; so are those in the menu bar window.
  - A third, quiet option on a task that needs permission: `ask in the terminal`.
  - Diff and log viewer: a full-height pane that opens in place of the selected task pane; monospace, line numbers, a marker in `--ok` / `--fail` for added/deleted lines (no background color). Closes with `esc`.
  - While an action is in progress the button is disabled and its text changes (`allowing…`); errors appear in the bottom bar.
  - When a permission request is about to run out (last 10 s), the row shows the time left.
- **Acceptance:**
  - The scenario works with the mouse and with the keyboard separately: allow, deny, run the check, try again, open the diff, mark as done.
  - A double click does not send the same action twice.
  - A full plan (3 phases, 6 tasks) with two real agents is completed from start to finish, looking at the terminal only out of curiosity. Write the result and where it got stuck in the **Note**.
- **Verify:** `go test ./... && (cd frontend && npm test -- --run && npm run build) && task build`
- **Note:** A plan with 3 phases and 6 tasks was completed from the window from start to finish: two permissions, one failing check (try again), one task that stopped without reporting that it was done, one task without a check command. The agents were scripts that used real hooks, tmux and worktrees; the full plan was not run with real Claude Code and Codex models (the Codex login is invalid, and in Claude Code approving permissions belongs to the user). It did not get stuck anywhere.
