# Phase 7 · release

Goal: making it something other people can install and use. 7a and 7c can also ship with version 1.

### 7a · Adding projects
- **Status:** done
- **Depends on:** 2d, 1a
- **Branch:** `task/7a-projects`
- **Read:** `docs/06-interface.md` (top row, edge cases), `docs/03-data-model.md` (section 1)
- **Do:**
  - `add a project`: a folder picker. If the chosen folder is not a git repository, explain and do not add it.
  - If there is no `kule.yaml`: offer to create a commented example file with two phases.
  - The project name in the top row opens a menu: the list of projects, `add a project`, `remove {name}` (only from the list; does not touch files).
  - The last open project is remembered. The temporary reading of `config.yaml` from 2d is removed.
  - When someone else's repository is added for the first time, show the `verify` commands and ask for approval before running them (security notes in `docs/02`).
- **Acceptance:**
  - Switching between two projects keeps the plan state of each.
  - If the project folder was moved or deleted, a clear error and a `remove from the list` option.
- **Verify:** `go test ./internal/... && (cd frontend && npm test -- --run && npm run build)`
- **Note:** Approval is stored per plan, with a hash of the commands; if a command changes, it is asked again. In a plan without approval, not only the checks but also starting tasks is blocked, because the task texts come from the same file. The folder picker window was not tried by hand (it is a system window).

### 7b · First-time setup
- **Status:** done
- **Depends on:** 3d, 7a
- **Branch:** `task/7b-onboarding`
- **Read:** `docs/05-agent-integration.md` (settings files, Codex trust step), `docs/06-interface.md` (edge cases: hooks not installed)
- **Do:**
  - Hook status check: for each agent, "is it installed" (does the settings file have a kule entry) and "does it work" (has an event arrived in the last 24 hours).
  - Connection flow: the `connect` button runs the `install-hooks` logic and shows what changed (file path, backup path).
  - An extra step for Codex: the instruction `open codex, type /hooks and trust the hooks of kule`, and a `waiting` indicator until the first event arrives.
  - Checks whether the `kulectl` binary is on `PATH`; if it is not, the hook command is written with its full path.
  - tmux check (for version 2 features): if it is missing, suggest `brew install tmux`; its absence does not block version 1 features.
  - There is no design for this screen: build it as a plain vertical list of steps, following the token and pane rules in `docs/06`.
- **Acceptance:**
  - On a clean user account (with no agent settings files) the flow completes without errors.
  - The user's existing hooks are not broken; `disconnect` returns to the state before the installation.
- **Verify:** `go test ./... && (cd frontend && npm test -- --run && npm run build)`
- **Note:** Connect and disconnect were tried from the window in a clean home directory (with no agent settings files); the files returned to their state before the installation. The `hook` field is under `environment.hooks` instead of `agents`: the status of both agents is needed even without a plan. Codex's /hooks trust step belongs to the user; it was confirmed earlier in an isolated CODEX_HOME.

### 7c · Packaging
- **Status:** done
- **Depends on:** 4a
- **Branch:** `task/7c-packaging`
- **Read:** Wails v3 packaging documentation, `docs/07-decisions.md` (V-02, open question 6)
- **Do:**
  - Application icon and menu bar template icon. Direction: plain, in line with `docs/06`; a single mark in the `--accent` color.
  - `task build` produces a universal (arm64 + amd64) `.app`; `kulectl` goes inside the bundle.
  - On first launch, offer to create a link to `kulectl` under `/usr/local/bin` or `~/.local/bin`.
  - The version number comes from a single place (git tag → build flag); `kule` and `kulectl --version` print the same value.
  - `task dist`: a `.dmg` or `.zip`.
  - Signing and notarization are outside this task; write down what they need under open question 6 in `docs/07`.
- **Acceptance:**
  - The resulting `.app` opens on a machine without build tools (nothing is loaded from the network, fonts included).
  - `kulectl` runs from inside the bundle.
- **Verify:** `task build && task dist`
- **Note:** The application opened from the `.dmg` ran with an empty environment (PATH=/usr/bin:/bin); it links to no libraries outside the system, and the fonts are in the bundle. It was not tried on a separate machine without build tools. There is no git tag yet, so the version shows as `0.0.0-<commit>`; `git tag v0.1.0` is enough.

### 7d · Plan editing screen
- **Status:** pending (waiting for the design)
- **Depends on:** 7a
- **Branch:** `task/7d-plan-editor`
- **Read:** `docs/07-decisions.md` (open question 4)
- **Do:**
  - **This task does not start before the design is ready.** Fill in this section once the design has been added under `design/`.
  - Expected scope: adding/deleting/reordering phases and tasks, editing the task title, prompt, agent and check command, choosing dependencies; changes are written to the `kule.yaml` file with its comments preserved.
- **Acceptance:** to be written together with the design.
- **Verify:** to be written together with the design.
- **Note:**
