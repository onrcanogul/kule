# Phase 0 · skeleton

Goal: an empty application that compiles, and the shared types everyone will build on.

### 0a · Repository and Wails skeleton
- **Status:** done
- **Depends on:** none
- **Branch:** `task/0a-skeleton`
- **Read:** `docs/02-architecture.md` (technology choices, directory structure, two binaries), `CLAUDE.md`
- **Do:**
  - Check the current stable version of Wails v3, install it, and create the project from the React + TypeScript template. Pin the version in `go.mod`.
  - Set up the directory structure as in `docs/02`: `cmd/kule`, `cmd/kulectl`, empty packages under `internal/` (each with a `doc.go` holding the package comment), `frontend/`, `testdata/`.
  - `cmd/kulectl`: subcommand skeleton (`hook`, `run`, `status`, `plan validate`, `install-hooks`, `task done`); for now each prints "not available yet" and exits with 0. `--version` works.
  - Add the dependencies later tasks will need now: `modernc.org/sqlite`, `gopkg.in/yaml.v3`; for tests in the interface, `vitest` and `@testing-library/react`.
  - `Taskfile.yml`: `dev`, `build`, `test`, `lint`.
  - `.gitignore`: build output, `node_modules`, `.kule/`.
  - Put the JetBrains Mono woff2 files (400, 500, 700) under `frontend/public/fonts/`, together with the license file.
  - When the window opens, show an empty page in the `--bg` color with the word "kule" in the middle.
- **Acceptance:**
  - `task dev` opens the window.
  - `go build ./...` passes without warnings; `kulectl --version` prints the version.
  - No package under `internal/` (except `internal/app`) imports Wails; a test or lint rule enforces this.
  - The "Commands" section in `CLAUDE.md` matches the actual commands.
- **Verify:** `go build ./... && go vet ./... && go test ./... && (cd frontend && npm run build)`
- **Note:** Wails v3.2.0. The minimum is macOS 13 because of Go 1.27. A bare `go build ./...` prints a linker warning because of Wails' own `-mmacosx-version-min=10.13` flag; the `task` commands silence it with `CGO_LDFLAGS`. JetBrains Mono v2.304.

### 0b · Shared contract and sample data
- **Status:** done
- **Depends on:** 0a
- **Branch:** `task/0b-contract`
- **Read:** `docs/03-data-model.md` (section 3), `docs/04-state-machine.md` (states), `design/README.md`, `design/source/main-window.dc.html` (the script block at the end)
- **Do:**
  - `internal/snapshot`: `PlanSnapshot` and its nested types, with `json` tags. `TaskStatus` and `ActionId` constants.
  - `frontend/src/types/snapshot.ts`: the TypeScript counterpart of the same types.
  - `testdata/snapshot.json`: the sample data from the design (shop-api, 4 phases, 9 tasks; 1a and 2a done, 1b your review, 2b needs permission, 3a working, 4a check failed, 1c/2c/3b up next).
  - Go test: `snapshot.json` is read, decoded into the type and written back; an unknown field fails the test (`DisallowUnknownFields`).
  - Interface test: the same file fits the TypeScript type (a simple shape check at runtime is enough).
- **Acceptance:**
  - Field names in the Go and TypeScript types are identical.
  - The sample data is enough to produce every text in the screenshot: the "your turn" sentences, the button actions, the "starts after 1b" line.
- **Verify:** `go test ./internal/snapshot/... && (cd frontend && npm test -- --run snapshot)`
- **Note:** Fields that later tasks need were added to the contract up front (`problem`, `projects`, `unmatchedSessions`, `environment`, `attention.kind`); see K-09, K-10.
