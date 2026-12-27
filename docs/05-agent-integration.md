# 05 · Agent integration

Kule talks to agents in three ways: it **listens** through hooks, **starts** them from the command line, and **answers** through the permission hook.

> This document is based on information checked against the official documentation on 27 December 2026. Hook systems change quickly; the first step of every adapter task is to read the relevant page again and collect sample payloads from a real session.
>
> - Claude Code hooks: https://code.claude.com/docs/en/hooks
> - Codex hooks: https://developers.openai.com/codex/hooks

## 1. Common layout

The hook systems of the two agents have the same shape: event name → matcher groups → handlers. A handler is a command, and the event payload arrives on stdin as JSON. Both share these fields: `session_id`, `transcript_path`, `cwd`, `hook_event_name`.

Kule uses the same command for both agents:

```
kulectl hook <agent>            # event report: never blocks, prints nothing
kulectl hook <agent> --decide   # permission request: waits for the decision, writes the decision JSON to stdout
```

### The `kulectl hook` contract

This command runs at every step of the agent; if it misbehaves, it slows the agent down or breaks it. The rules are strict:

1. It reads stdin to the end.
2. It takes `KULE_TASK_ID` and `KULE_PLAN_ID` from the environment and adds them as headers.
3. It sends `POST /v1/events/<agent>` to the collector. The timeout is 300 ms.
4. If it cannot connect, or the collector does not accept the event, it appends the event to `~/.kule/spool/events.jsonl` (under a file lock). The app imports and empties this file when it starts.
   Every event carries a random id (`X-Kule-Event`, `uid` in the spool); if the same event arrives by both routes, it counts once. When a payload exceeds 1 MB, `tool_response` is dropped first, then `tool_input`.
5. **It always exits with 0 and writes nothing to stdout.** Errors go to `~/.kule/logs/hook.log`.

In `--decide` mode:

1. It sends `POST /v1/permission/<agent>` and waits for the answer (60 s at most by default, `config.yaml` → `permission_wait`).
2. If the answer is `allow` or `deny`, it writes the JSON the agent expects to stdout.
3. If the app is closed, the time runs out, or the user chooses "ask in the terminal", it **exits with 0 without writing anything**. The agent then shows its own usual permission prompt in the terminal.

In `--listen` mode (Claude Code only, K-39) the command runs in the background, next to a session whose turn has ended:

1. It sends `POST /v1/listen/<agent>` and waits. While kule is closed it tries again every 5 seconds.
2. If the answer has a message, it writes it to stderr and **exits with 2**. This is the only exception to rule 5; Claude Code then starts a new turn with that text.
3. It exits with 0 when the user went on in the session, a newer listener took its place, or the agent that started it is gone.

### Path of the hook command

The examples say `kulectl` for brevity; the settings file gets the full path: `~/.kule/bin/kulectl hook <agent>`. This is a copy of the binary inside the app, refreshed at every start (K-24). That way the hooks keep working even if the app is moved or deleted, and the Codex trust hash does not change. In sessions opened by kule, the same directory comes first in `PATH`.

## 2. Claude Code

### Settings file

Hooks live under the `hooks` key of the settings file. Locations:

| File | Scope |
|---|---|
| `~/.claude/settings.json` | all projects |
| `<project>/.claude/settings.json` | one project, committed |
| `<project>/.claude/settings.local.json` | one project, not shared |

By default kule writes to **`.claude/settings.local.json`**: only projects managed by kule are affected, and nothing enters the repository. When the runner creates a worktree, it writes the same file there too.

```json
{
  "hooks": {
    "SessionStart":     [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] },
                         { "hooks": [{ "type": "command", "command": "kulectl hook claude --listen", "timeout": 86400, "asyncRewake": true }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PostToolUse":      [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PostToolUseFailure": [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Notification":     [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Stop":             [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] },
                         { "hooks": [{ "type": "command", "command": "kulectl hook claude --listen", "timeout": 86400, "asyncRewake": true }] }],
    "StopFailure":      [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Interrupt":        [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "SessionEnd":       [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PermissionRequest": [
      { "hooks": [{ "type": "command", "command": "kulectl hook claude --decide", "timeout": 90 }] }
    ]
  }
}
```

What is known:

- Every handler group has an optional `matcher` (e.g. `"Bash"`); for tool events it filters by tool name.
- Handler types include `command` and `http`. An HTTP hook sends the same payload as a POST body; kule uses `command` because events must be stored while the app is closed.
- Command hooks have a default timeout of 600 s; `SessionEnd` hooks share a total budget of 1.5 s, so `kulectl hook` has to be fast.
- Hooks receive the `CLAUDE_PROJECT_DIR` environment variable.

### Event mapping

| Claude Code event | Kule event | Note |
|---|---|---|
| `SessionStart` | `session_started` | `source` field: `startup`, `resume`, `clear`, `compact`, `fork` |
| `UserPromptSubmit` | `prompt_submitted` | |
| `PostToolUse`, `PostToolUseFailure` | `tool_used` | only a sign of life; `tool_name` is stored as the summary. If the command is `kulectl task done`, it becomes `done_reported` |
| `PermissionRequest` | `permission_requested` | arrives in `--decide` mode; `tool_name`, `tool_input` |
| `Notification` | (depends on the type) | `permission_prompt` → `permission_requested` (when the bridge is off), `idle_prompt` → `turn_completed` (makes up for a missed `Stop`) |
| `Stop` | `turn_completed` | `last_assistant_message` is the last message. If `background_tasks` contains a running subagent, the turn is not over and the event counts as `tool_used` |
| `StopFailure`, `Interrupt` | `turn_completed` | an API error or an interruption by the user; `Stop` does not arrive in these two cases |
| `SessionEnd` | `session_ended` | if `reason` is `clear` or `resume`, the terminal stays open and the event counts as `ignored` |

Events not in the list (`SubagentStart`, `SubagentStop`, `PreCompact` ...) are not listened to for now. They are easy to add later because the raw payload is kept in `events.raw`.

### Session list

Hooks only report sessions that move after they are connected. To show idle ones too, kule reads Claude's own lists every 5 seconds (`internal/agents/claude/listing.go`):

- `claude agents --json`: open sessions and their states (`busy`, `waiting`, `idle`). This is an official command.
- `~/Library/Application Support/Claude/claude-code-sessions/*/*/local_*.json`: the records of the desktop app. Only `cliSessionId`, `title`, `cwd`, `isArchived` and `lastActivityAt` are read. **This is an undocumented format**; if it changes, idle sessions drop off the list and nothing else breaks.

- `~/.claude/projects/*/<session>.jsonl`: the last 4 MB are read, for sessions in progress whenever they move and for old ones only when selected; the last messages, the last tool and the session's task list come from here. This format is undocumented too, and lines that cannot be understood are skipped.

`open in claude` opens the address `claude://claude.ai/epitaxy/<local_…>`. Kule does not write to these files. Only sessions of projects added to kule are picked up.

### Permission decision

The JSON to write to the stdout of the `PermissionRequest` hook:

```json
{
  "hookSpecificOutput": {
    "hookEventName": "PermissionRequest",
    "decision": { "behavior": "allow" }
  }
}
```

To deny, use `"behavior": "deny"` and an optional `"message"`. Exit code 2 does not count as a decision for this event; the decision is given only through JSON.

The input payload contains `tool_name`, `tool_input` and optionally `permission_suggestions`. The single line shown in the interface is built from these: `tool_input.command` for `Bash`, the file path for file tools.

The `AskUserQuestion` and `ExitPlanMode` tools also produce a `PermissionRequest`, but they cannot be answered with "allow" alone (they require `updatedInput`). The bridge does not wait on these and the question stays in the terminal; automatic approval does not apply to them either.

Requests from sessions outside the plan go through the same bridge; the session's folder must be inside a project that was added to kule. The project does not need a plan (K-36).

### How the turn of a session outside the plan ended

`Stop` only says that the turn is over; it does not say whether the work is done or something was asked. Two seconds after the turn ends, the session's transcript is read and `state.Judge` checks in this order:

1. `ask` in the `wrap_up` call, or a question at the end of the last message: `asks`.
2. The `wrap_up` summary, or the last message if there is none: a sentence that waits for the user gives `asks`, a sentence that waits for something else gives `waits`.
3. No summary, and the task list has an open step: `waits` (work may still be running in the background).
4. Everything else: `done`.

Step 2 looks for Turkish and English patterns and can be wrong, so the sentence it was read from is always shown next to the result. No model is called. The Codex transcript is not read, so its result is empty.

### Automatic approval

Every project has a rule (`projects.approval`, `internal/approval`). It applies only to requests that arrive with `--decide`, that is, those waiting for an answer at that moment; an old request from the spool is not approved.

| Rule | Approved without asking |
|---|---|
| `ask` | nothing (default) |
| `safe` | whatever does not look risky. Deleting, rewriting history, sending data out, gaining rights and writing to agent settings are asked about; so is a request whose text is incomplete |
| `all` | everything |

`safe` looks at the text, not the intent: a command can disguise itself, and a harmless command may be asked about. An approved request is written to the `permission_requests` table with the decision `auto`; if it cannot be written, it is not approved.

### Starting

```
claude "<prompt>"
```

This opens an interactive session with the first prompt. Verify it against the output of `claude --help` in task 5b; if flags are needed for the permission mode or the model, they are added to the command template in `config.yaml`.

### Splitting a request into tasks

```
claude --print --safe-mode --tools Read,Glob,Grep --permission-mode dontAsk --no-session-persistence --name kule-planner --output-format json --json-schema <schema>
```

Runs in the project folder with the request on standard input (`internal/agents/claude/planner.go`, K-38). `--safe-mode` leaves out hooks, plugins and MCP servers, so the run does not report to kule as a session (`claude agents` still lists it as an interactive one, so kule skips the name `kule-planner`); `CLAUDE.md` is left out too, which is why the instructions tell Claude to read it. `--tools` leaves only reading. The answer is in `structured_output`; with `is_error` the reason is in `result`. The run is stopped after 10 minutes. It uses the account and the default model of the user.

### Messages to an idle session

A `Stop` hook with `asyncRewake` keeps running after the turn has ended. When it exits with 2, Claude Code shows its stderr to the session as a system reminder and starts a new turn; the end of that turn starts the hook again (tested on 2.1.357 in print mode with streaming input, which the desktop app uses too). The wait ends after 24 hours.

The Claude app closes the process of a session that is left alone, sometimes after a few minutes, and the listener ends with it. The same hook therefore runs on `SessionStart` too: when the session is opened again, its process starts and takes the message although nobody typed anything (tested on a session resumed without a prompt). If the user sends a message to such a session, kule opens it in the Claude app. With automatic sending it does not, because the user may be writing there; it notifies instead (K-42).

## 3. Codex

### Settings file

| File | Scope |
|---|---|
| `$CODEX_HOME/hooks.json` (default `~/.codex/hooks.json`) | user |
| `<project>/.codex/hooks.json` | trusted project |
| `[[hooks.<Event>]]` in `config.toml` | inline form of the same thing |

For Codex, kule writes to the **user-level** `hooks.json`. The reason: Codex asks the user to review and trust unmanaged hooks before it runs them, trust is tied to the hash of the hook, and project hooks load only from trusted project layers. A single user-level installation is preferred so that approval is not needed again in every worktree.

After installation, tell the user: open Codex, type `/hooks`, review the hooks of kule and trust them. If this step is skipped, the hooks silently do not run; the first-time setup screen must check for this (show "waiting for codex" until a test event arrives).

```json
{
  "description": "kule: agent status tracking",
  "hooks": {
    "SessionStart":      [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "UserPromptSubmit":  [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "PostToolUse":       [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "Stop":              [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "Interrupt":         [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "SessionEnd":        [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "PermissionRequest": [
      { "hooks": [{ "type": "command", "command": "kulectl hook codex --decide", "timeout": 90 }] }
    ]
  }
}
```

What is known:

- Supported events: `SessionStart`, `SubagentStart`, `UserPromptSubmit`, `PreToolUse`, `PermissionRequest`, `PostToolUse`, `PreCompact`, `PostCompact`, `PreModelRequest`, `PostModelRequest`, `SubagentStop`, `Stop`, `Interrupt`, `SessionEnd`.
- Handler types: `command` and `mcp_tool`.
- The payload arrives on stdin as a single JSON object. Besides the common fields it has `model`, and `turn_id` for turn-scoped events.
- Hooks are on by default; they can be turned off with `[features] hooks = false` in `config.toml`.
- Because the hooks are at user level, Codex sessions outside kule send events too. If there is no `KULE_TASK_ID` and `cwd` does not fall inside a known project, the collector stores the event as "unmatched" and it does not clutter the main list in the interface.

### Event mapping

| Codex event | Kule event |
|---|---|
| `SessionStart` | `session_started` |
| `UserPromptSubmit` | `prompt_submitted` |
| `PostToolUse` | `tool_used` |
| `PermissionRequest` | `permission_requested` |
| `Stop`, `Interrupt` | `turn_completed` |
| `SessionEnd` | `session_ended` |

### Permission decision

Same shape as Claude Code: `hookSpecificOutput.decision.behavior` is `"allow"` or `"deny"` (with an optional `message` when denying). If any matching hook denies, the denial wins; if none decides, the usual approval prompt appears.

While kule waits for a decision, Codex prints `Running hooks` in the terminal and shows the prompt only once the hook ends (0.180.0). To answer from the terminal, choose `ask in the terminal` or wait for the time to run out. Allow and deny were tested with the real Codex; a denial appears in the terminal as `Blocked by hook: denied in kule`. For patch requests (`apply_patch`), the touched files are shown instead of a command.

### Starting

```
codex --no-daemon "<prompt>"
```

`--no-daemon` is required: Codex runs interactive sessions in a shared background server, and hooks see the environment of that server. If the session that first started the server came with `KULE_TASK_ID=1a`, the hooks of every later session say `1a` too (measured on 0.180.0). This is why the worktree path takes precedence over the environment variable when matching (`docs/04`).

### The manager

```
codex exec --sandbox read-only --disable hooks --config approval_policy="never" -C <project> --json --skip-git-repo-check --output-schema <file> -
codex exec --sandbox read-only --disable hooks --config approval_policy="never" resume --json --skip-git-repo-check --output-schema <file> <thread> -
```

The first line starts a conversation, the second goes on with one (`internal/agents/codex/manager.go`, K-39). The question is on standard input. The output is one JSON object per line: `thread.started` has the id, the last `item.completed` of type `agent_message` has the answer, `turn.failed` the reason; an item of type `error` is only a warning. kule uses the Codex inside the ChatGPT app if there is one, else `codex` on the `PATH`.

Only one program may write to a conversation. While it is open in the ChatGPT app, `resume` fails with `already has an active writer` (measured on 0.180.0-alpha.5.1). kule then asks again with `fork` in place of `resume`: a copy that knows everything said so far, with an id of its own, which is the manager from there on (K-41). The chat in the app does not see what follows.

The user's conversations come from `codex app-server` (`thread/list`, JSON lines on standard input and output, which has to stay open until the answer is there). Chats on chatgpt.com are not among them, and there is no supported way to read or continue those from a program. For such a chat the user carries the messages (K-40): kule copies the question, which then also asks for a JSON code block, opens the address in the browser, and reads the answer from the clipboard when the user presses the button. The clipboard is never read otherwise.

When a session outside the plan ends its turn with a result or a question, kule sends its last message (the final 6000 characters) together with the list of current sessions. The manager answers with `note` (for the user) and `messages` (`session`, `text`). One question runs at a time; what arrives meanwhile goes into the next one, and a report that could not be delivered is sent again with it. Without the user, a session gets 5 messages in a row at most.

## 4. Starting a session (runner, version 2)

When a task starts, in this order:

1. **Worktree:** `git worktree add <project>/.kule/worktrees/<task> -b task/<task>-<short-name> <base>`. The base is the branch of the task it depends on, or the main branch of the project if there is no dependency. If there are several dependencies, the first one is the base and the interface shows the warning "merge the other dependencies yourself".
2. **Hook settings:** for Claude Code, `.claude/settings.local.json` is written into the worktree; if the project has the same file, it is copied first so that your permission rules also apply in the worktree. The Codex hook is at user level; if it is not installed, the task does not start and the user is told how to install it.
3. **Prompt:** a fixed suffix is added to the task's prompt:

   ```
   ---
   This task is managed by kule (task: 2b).
   This directory is a separate git worktree for the task, branch: task/2b-stock. Commit your work on this branch before you finish.
   When the work is completely done and the check command passes for you, run this on its own: kulectl task done
   If you get stuck, stop and write down your question; do not run "kulectl task done".
   Check command: go test ./internal/stock/...
   ```

4. **Session:** `tmux new-session -d -s kule-<plan>-<task>-<n> -c <worktree> -e KULE_TASK_ID=<task> -e KULE_PLAN_ID=<plan> -- <agent command>`.
   Requires tmux 3.2 or later (`-e`). The command does not go through a shell. `PATH` is passed with `/usr/bin/env PATH=...` rather than `-e`, because tmux always uses the caller's `PATH` in a new session. `PATH` is taken from the user's login shell; an app opened from Finder cannot see Homebrew.
   If the session closes within a second, the start counts as failed and everything done up to that step is rolled back.
5. When the first `SessionStart` event arrives, the agent's session id is linked to the task.

`kulectl task done` sends a `POST /v1/tasks/done` request. The task is looked up first by working directory, then by `KULE_TASK_ID`; if it is not found, the command exits with 1. If kule is closed, the report waits in the spool.

Actions:

| Action | What it does |
|---|---|
| go to terminal | Opens `tmux attach` in the app named by `terminal` in `config.yaml`. `Terminal`, `iTerm`, `Ghostty`, `Alacritty`, `kitty` and `WezTerm` are recognized; any other name runs through `open -a <name>`, and a value containing `{command}` works as a command template |
| stop | `tmux kill-session`; the worktree and the branch stay |
| try again | Sends "the check failed, here is the output: ..." to the same session with `tmux send-keys`; opens a new session if that one is closed |
| open diff | Shows, inside the app, how the task branch differs from its base, including uncommitted work. For a task without a worktree (opened outside kule), the uncommitted changes of the project |
| change agent | Switches a task that has not started to the next agent. Kept only in kule's database, `kule.yaml` does not change |
| run the check | Runs the check command in the worktree with `sh -c` and writes the output under `.kule/verify/` |

Version 1 has no runner; a simple command that provides the same matching:

```
kulectl run 2b            # opens the task's agent in the current directory with KULE_TASK_ID=2b
kulectl run 2b -- codex   # choose the agent yourself
```

## 5. To be verified

These points could not be settled from the documentation; test them with a real session in the relevant task and write the result here:

- [x] Do hook commands inherit the environment variables of the agent process (`KULE_TASK_ID`)? Claude Code 2.1.357: yes. Codex 0.180.0: only with `--no-daemon` and `exec`; in the shared server the value of the first session is seen. (3b, 3c)
- [x] In the `Stop` payload, the agent's last message arrives in the `last_assistant_message` field for both agents; the transcript is not read. (3b, 3c)
- [x] What does the terminal show while the `PermissionRequest` hook waits for a decision? Claude Code 2.1.357: the usual prompt is on screen **at the same time** as the hook; the user can answer in either place. When the answer comes from the terminal, the hook process receives `SIGTERM`, and kule learns of it from the dropped connection. If the hook exits without output, the prompt stays. When kule denies, the agent sees `Reason: denied in kule` and the turn continues. (6a)
- [x] The folder trust of a project carries over to its worktrees: in a worktree under `.kule/worktrees/` of a trusted project, Claude Code did not ask the trust question. (6a)
- [x] In Claude Code, `"async": true` runs the hook in the background. Kule does not use it: events could arrive out of order, and `kulectl hook` takes only a few milliseconds anyway. (3b)
- [x] In interactive mode, `claude` and `codex` take the first prompt as a positional argument. Tested on Codex 0.180.0; for Claude Code see `claude --help` (`claude [options] [command] [prompt]`). (3f)
- [x] In Codex, once a user-level hook is trusted, it is trusted in worktrees too. Trust is stored in `config.toml` by file path + event + hook hash; if the hook command changes, Codex asks again. There is also folder trust: trust given to the main repository covers its worktrees. (3c)

Sample payloads are under `testdata/hooks/`. The Claude Code payloads come from a real `claude -p` session; `notification_*`, `stop_failure` and `interrupt` come from the examples in the official documentation. The Codex payloads were captured from the real `codex exec` 0.180.0 binary with a fake local model server (the Codex login on this machine was not valid); `interrupt` comes from the documentation.

Not tested: **allowing** a request through kule in a real Claude Code session; granting permission is up to the user, so the trials used only deny and `Esc`. The `idle_prompt` and `Interrupt` events were tested only with the examples in the documentation.
