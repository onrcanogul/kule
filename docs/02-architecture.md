# 02 · Architecture

## Overview

```mermaid
flowchart TD
    subgraph agents[Agent sessions]
        CC[Claude Code]
        CX[Codex]
    end
    HOOK[kulectl hook]
    subgraph app[kule app]
        COL[collector<br/>127.0.0.1 HTTP]
        ADP[agents adapters]
        SM[state machine]
        RUN[runner<br/>scheduler]
        DB[(SQLite)]
        SNAP[snapshot]
        UI[interface<br/>main window + menu bar]
    end
    SPOOL[(spool/events.jsonl)]

    CC -- hook event --> HOOK
    CX -- hook event --> HOOK
    HOOK -- POST --> COL
    HOOK -. if the app is closed .-> SPOOL
    SPOOL -. at startup .-> COL
    COL --> ADP --> SM --> DB
    DB --> SNAP --> UI
    UI -- action --> RUN
    SM -- task done --> RUN
    RUN -- start worktree + session --> CC
    RUN -- start worktree + session --> CX
```

The flow is one-way: an event arrives, is written down raw, is normalized, goes through the state machine, the result is stored in the database, and a new snapshot is sent to the interface.

## Two binaries

| Binary | What it does |
|---|---|
| `kule` | The Wails app: window, menu bar, collector, runner. Long-lived. |
| `kulectl` | A small CLI. This is what the hooks call; it also has the subcommands `run`, `status`, `plan validate`, `install-hooks` and `task done`. Short-lived, starts fast. |

Both are built from the same Go module and share the `internal/` packages. `kulectl` does not depend on Wails.

The reason `kulectl` is separate: the hook command runs on every tool call, so it has to start and exit within milliseconds and must also work while the app is closed.

## Components

### collector (`internal/collector`)

- An HTTP server on `127.0.0.1:4317`. It binds to loopback only.
- Every request must carry the token from `~/.kule/token` in the `Authorization: Bearer` header. The token is generated on first launch, with file mode `0600`.
- Endpoints:
  - `POST /v1/events/{agent}`: raw hook payload. Headers: `X-Kule-Task` (the task id, if there is one), `X-Kule-Plan`.
  - `POST /v1/permission/{agent}`: permission request. It stays open until the user decides or the time runs out (see `docs/05`).
  - `POST /v1/listen/{agent}`: an idle session waits here for a message from the manager (see `docs/05`). It is not an event and is not stored.
  - `POST /v1/tasks/{id}/done`: the agent's "I'm done" report (`kulectl task done`).
  - `GET /v1/health`
- Every incoming event is first written raw to the `events` table, then handed to the adapter.

### agents adapters (`internal/agents/claude`, `internal/agents/codex`)

Each adapter does three things: it translates the agent-specific hook payload into the shared `state.Event` type, provides the command that opens a session, and generates the hooks to be written to the settings file. The shared interface is `Adapter` in `internal/agents/agents.go`; the part of the hook JSON that is the same for both agents is in `internal/agents/hookjson`.

### state machine (`internal/state`)

A pure function: `Reduce(task TaskState, ev Event, now time.Time) (TaskState, []Effect)`.

An `Effect` is the description of a side effect (send a notification, run the check, unblock the dependents). The machine does not perform the side effect, the caller does. Details in `docs/04`.

### store (`internal/store`)

SQLite. The file is `~/.kule/kule.db`. The schema and migrations are in `docs/03`. WAL mode is on; `kule` and `kulectl status` can read the same file.

### plan (`internal/plan`)

Reads `kule.yaml`, validates it and builds the dependency graph. Reports cycles, missing references and duplicate ids with line numbers.

### runner (`internal/runner`)

Version 2. Scheduler and session manager:

- Finds the ready tasks and starts them within the `max_parallel` limit.
- For each task, opens a git worktree (`<project>/.kule/worktrees/<task>`), starts a tmux session and runs the agent inside it.
- Runs the check command and keeps its output.

### work sheet (`internal/worksheet`)

Reads the tables of an Excel file that have an id and a status column, in English or Turkish, and keeps the file kule makes itself (K-44). It finds a row by its id, or by its title for a new one, and leaves every other cell alone. A write goes to a new file that then takes the place of the old one; it is put off while Excel has the file open or when the file changed meanwhile. The engine tries again every 15 seconds.

### snapshot (`internal/snapshot`)

Produces from the database the single data shape the interface needs: `PlanSnapshot`. The interface queries nothing else.

### engine (`internal/engine`)

Everything outside the window: the open project, watching `kule.yaml`, the event pipeline, carrying out effects, actions, publishing the snapshot. It does not depend on Wails; the end-to-end tests are here.

### app (`internal/app`)

The only package that touches Wails. It is a thin layer on top of `engine`: it binds the services, sets up the window and the menu bar, sends the `snapshot:changed` event to the interface when the snapshot changes, and passes actions from the interface to `engine`. With `go build -tags server` the same app can be opened in a browser; this is how the interface is tried out.

## Technology choices

| Topic | Choice | Why |
|---|---|---|
| Desktop | Wails v3 | A single binary with a Go backend; supports the menu bar and attaching a window to its icon |
| Interface | React + TypeScript + Vite | The Wails template is ready, and agents make the fewest mistakes in this stack |
| Styling | Plain CSS + CSS variables | The design will be applied exactly; an abstraction layer is unnecessary |
| Database | SQLite, `modernc.org/sqlite` | Needs no CGO, so the build stays simple |
| Session | tmux | The agent's interactive terminal stays alive, survives the app being closed, and "go to terminal" is a single command |
| Isolation | git worktree | Parallel agents do not overwrite the same files |
| Task runner | Taskfile | Wails v3's own build system uses it |

The pinned version is Wails v3.2.0 (`go.mod`); install it with `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`. `wails3` is only needed for `task dev`. Go 1.27 requires at least macOS 13, so macOS 13 is the app's minimum as well. Source: https://github.com/wailsapp/wails/releases

## Directory layout

```
kule/
├── cmd/
│   ├── kule/            # Wails app entry point
│   └── kulectl/         # CLI entry point
├── internal/
│   ├── agents/          # adapter interface and registry
│   │   ├── hookjson/    # hook JSON shared by both agents
│   │   ├── claude/
│   │   └── codex/
│   ├── app/             # Wails bindings (the only package that imports Wails)
│   ├── collector/
│   ├── engine/          # project, event pipeline, effects, actions
│   ├── spool/           # events that pile up while the app is closed
│   ├── config/          # ~/.kule paths and config.yaml
│   ├── i18n/            # texts outside the window, English and Turkish
│   ├── plan/
│   ├── runner/
│   ├── snapshot/
│   ├── state/
│   ├── store/
│   ├── version/         # version set by a build flag
│   └── worksheet/       # the Excel file with the work of a project
├── frontend/
│   ├── embed.go         # embeds the dist/ folder into the binary
│   ├── src/
│   │   ├── components/  # Pane, Marker, TaskCard, ...
│   │   ├── screens/     # MainWindow, MenuBarWindow
│   │   ├── i18n/        # en.ts, tr.ts: every text of the window
│   │   ├── styles/tokens.css
│   │   ├── types/snapshot.ts
│   │   └── store.ts
│   └── public/fonts/    # JetBrains Mono woff2
├── testdata/
│   ├── snapshot.json    # sample data from the design
│   ├── hooks/claude/    # samples of real hook payloads
│   └── hooks/codex/
├── docs/  design/  tasks/
├── Taskfile.yml
└── CLAUDE.md
```

## Local files

```
~/.kule/
├── config.yaml          # language, port, notification settings
├── kule.db              # SQLite
├── token                # collector token (0600)
├── spool/events.jsonl   # events that pile up while the app is closed
└── logs/
<project>/
├── kule.yaml            # the plan (committed to the repository)
└── .kule/               # ignored through .git/info/exclude
    ├── worktrees/<task>/
    └── verify/<task>-<time>.log
```

## Security notes

- The manager (K-39) sends the last message of the sessions, their names and the user's notes to OpenAI through the user's own Codex. With a work sheet, its rows go there too, and so do the decisions. Nothing is sent before a manager is connected; the window says so in that form. Its messages reach a session as instructions, so they wait for the user's approval by default.
- The collector listens on loopback only and requires a token; a page in the browser or another local process must not be able to inject events.
- Hook payloads contain prompts and commands; the database and the logs stay in the user's home directory with `0600` / `0700` permissions.
- Kule makes a backup before it changes an agent's settings file, and removes only the entries it added itself.
- The `verify` command in the plan file runs in a shell. The plan file may have come from someone else's repository: the commands are shown in the window, and until the user approves them no task of that plan starts and no check runs. If one of the commands changes (after a `git pull`, for example), approval is asked for again; the approval is kept in `plans.trusted_hash`.
