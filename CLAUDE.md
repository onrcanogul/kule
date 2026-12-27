# kule: project rules for Claude Code

This repository is a desktop app that runs several coding agents in parallel, following a plan. What the product is: `docs/01-product.md`. How it is built: `docs/02-architecture.md`. Read the document that covers your work before writing code. If you have to do something that contradicts a document, update the document first and write down why in `docs/07-decisions.md`.

## Technology

- **Desktop shell:** Wails v3 (Go backend + system WebView). The version is pinned in `go.mod`.
- **Backend:** Go. `modernc.org/sqlite` for SQLite (no CGO), `gopkg.in/yaml.v3` for YAML.
- **Interface:** React + TypeScript + Vite. Styles are plain CSS with the tokens in `docs/06-interface.md`. No UI library, no Tailwind, no icon package.
- **Target platform:** macOS only in the first version.

If you are not sure how a library or a CLI (Wails, Claude Code, Codex, tmux) behaves, do not write from memory; look at its current documentation. Hook formats are in `docs/05-agent-integration.md`, with links to the sources.

## Language

- Code, identifiers, comments, commit messages, documents (`docs/`, `tasks/`) and tests are in English.
- What the user reads exists in English and Turkish, in lowercase. A new text goes into both languages in the same commit:
  - **window:** `frontend/src/i18n/en.ts` and `tr.ts`, never inside a component;
  - **Go side** (notifications, menu, errors, `kulectl`, prompts): `i18n.T("…")` or `i18n.Err("…")` with the English text, and its translation in `internal/i18n/tr.go`.
- Log messages are not translated.

## How a task is done

Tasks are in `tasks/phase-*.md`, with ids like `0a` and `1b`. When you are given a task id:

1. Check that the tasks in its **Depends on** line are `Status: done`. If not, stop and say so.
2. Read the document sections in the **Read** line.
3. Open a branch with the name in the **Branch** line (`task/<id>-<short-name>`).
4. Do only what the task covers. Do not start on another task; write problems you notice outside its scope in the **Note** line of the task file.
5. Run the **Verify** command. The task is not done until it passes.
6. Update the `Status:` line of the task (`pending` → `in-progress` → `done`) and commit.

When the task is done, give a short summary: what was done, what was verified, what is still open.

## Code rules

- **Layer boundary:** packages under `internal/` do not import Wails. The only place that touches Wails is `internal/app`, so the core can be tested without an interface.
- **The state machine is a pure function:** no file, network or clock access in `internal/state`. Time comes in as a parameter.
- **Events are written first:** when a hook event arrives, it is added to the `events` table in its raw form and only then interpreted. The event table is only ever added to, never updated.
- **Agent differences stay in the adapter:** everything specific to Claude Code or Codex is in `internal/agents/<name>`. Other packages see normalized events.
- **Do not swallow errors:** an error is either returned or logged with its context. The hook path is the exception: the hook command must never block the agent and never exit with a code other than zero, except to wake an idle session in `--listen` mode (see `docs/05`).
- **Tests:** every `internal/` package has table-driven tests. A task that touches the state machine or the plan validator is not done without tests.
- **Interface contract:** the only data shape between the backend and the interface is `PlanSnapshot` (`docs/03`). If you change the Go type, update the TypeScript type and `testdata/snapshot.json` in the same commit.

## Interface rules

- The design is `design/main-window.png` and `design/menu-bar.png`. Color, spacing and type values are in `docs/06-interface.md`; when in doubt, look at the inline styles in `design/source/*.dc.html`.
- One typeface (JetBrains Mono) and two sizes: 13px, and 12px for descriptions (`--fs`, `--fs-small`). Hierarchy comes from these, color and weight. No gradients, shadows, glass effects or emoji.
- A status is always shown with shape, color and text together; never rely on color alone.
- Everything clickable is a real `<button>` or `<a>` and can be reached with the keyboard.
- Font files are bundled with the app; nothing is loaded from the network at run time.

## Commands

Needed: Go 1.26+, Node 20.19+, `task` (`brew install go-task`), `wails3` (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`, on the `PATH`). Update this section if that changes.

```sh
task dev              # open the app in development mode
task build            # build bin/kule.app (arm64 + amd64)
task dist             # build bin/kule-<version>.dmg (the version comes from the git tag: vX.Y.Z)
task icons            # redraw the icons from build/icon/draw.swift
task test             # all tests
task lint             # gofmt, vet, the Wails import boundary
go test ./...         # backend tests
go test -tags integration ./internal/runner   # with the real git and tmux
cd frontend && npm test       # interface tests
cd frontend && npm run build  # type check + build
sh tasks/status.sh    # summary of the task statuses
```
