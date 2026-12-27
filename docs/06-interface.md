# 06 · Interface

The screenshots are the source of truth for the design: `design/main-window.png` (1360×1020) and `design/menu-bar.png` (380×540). This document turns them into measurements and behavior. If a picture and this document disagree, the picture wins; record the difference in `docs/07-decisions.md`. For type size, corners and button height, this document applies (K-35).

## Direction

"The spirit of a terminal, in a softer form." One monospace typeface and two sizes, like a TUI (names and buttons 13px, descriptions 12px); but the corners are round, the colors pastel and the spacing generous. The user does not have to know the terminal: every status has a plain sentence and a button to click.

Do not use: gradients, shadows, glass effects, emoji, icon packs, uppercase headings, a second typeface.

## Tokens

`frontend/src/styles/tokens.css`:

```css
:root {
  /* background */
  --bg:            #1C1B22;
  --surface:       #26252F;   /* card, button, input */
  --surface-sel:   #2C2B36;   /* selected row */
  --border:        #3D3B4A;   /* pane border */
  --border-dashed: #4A4759;   /* card that is up next */
  --rail:          #6B677C;   /* finished connector, empty ring */
  --rail-dash:     #5E5A70;   /* connector not open yet */

  /* text */
  --text:          #E4E1EE;
  --dim:           #A19DB3;

  /* accent and status */
  --accent:        #FFB38A;   /* peach: your turn, primary button, focus */
  --on-accent:     #2A1A10;
  --ok:            #8FE0B0;   /* mint: done */
  --run:           #8CC4FF;   /* sky: working */
  --review:        #C7ADFF;   /* lilac: your review */
  --fail:          #FF8FA3;   /* rose: check failed */

  /* type */
  --font: 'JetBrains Mono', ui-monospace, monospace;
  --fs:        13px;          /* name, status, button */
  --lh:        1.5;
  --fs-title:  14px;          /* title of the selected task */
  --fs-id:     20px;          /* id of the selected task */
  --fs-small:  12px;          /* second line, duration, note, field list, command, right header, bottom bar */

  /* corners */
  --r-pane:   10px;
  --r-ctl:     8px;           /* button, card, input */
  --r-row:     6px;
  --r-kbd:     4px;
  --r-mark:    3px;           /* square marker */

  /* spacing */
  --pad-window: 14px 16px;
  --gap-pane:   20px;         /* between panes; leaves room for the title on the border */
  --gap-col:    16px;

  /* height */
  --h-ctl: 30px;              /* button, input, switch, session row */
  --h-row: 28px;              /* rows in the right column */
}
```

Weights: 400 (body), 500 (pane and phase titles), 700 (task id, primary button, "kule").

The font files are bundled under `frontend/public/fonts/` (JetBrains Mono, OFL license). Nothing is loaded from the network at run time.

## Showing status

Every status is shown with three things together: shape, color, text.

| Status | Marker (10×10) | Color | Text |
|---|---|---|---|
| `done` | filled circle | `--ok` | done |
| `running` | 3px ring, blinking slowly | `--run` | working |
| `verifying` | 3px ring, blinking | `--run` | checking |
| `waiting` (permission) | filled rounded square | `--accent` | needs permission |
| `waiting` (turn_ended, session_closed, no_signal) | filled rounded square | `--accent` | needs an answer |
| `review` | filled rounded square | `--review` | your review |
| `failed` | filled rounded square | `--fail` | check failed |
| `ready` | 2px ring | `--text` | ready |
| `queued` | 2px ring | `--dim` | waiting for a slot |
| `blocked` | 2px ring | `--rail` | up next |

Rule: **square = something is expected from you**, **circle = nothing is**.

Blinking: opacity 1 ↔ 0.3, 0.9 s, `ease-in-out`, `alternate`. No animation under `prefers-reduced-motion: reduce`.

For a `stale` task, `· silent for 12 min` is added to the end of the text and the ring turns `--dim`.

## Pane

Every section is a pane: 1px `--border`, `--r-pane`, with the title sitting on the border.

```
╭─ your turn 3 ───────────────────────╮
│                                     │
╰─────────────────────────────────────╯
```

How it is built: the first child of the pane is a row with `margin-top: -10px`; the title has `--bg` as its background and 8px of horizontal padding. The right header (e.g. "2/3 agents working now") sits at the right end of the same row, using the same technique. The inner padding of the pane is `0 8px 8px`.

## Main window

Two buttons in the top bar choose the screen (`aria-current`):

- **sessions:** your turn, in progress, old sessions; on the right, permissions and the selected session. It does not need a plan: it also works in a project without `kule.yaml`, and plan errors are not shown here.
- **task plan:** plan pane, your turn, task plan; on the right, agents, permissions, the selected task.

If the user has not chosen, the plan opens when it has started, otherwise the sessions. Selecting a task switches to the plan screen, selecting a session switches to the sessions screen. `space` works only on the plan screen: a plan that is not visible cannot be started. On the sessions screen `j`/`k` move through the sessions in progress, and the bottom bar counts sessions. The menu bar window does not mention the plan if it has not started.

The regions below are the parts of the two screens:

### 1. Top bar

`kule` (700, `--accent`) · `/` · project name (button: project list, `add a project`, `remove {project}`; `esc` or a click outside closes it) · search input (`/  search tasks, agents, branches`, `--surface`, `--r-ctl`, height `--h-ctl`) · on the right, the connection indicator (8px circle + "connected" / "not connected").

### 2. Plan pane

From left to right: plan name (700) · progress bar (150×6, `--ok` on `--border`) + "2/9 tasks done" · plan status (dot + "running" `--run` / "paused" `--accent` / "not started" `--dim`).

Controls on the right:

| Control | Behavior |
|---|---|
| `up to [-] 3 [+] agents at once` | `max_parallel`, from 1 to 8. The buttons are 28×28 (`--h-row`). |
| switch: `auto-start next task` | `auto_advance`. `role="switch"`. The track is `--ok` when on. |
| switch: `auto-approve all` | On when the project's permission rule is `all` (see the permissions pane). |
| `pause` / `resume` | Plan status. If the plan has not started, the label is `start plan` and the button uses the primary style. |
| `edit plan` | In version 1 it opens `kule.yaml` in the default editor. |

**New plan pane:** the `new plan` button in the top bar opens it above the plan pane (K-38). It has four states:

| State | Content |
|---|---|
| empty | What happens and that it uses the Claude account; a text area; `split into tasks` (⌘↵), `cancel` |
| working | The request, how long it has been running, `stop`. The user can leave the screen; a notification arrives at the end |
| ready | Phases and tasks: id, title, what it waits for, `show prompt`, the check command. Below, which waiting tasks would start too. `approve and start`, `only add to the plan`, `cancel`; a text area to ask for a change. While the plan is running there is only `approve and start`, because new tasks start at once; while the plan has an unanswered question (finished tasks, commands) there is only `only add to the plan` |
| failed | The reason; the request is still in the text area; `try again` |

If a change fails, the earlier proposal stays, with the reason above it.

### 3. Your turn pane

The title is in `--accent`, with the count next to it. Each row:

- marker · id (700) · two lines of text: the task title, and below it the status sentence in `--dim`
- two buttons on the right: primary (`--accent` background, `--on-accent` text, 700) and secondary (`--surface`, 1px `--border`)

Clicking the text part of the row selects the task; the buttons perform the action directly. The selected row has a `--surface-sel` background.

Sentences and buttons:

| Status | Sentence | Primary | Secondary |
|---|---|---|---|
| `waiting` / permission | `{agent} asks for permission: {command}` | allow | deny |
| `waiting` / no_signal | `{agent} opened but has not reported. it may be asking something in the terminal` | go to terminal | stop |
| `waiting` / turn_ended | `{agent} stopped and waits for your answer` | go to terminal | mark as done |
| `waiting` / session_closed | `the {agent} session closed` | restart | mark as done |
| `review` | `{agent} finished and waits for your review` | run the check | open diff |
| `failed` | `{agent} finished, but {summary}` | try again | open log |

Order: the one that has waited longest is at the top. If the pane is empty, a single line: `nothing is waiting for you right now.`

### 4. Task plan pane

Right header: `{active}/{limit} agents working now`.

Grid: the first column is 150px (phase name + progress segments + `1/3`), followed by step columns of equal width. The number of columns is the number of tasks in the longest phase; the header row reads `step 1`, `step 2` ...

- **Row = phase (line of work).** Rows move forward in parallel.
- **Column = order within the phase.** From left to right, each starts when the one before it is done.
- The agent doing the task is named on the bottom line of the card; tasks in the same row can belong to different agents.

Card (`--surface`, `--r-ctl`, padding `7px 10px`):

```
● 1a                       done
User schema and migration
claude code · 13:20
```

- line 1: marker · id (700) · status text on the right (in the status color)
- line 2: title, with `…` if it overflows
- line 3 (`--dim`): `{agent} · {duration or time}`; for `blocked`, `starts after {id}`

Card types:

| Type | Appearance |
|---|---|
| normal | `--surface` background, no border |
| selected | 1px `--accent` border |
| `blocked`, `ready`, `queued` | no background, 1px dashed `--border-dashed` |

Connector between cards: a 2px line, 14px wide. Solid `--rail` if the previous task is done, otherwise dashed `--rail-dash`.

A note below the pane (`--dim`): `rows run at the same time. within a row tasks go left to right, each starting when the one before it is done. the agent doing a task is named at the bottom of its card.`

Plans with phases longer than 3 tasks: columns do not get narrower than 220px, and the pane scrolls horizontally.

The **in progress pane** is above the task plan and the **old sessions pane** is below it. Sessions not opened by kule appear only here and do not mix with plan tasks.

- **Row:** marker · name (500) · status · time since the last activity. Second line (`--dim`): step segments and `{done}/{total}`, then the current step if it is working, otherwise the last message. If there is a note, a third line (`--accent`): `note: {note}`.
- **In progress:** a session that is working, waits for permission or for your answer, or moved in the last 12 hours. `move to old` and `move to in progress` change this; a session moved to old comes back when it starts working again.
- **Old:** stays collapsed, `show all` opens it. Search shows matches by itself.
- A session that waits for you is only in the your turn pane and is not repeated here. Order: working, on hold, done; within each group the most recently active is at the top. The right header counts them (`1 working · 3 on hold · 4 done`), leaving out zeros. Status and duration are fixed-width columns; the step bar is visible only while there are unfinished steps.
- The status of a stopped session is read from its last turn (`docs/05`): `needs an answer`, `on hold`, `done`; `idle` if it cannot be read. The second line shows the sentence this result was read from.
- Sessions archived in Claude are hidden. A session that is not in Claude's list is hidden after 24 hours of silence. A session that waits for permission also appears in the your turn pane: the whole request, `allow`, `deny`, `open in claude`. A session whose last turn ended with a question is there too: the question itself, `open in claude`, `move to old`. For a question kule cannot hold (an expired request, `AskUserQuestion`), only `open in claude` remains.

### 5. Right column (360px)

**Agents pane:** for each agent, its name (500) + `{n} open sessions`, and below it that agent's tasks that have started but are not done: marker · id · title · status text. Rows are `--h-row` high, and a click selects the task.

**Selected task pane:** its title is `phase {n} · {phase name}`.

- id (`--fs-id`, 500) + status pill (`--surface` background, fully rounded, marker + text)
- title (`--fs-title`, 500)
- field list (label column 72px, `--dim`): `agent`, `branch`, `last event`
- `check that runs at the end`: a `$ {command}` box (`--surface`, `--r-ctl`), with the last result below it (`passed · 13:20`, `failed · 2 tests failed · 13:46`, `has not run yet`)
- `last message from the agent`: a plain paragraph; the section is not drawn if there is no message
- two buttons at the very bottom, stacked: primary (with `enter` on its right) and secondary (with `t` on its right)

Buttons by status:

| Status | Primary | Secondary |
|---|---|---|
| `waiting` / permission | allow | deny |
| `waiting` / other | go to terminal | mark as done |
| `running`, `verifying` | go to terminal | stop |
| `review` | run the check | open diff |
| `failed` | try again | open log |
| `done` | open diff | run again |
| `blocked`, `ready`, `queued` | start now | change agent |

For a `blocked` task, `start now` skips the dependency, so it asks for a one-line confirmation: `{id} is not done yet. start anyway?`

**Manager pane** (sessions screen only, K-39): above the permissions pane.

- Not connected: one line on what it does and `connect a manager`. The form has radio buttons: `my chat on chatgpt.com` (with a field for its address), `a new codex conversation`, then the user's Codex conversations, those of this project first. A text to start from is optional; a new conversation reads the project's documents. The form says what goes to OpenAI.
- Connected: name, `thinking about what comes next · {time}` or `waits until a session finishes`, the error with `try again`, `connect again` while the sessions' hooks are too old to take messages, the switch `send without asking me`, the last 4 things said (`show everything` opens the rest), a field to write to the manager, `disconnect`.

For a chat on chatgpt.com the pane `ask the manager` appears in the main column when there is news: `copy the question and open the chat`, then `take the copied answer`.

Messages waiting for approval are in the main column below `your turn`: `the manager wants to send` with `send` and `do not send`; `your turn` is left out while it has nothing else to show, and the counts at the bottom and in the menu bar include them. Those on their way are below them; if the session does not listen, `open the session` starts it and the message follows on its own; `copy the message` is for passing it on by hand.

**Work sheet pane** (sessions screen, only with a manager or a file, K-44): below the manager pane. Without a file: what it is for, `use {name}` for every Excel file in the project's folder and in `docs`, `make a new one`. With one: name, `{open} open · {closed} closed · changed {time} ago`, what is wrong with it, who keeps it, `open in excel`, `disconnect` (the file stays).

**Decisions pane** (sessions screen, only with a manager or decisions, K-43): below the work sheet. The newest 4 that hold, each with its id, time, who decided it, the reason and `no longer holds`. `show everything` adds the others under `changed or taken back`, with `changed by d3` or `taken back`; one that was taken back has `holds again`. `write down a decision` opens a field, `copy the log` copies everything as Markdown.

**Permissions pane:** three options (radio buttons) below the agents pane: `always ask`, `ask when risky, approve the rest`, `approve everything`. Below them, what the selected one does, and the last 5 requests, opened with `show recent requests` (command / decision · time · session or task). The rule belongs to the open project. The `auto-approve all` switch in the plan pane is a shortcut for the same rule: turning it on selects `approve everything` and also approves the requests waiting at that moment, turning it off goes back to `always ask`.

**When a permission request arrives:** the window comes to the front of all windows and to the current desktop, without taking keyboard focus. It returns to its normal order when the request closes or the window loses focus; for a question that cannot be answered here, it stays on top for 10 seconds. A new request is scrolled into view, and `allow` is ignored for the first second. A request approved automatically does not bring the window forward.

**Selected session pane:** when a session card is selected, it takes the place of the task pane: status pill, name, fields (`folder`, `branch`, `last event`), the `your note` field (a single line, saved on `enter` or when leaving the field), the session's own task list, your last message, the agent's last message. The primary button is `open in claude` (`enter`); below it, if the session is idle, `move to old` or `move to in progress`.

### Bottom bar

`--surface` background, `--r-ctl`. Counts on the left: `{total} tasks · {n} done · {n} your turn · {n} working · {n} up next` (numbers in the status color). On the right the language (`en`, `tr`; the one in use is `aria-pressed`) and the keyboard hints, in the `kbd` style.

## Keyboard

| Key | Action |
|---|---|
| `j` / `k` | Next / previous task (by phase, then by step) |
| `h` / `l` | Previous / next step in the same row |
| `enter` | Primary action of the selected task |
| `t` | Secondary action of the selected task |
| `space` | Pause / resume the plan |
| `/` | Focus the search box |
| `g` `s` | Go to the first task under "your turn" |
| `?` | List of shortcuts |
| `esc` | Leave the search box / a dialog |

Shortcuts do not work while an input has focus. Focus ring: 2px `--accent`, 2px offset.

## Menu bar

**Icon:** with the "your turn" count next to it. If the count is 0, only the icon.

**Window** (380px wide, 16px corners instead of `--r-pane`, type `--fs`):

1. top row: `kule / {project}` · plan status on the right
2. `your turn {n}` pane: the task that has waited longest is expanded (`--surface-sel` background, primary + secondary button below; for a permission request, what is being allowed is written above the buttons), the others take one row each (marker · id · title / status · duration)
3. `working {n}` pane
4. `up next {ids}`
5. bottom buttons: `open window` (primary) · `pause plan`

The height follows the content, between 160 and 800px. `open diff` and `open log` open in the main window. Right-click menu: `open window`, `quit kule`. Closing the main window does not quit the app.

## Notifications

When a task enters one of the "your turn" statuses, a system notification is sent:

| Status | Title | Text |
|---|---|---|
| permission | `2b needs permission` | `docker compose up -d postgres` |
| stopped | `1b needs an answer` | the first 120 characters of the agent's last message |
| review | `1b is done, your review` | task title |
| failed | `4a: check failed` | check summary |

When a task passes its check, `2b is done` is sent, and `the plan is finished` for the last one; not when the user marks it as done. `attention_only` leaves these out.

When a session outside the plan asks for permission, `{session} needs permission` is sent, or `{session} waits for your answer` if only its own window can answer. When a session outside the plan finishes its turn, `{session} is done` is sent; when it wants an answer, `{session} waits for your answer`. The body holds the sentence of the result. `attention_only` sends the second one. A session on hold sends no notification.

When a proposal for a new plan is ready, `the new plan waits for your approval` is sent; when it failed, `the new plan could not be prepared` with the reason. Both levels except `off` send them.

When the manager proposes messages, `the manager's messages wait for your approval` is sent; when it could not be asked, `the manager could not be asked` with the reason. When it only has a note for the user, `the manager has a word for you` is sent, not with `attention_only`.

Clicking a notification opens the window and selects the task or session. No second notification is sent for the same task within 60 s. Events older than a minute (those that piled up while the app was closed) produce no notification; the window already shows the result.

Silence: if a working task sends no event for `stale_after`, a `3a has been silent for 12 minutes` notification is sent once. In `config.yaml`, `notifications: attention_only` keeps only what waits for the user, and `off` turns all of them off.

Notifications come with the default sound of macOS, which follows the focus mode and the sound setting of the user. Permission is requested when kule starts; macOS asks only once. Without it a strip under the top bar says so, with `open settings`, and goes away by itself once permission is given. With `notifications: off` nothing is asked. The status is also shown in the help dialog (`?`). Notifications and the right-click menu of the menu bar icon are drawn by the system, so their texts come from the Go side (see Texts).

## Edge cases

| Case | What is shown |
|---|---|
| No project | A single pane in the middle: an `add a project` button and one sentence of explanation |
| `kule.yaml` has errors | A list of errors (file:line + message) and `open the file` in place of the plan pane |
| No `kule.yaml` | `new plan` (primary) and `create an example plan` in place of the plan pane |
| Commands not approved | An `approve the commands` pane below the plan pane: list of commands, `i have read them, approve`, `open the file` |
| Plan not started | All cards are dashed; primary `start plan` in the plan pane |
| Everything done | Your turn pane: `plan finished. {n} tasks, {duration}.` |
| Hooks not installed | A strip under the top bar: `{agent} is not connected` + `connect` |
| Hook installed, no event yet | Strip: `waiting for {agent}` + `what to do` |
| No tmux | Strip: `tmux is not installed` + `what to do` |
| Unmatched session | A row in the `in progress` or `old sessions` pane (section 4) |
| Collector port in use | Strip: `port 4317 is in use` + `try another port` |

### Connections dialog

The `what about the finished tasks` pane appears below the plan pane when the plan name or the prompt of a finished task changes, or when `start the plan over` is chosen from the project menu. It has two buttons: `same work, carry on` and `start over` (K-22).

A permission request is written in full, with its line breaks; if it exceeds 12 lines it scrolls, and a line below says that there is more. Characters that are invisible or change the writing direction are written out, like `\u{202e}`.

The connection indicator at the top right is a button and opens the `connections` dialog: event listener, claude code, codex, tmux and kulectl, one below the other; each with its status and, if needed, a single button. After `connect` and `disconnect`, the paths of the changed file and its backup are shown here.

Hook status: `not connected` if the settings file has no kule entry; `waiting` if it has one but no event has arrived since the file changed (nor in the last 24 hours); otherwise `connected`.

## Narrow windows

- Below 1100px: the right column moves under the main column.
- Below 760px: the task plan scrolls horizontally, and the plan pane controls move to the next line.
- Smallest window: 720×560.

## Texts

kule speaks English and Turkish (K-37). The language is chosen in the bottom bar and kept as `language` in `~/.kule/config.yaml`; without a choice it is the first language of the system that kule speaks, otherwise English. The change applies at once, to notifications and the menu as well. Texts that are already on record, such as the summary of a check, stay in the language they were written in.

- **Window:** `frontend/src/i18n/en.ts` and `tr.ts`, each text under a key. `en.ts` decides which keys exist; a key that is missing in another language does not compile.
- **Everything else** (notifications, menu, errors, `kulectl`, the text added to a prompt): `internal/i18n`. The English text is written where it is used, `i18n.T("…")` or `i18n.Err("…")`, and is the key of its translation in `internal/i18n/tr.go`. A test finds texts without a translation.

Texts are written in lowercase; proper names (task titles, commands) stay as the user wrote them. A new language is one file on each side, plus its name in `frontend/src/i18n/index.ts` and `internal/i18n/i18n.go`.
