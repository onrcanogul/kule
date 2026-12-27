# 07 · Decisions and open questions

When a decision changes, do not delete its row; add a new row and write "superseded, see K-xx" on the old one.

## Decisions made

| No | Date | Decision | Why |
|---|---|---|---|
| K-01 | 2026-12-27 | A desktop app, built with Wails | A single binary with a Go backend; menu bar support |
| K-02 | 2026-12-27 | Status is derived from hook events, not from what the agent claims | An agent forgets to update a file; hooks are deterministic |
| K-03 | 2026-12-27 | A finished turn does not count as "done"; a task is done when its check command passes | A turn also ends when the agent asks a question |
| K-04 | 2026-12-27 | While the app is closed, hook events pile up in a file and are imported at startup | So that no separate background service is needed |
| K-05 | 2026-12-27 | Visual direction: "terminal spirit", dark, monospace, rounded corners, pastel | The yellow and black design with sharp corners was found too harsh |
| K-06 | 2026-12-27 | The app does not only watch, it runs the plan in parallel | User request |
| K-07 | 2026-12-27 | Board row = phase (line of work), column = order within the phase; the agent is named on the card | Work is handed out in order, as `1a, 1b, 1c` |
| K-08 | 2026-12-27 | Delivery in two stages: version 1 watch + notify, version 2 start + manage | The second stage needs session management and the permission bridge; the first is useful on its own |
| K-09 | 2026-12-27 | "your turn" is sorted oldest first everywhere; so is the sample data | The two design images use different orders; `docs/01`, `docs/03` and `docs/06` state the same rule |
| K-10 | 2026-12-27 | The snapshot carries a kind + detail instead of a sentence (the texts are now in `frontend/src/i18n`, K-37) | `tr.ts` is the only place for interface text |
| K-11 | 2026-12-27 | Missing rows were added to the transition table (permission given in the terminal, `mark as done`, `restart`, `launching`) | The buttons in `docs/06` and the real order of hooks require these transitions |
| K-12 | 2026-12-27 | The minimum macOS version is 13 | Go 1.27 does not support anything older |
| K-13 | 2026-12-27 | The app logic is in `internal/engine`; `internal/app` is only the Wails layer | So that the whole flow can be tested without a window |
| K-14 | 2026-12-27 | When matching sessions, the worktree path comes before `KULE_TASK_ID`; Codex is opened with `--no-daemon` | Codex's shared server gives every hook the environment of the first session |
| K-15 | 2026-12-27 | A `kulectl task done` call is also recognized from the tool hook | The command may not be able to reach kule from inside the agent's sandbox; the hook always can |
| K-16 | 2026-12-27 | The text of notifications and of the tray menu lives on the Go side (superseded, see K-37) | These are drawn by the system, not by the interface; `tr.ts` cannot be read from Go |
| K-17 | 2026-12-27 | The defaults V-01 (tmux), V-02 (macOS only) and V-04 (worktree) were taken as accepted | The user wanted all phases carried out without stopping to ask |
| K-18 | 2026-12-27 | `.kule/` and the hook settings in the worktree are ignored through `.git/info/exclude`; the project's `.gitignore` is not touched | It works without asking and does not change a file shared with others |
| K-19 | 2026-12-27 | The session name is `kule-<plan>-<plan no>-<task>` (superseded, see K-23) | So that two plans with the same name do not end up in the same tmux session |
| K-20 | 2026-12-27 | The text added to the prompt asks the agent to commit its work on the task branch | A dependent task is branched off the commits of this branch; work that is not committed does not reach it |
| K-21 | 2026-12-27 | The permission bridge is on by default | Claude Code also shows the question in the terminal while it waits for the hook, so it does not look stuck |
| K-22 | 2026-12-27 | If the plan name or the prompt of a finished task changes, kule asks: carry on or start over. No new task starts until there is an answer | Ids like `1a, 1b` repeat in every plan; matching them without asking showed work as done that had not been done |
| K-23 | 2026-12-27 | The session name is `kule-<plan>-<task>-<task no>` (replaces K-19) | When long names were cut off, two tasks ended up in the same session, and opening one closed the other |
| K-24 | 2026-12-27 | `~/.kule/bin/kulectl` is a copy, not a link into the app; it is refreshed at every startup (implements K-04) | Hooks must keep working when the app is moved or deleted, or the `.dmg` is ejected |
| K-25 | 2026-12-27 | A permission answer carries the number of the request shown on screen; the request is shown in full, with its line breaks. "allow" is ignored for 1 second after the question changes | So that a command nobody has seen is never allowed |
| K-26 | 2026-12-27 | Agents and checks see the whole environment of the user's shell | When the app was opened from Finder, `JAVA_HOME`, the proxy and keys were missing |
| K-27 | 2026-12-27 | A launch that does not report for 60 seconds moves to your turn as `no_signal` | An agent waiting at the question whether to trust the folder was silently holding a slot |
| K-28 | 2026-12-27 | The starting branch is chosen in the plan with `settings.base`; the main branch if omitted | In a project whose work sits on another branch, agents landed on empty or old code |
| K-29 | 2026-12-27 | Sessions that kule did not open are also tracked by name and status; they are still answered in their own window. A session linked to a task by hand stays in the list and can be unlinked (partly superseded, see K-32 and K-33) | The user wants to see all sessions in one place; the folder path did not say which one was which |
| K-30 | 2026-12-27 | The session list is matched with Claude's own: open ones from `claude agents --json`, idle ones from the records of the desktop app | Hooks do not report an idle session; the user expects the same list in kule as in Claude. The record format is undocumented, so if it cannot be read it is silently skipped |
| K-31 | 2026-12-27 | Sessions that kule did not open become cards in the task plan pane; when one is selected, its details are read from Claude's record (superseded, see K-32) | The user wants to see all of their work on the board. They do not count as plan tasks: they have no order, dependencies or checks, and kule cannot start or stop them |
| K-32 | 2026-12-27 | Sessions were separated from the plan board: the `in progress` and `old sessions` panes. Linking a session to a task by hand was removed (replaces these parts of K-29 and K-31) | 17 sessions could not be managed on the same board as the plan tasks, and messages of linked sessions got mixed into the tasks. A session opened inside a worktree is still linked to its task automatically |
| K-33 | 2026-12-27 | Permission requests of sessions outside the plan are also answered from kule (replaces this part of K-29). Automatic approval per project: `ask` (default), `safe`, `all`; each one is recorded. When a permission request arrives, the window comes to the front but does not take the keyboard | Hunting for permission requests across sessions is the very problem kule should solve. If it took the keyboard, an enter meant for another app could allow a request. The rule belongs to the user: it has no command in `kulectl`, so that an agent cannot change it |
| K-34 | 2026-12-27 | The outcome of a stopped session (asks you, on hold, done) is read from its own record by rules, and a notification is sent | `Stop` looks the same for all of them, and the user could not tell the difference by looking. Asking a model would cost money and send the record outside; because a rule can be wrong, the sentence it was read from is shown |
| K-35 | 2026-12-27 | Two sizes instead of a single one (14px): 13px, and 12px for descriptions; the selected task id goes from 40 to 20px, buttons from 40 to 30px. The font family stays the same. A session that is waiting for you is not repeated under in progress | In real use the screen felt oversized and cluttered: lines of the same size could not be told apart, and the same session appeared twice |
| K-36 | 2026-12-27 | The main window is two screens: sessions (default) and the task plan. Sessions are listed even without a plan | The user uses kule to follow their own Claude sessions, and parts of the plan filled the screen. The plan was not removed: when it is started, its screen comes to the front again |
| K-37 | 2026-12-27 | kule speaks English and Turkish; documents, plans and tasks are in English. The Go side has its own table (`internal/i18n`) with the English text as the key, and the choice is stored in `config.yaml` (replaces K-16 and V-08) | The project is shared on GitHub. A notification or an error in another language than the window would be confusing, so both sides follow one setting |
| K-38 | 2026-12-27 | A plan can be written in the window: the user describes the work, Claude splits it into tasks, and nothing is written or started before the user approves them (replaces "you write the prompts" in `docs/01`) | The user asked for it; writing `kule.yaml` by hand kept the plan out of reach. Claude runs once, read only and without hooks, plugins or MCP servers. New tasks go to the end of the open plan with ids that were never used, because a task takes its state from its id. Approving the proposal approves its check commands too, since they are shown in it |
| K-39 | 2026-12-27 | A Codex conversation can be the manager of the user's own sessions: it hears how each turn ended and says what the sessions do next. `kulectl hook claude --listen` waits next to an idle session and exits with 2 to wake it up, the only exception to "a hook always exits with 0" | The user ran the sessions with a chat on chatgpt.com and carried the messages by hand. That chat cannot be used from a program: there is no interface for it and OpenAI's terms do not allow driving the web page. Codex is on the same account and can be asked from the command line. The listener runs in the background, so it cannot hold the agent up. Messages wait for the user's approval by default, and after 5 automatic ones in a row the next waits too, so two agents cannot keep each other busy forever |
| K-40 | 2026-12-27 | The manager can also be a chat on chatgpt.com, with the user carrying question and answer by copy and paste. A new Codex manager needs no text from the user | The user's manager lives in such a chat, and it is not in the Codex list. A custom connector for ChatGPT was considered: it needs an address of this computer that is reachable from the internet, and the chat would still have to be woken up by hand |
| K-41 | 2026-12-27 | When the manager's conversation is open in the ChatGPT app, kule goes on in a copy of it | Codex lets one program write at a time, and the app keeps a chat the user has opened. Queueing a message into the open chat (`codex queue`) would run it with the app's own permissions instead of read only, and without the answer format |
| K-42 | 2026-12-27 | A session that is opened again takes its waiting messages by itself: the listening hook also runs on `SessionStart`, and `send` opens the session in the Claude app if it does not listen | The Claude app closes sessions that are left alone, so the user had to copy and paste again and again. Running `claude --resume` in the background was not chosen: two processes would write to one session, and it would lack the app's connections and permissions |
| K-43 | 2026-12-28 | What is decided is kept in a log: the manager's answer has a list of decisions with their reason, the user can add their own, and the ones that hold go to the manager with every question. A decision is changed or taken back, never deleted | A long conversation is summarized by Codex and a new manager starts without one, so decisions and their reasons were lost |
| K-44 | 2026-12-28 | A project can have a work sheet, an Excel file with what is done and what is left. The manager gets its open rows with every question, and in full what changed since its last answer. kule writes only into a file it has made itself; one the user or the sessions made is only read. This adds the library `excelize` (pure Go, BSD license) | The manager decided from the last reports alone. The file, not the database, holds the work, because the user and later sessions have to read and change it without kule. Writing into a file that sessions also write to would lose somebody's changes |

## Defaults (if you want to change one, say so before coding)

These were written into the documents without being discussed.

| No | Default | Alternative | Tasks affected |
|---|---|---|---|
| V-01 | Sessions live inside **tmux** | A terminal inside the app (xterm.js + pty); better integrated but far more work | 5a, 5b, 6c |
| V-02 | The first version is **macOS only** | Windows would need a ConPTY layer instead of tmux | 5a, 7c |
| V-03 | The interface is **React + TypeScript** | Svelte (smaller bundle) | phase 2 |
| V-04 | Every task runs in its own **git worktree** | A single working directory; parallel agents overwrite each other's files | 5a |
| V-05 | Claude Code hooks are **local to the project**, Codex hooks are **at user level** | Both at user level | 3d |
| V-06 | The data directory is `~/.kule/` | `~/Library/Application Support/kule` | 1b |
| V-07 | The collector port is **4317** | A random port + writing it to a file | 3a |
| V-08 | The interface language is **Turkish**, with the text in a separate file (superseded, see K-37) | English from day one | 2a |
| V-09 | The app is called **kule** | | everywhere |

## Open questions

1. ~~What does the terminal show while the permission bridge is waiting?~~ Measured (K-21, `docs/05` section 5).
2. **The base of a task with more than one dependency.** Which branch should the worktree of a task with `needs: [2a, 1a]` be opened from? For now the first one; the user merges the others. Automatic merging carries a risk of conflicts.
3. **When does the branch of a finished task reach the main branch?** Kule does not merge. Since `1b` is branched off the branch of `1a`, the chain is consistent in itself; but with a dependency between phases, if the user forgets to merge, the task with `needs` starts from an old base.
4. **Plan editing screen.** It has no design. In version 1 `kule.yaml` is written by hand. 7d does not start until the screen is designed.
5. **Agent-based view.** Is a second view wanted that shows the board as "row = agent"? The data model is ready for it (the `agents` field); it is interface work only.
6. **Distribution.** Signing and notarization, automatic updates. No decision is needed until version 2 works.
   - Today `task dist` produces a `.dmg` with a temporary (ad-hoc) signature. Whoever downloads it sees a Gatekeeper warning on first launch and has to choose *System Settings > Privacy & Security > Open Anyway*.
   - Needed for distribution without a warning: an Apple Developer Program membership; a `Developer ID Application` certificate; signing with `codesign --options runtime --timestamp`, first `kulectl`, then `kule`, then the bundle (without `--deep`); submitting the `.dmg` with `xcrun notarytool submit --wait`, and `xcrun stapler staple`.
   - The WebView and launching agents are not expected to need extra entitlements under the hardened runtime, but this has not been tried.
   - The notification permission and Codex's hook trust depend on the bundle id and the command path, not on the signature; whether they are asked for again once a signature is added should be checked.
7. **Cost and quota.** Parallel agents use up a subscription quota quickly. Can kule show quota information? Whether the hook payloads contain it has not been researched.
