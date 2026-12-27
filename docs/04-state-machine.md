# 04 · State machine

## Statuses

| Status | Meaning | In the interface | Holds a slot |
|---|---|---|---|
| `blocked` | The task it depends on is not done | up next | no |
| `ready` | Can be started, but the plan is paused or automatic advance is off | ready | no |
| `queued` | Can be started, but there is no free slot | waiting for a slot | no |
| `running` | The agent is working | working | yes |
| `waiting` | The agent needs something from you | needs permission / needs an answer | yes |
| `verifying` | The check command is running | checking | yes |
| `review` | The agent has finished, the review is up to you | your review | no |
| `failed` | The check failed | check failed | no |
| `done` | Done | done | no |

"Your turn" = `waiting`, `review`, `failed`.

`stale` is not a status but a flag: it becomes `true` when the task is `running` and more than `stale_after` (10 min by default) has passed since the last event.

## Normalized events

The adapters translate the agent-specific hook payload into these kinds (`events.kind`):

| Event | Source |
|---|---|
| `session_started` | An agent session opened |
| `prompt_submitted` | The user or kule sent a prompt |
| `tool_used` | The agent ran a tool (only a sign of life) |
| `permission_requested` | The agent asks for permission |
| `permission_resolved` | Permission was allowed or denied |
| `turn_completed` | The agent's turn ended |
| `done_reported` | The agent called `kulectl task done` |
| `session_ended` | The session closed |
| `verify_started` / `verify_passed` / `verify_failed` | The check command |
| `user_action` | An action from the interface: `start`, `retry`, `mark_done`, `stop`, `rerun`, `restart`, `runVerify`, `reset` |
| `permission_expired` | The bridge closed without a decision; the question is now in the terminal |
| `launch_failed` | The worktree or the session could not be opened |
| `launch_silent` | The session is open but no hook has arrived for 60 seconds (e.g. the agent is asking whether to trust the folder) |
| `deps_satisfied` | All the tasks it depends on became `done` |
| `deps_changed` | The plan file changed and the dependencies of a task that has not started are no longer done (`ready`, `queued` → `blocked`) |
| `slot_queued` / `slot_released` | The scheduler put the task into the slot queue / took it out (`ready` ↔ `queued`) |
| `ignored` | An event that is not recognized or comes from an old session; it does not affect the status |

The matching hooks are listed in `docs/05`.

## Transitions

```mermaid
stateDiagram-v2
    [*] --> blocked
    blocked --> ready: deps_satisfied
    ready --> queued: picked by the scheduler, no slot
    ready --> running: session_started
    queued --> running: session_started
    running --> waiting: permission_requested
    waiting --> running: permission_resolved / prompt_submitted
    running --> waiting: turn_completed (no done_reported)
    running --> verifying: done_reported (auto_verify on, verify present)
    running --> review: done_reported (auto_verify off or no verify)
    verifying --> done: verify_passed
    verifying --> failed: verify_failed
    review --> verifying: user_action runVerify
    review --> done: user_action mark_done
    failed --> running: user_action retry
    failed --> done: user_action mark_done
    done --> running: user_action rerun
    done --> [*]
```

As a table (the tests are written from this table):

| Current | Event | Condition | Next | `status_reason` | Effect |
|---|---|---|---|---|---|
| `blocked` | `deps_satisfied` | | `ready` | | `Schedule` |
| `ready`, `queued` | `session_started` | | `running` | | |
| `running` | `tool_used` | | `running` | | (only `last_event_at`) |
| `running` | `permission_requested` | | `waiting` | `permission` | `Notify` |
| `waiting` | `permission_resolved` | | `running` | | |
| `waiting` | `prompt_submitted` | | `running` | | |
| `running` | `turn_completed` | no `done_reported` in this turn | `waiting` | `turn_ended` | `Notify` |
| `running` | `done_reported` | `auto_verify` is on and `verify` is present | `verifying` | | `RunVerify` |
| `running` | `done_reported` | otherwise | `review` | | `Notify` |
| `verifying` | `verify_passed` | | `done` | | `UnblockDependents`, `Schedule` |
| `verifying` | `verify_failed` | | `failed` | `verify_failed` | `Notify` |
| `review` | `user_action runVerify` | | `verifying` | | `RunVerify` |
| `review`, `failed` | `user_action mark_done` | | `done` | | `UnblockDependents`, `Schedule` |
| `failed` | `user_action retry` | | `running` | | `SendPrompt(check output)` |
| any | `session_ended` | status is `running` or `waiting` | `waiting` | `session_closed` | `Notify` |
| any | `user_action stop` | a status that holds a slot | `ready` | `stopped` | `KillSession`, `Schedule` |
| `done` | `user_action rerun` | | `running` | | `Launch` |
| `blocked` | `session_started`, `user_action start` | the user skipped the dependency | `running` / `ready` | - / `launching` | - / `Launch` |
| `ready`, `queued` | `user_action start` | reason is not `launching` | `ready` | `launching` | `Launch` |
| `ready`, `running` | `launch_failed` | for `ready`, only `launching` | `ready` | `launch_failed` | `Schedule` |
| any | `user_action reset` | the plan starts over | `blocked` | | the whole state of the task is cleared |
| `ready` | `launch_silent` | reason is `launching` | `waiting` | `no_signal` | `Notify` |
| `waiting` | `session_started`, `tool_used` | reason is `no_signal` | `running` | | |
| `waiting` | `turn_completed` | reason is `no_signal` | `waiting` | `turn_ended` | `Notify` |
| `waiting` | `tool_used` | reason is `permission` | `running` | | permission was given in the terminal |
| `waiting` | `session_started` | reason is `session_closed` | `running` | | |
| `waiting` | `turn_completed` | reason is `permission` | `waiting` | `turn_ended` | `Notify` |
| `waiting` | `permission_requested` | | `waiting` | `permission` | `Notify` |
| `waiting` | `permission_expired` | reason is `permission` | `waiting` | `permission_terminal` | |
| `waiting` | `done_reported` | | same as the `running` row | | |
| `waiting` | `user_action runVerify` / `mark_done` | | `verifying` / `done` | | same as the `review` row |
| `waiting` | `user_action restart` | reason is `session_closed` | `running` | | `Launch` |
| `review`, `failed` | `prompt_submitted` | the user carried on in the terminal | `running` | | |

(status, event) pairs that are not in the table do not change the status; the event is still recorded.

### Why `turn_completed` alone does not mean "done"

An agent's turn ends when the work is finished, but also when it asks a question. The reliable way to tell the two apart is for the agent to say so explicitly: kule adds the instruction "run `kulectl task done` when the work is completely finished" to the end of every prompt. A turn that ends without this report counts as "the agent stopped and waits for an answer" and moves to your turn.

In version 1 (while there is no runner), unless you add this instruction yourself, every finished turn becomes `waiting / turn_ended`; from there you move on with `run the check` or `mark as done`.

## Scheduler rules (version 2)

The scheduler runs on every `Schedule` effect and on every settings change:

1. If the plan is `paused`, start nothing.
2. Sort the `ready` tasks: by phase order, then by order within the phase.
3. Free slots = `max_parallel` − (number of tasks holding a slot).
4. If `auto_advance` is on, start as many tasks as there are free slots (`Launch`); make the rest `queued`.
5. If `auto_advance` is off, start none of them; they stay `ready` and `start now` appears in the interface.

Rules:

- Tasks with the reason `stopped` or `launch_failed` are not started automatically; they need `start now`. Otherwise a stopped task would open again right away.
- A `ready / launching` task holds a slot; it is not started a second time while its session is opening.
- When `max_parallel` is lowered, running sessions are not stopped; only new starts are held back.
- Pausing does not stop running agents; it only keeps new tasks from starting. The interface should have a line that says so.
- When a task becomes `failed`, the tasks that depend on it stay `blocked`. Other phases are not affected.

Reopening: when the app opens, and every 15 seconds after that, tmux is asked which sessions are alive. `running` / `waiting` tasks whose kule-opened session has died become `waiting / session_closed`; those that died while opening become `launch_failed`. A check that was cut short (`verifying`) is run again from the start. Sessions opened outside kule (those without a tmux name) are not part of this check.

A `session_ended` that arrives late from a session kule closed is ignored; otherwise the new session opened with `run again` would look closed.

## Matching a session to a task

When a hook event arrives, the task it belongs to is found in this order:

1. If the agent session id has already been matched to a task, that task.
2. If the `cwd` in the event is inside the worktree path of a task, that task.
3. The `X-Kule-Task` header (the hook command reads it from the `KULE_TASK_ID` environment variable). It comes last because Codex's shared server can show the value of another session (`docs/05`).
4. If none of these match, the event is recorded without a task and appears in the interface as a "session outside the plan" with its name and status (`state.Watch`: working, needs permission, idle). Whether an idle session has finished is decided by `state.Judge` (`docs/05`).

## Replay

When the `events` table is passed through the `Reduce` function from start to end, it must produce exactly the same `tasks.status` values. This makes it possible to recompute old data with new rules when the state machine changes, and makes debugging easier.
