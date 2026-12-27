# Phase 2 · interface

Goal: an exact implementation of the design. 2a–2c are done without a backend, using `testdata/snapshot.json`, and run in parallel with the core phase.

Compare with the screenshot in every task: `design/main-window.png`. If you are not sure about a size or a color, look at the inline style in `design/source/main-window.dc.html`.

### 2a · Tokens and basic components
- **Status:** done
- **Depends on:** 0b
- **Branch:** `task/2a-primitives`
- **Read:** `docs/06-interface.md` (direction, tokens, showing status, pane)
- **Do:**
  - `frontend/src/styles/tokens.css` and base styles: `@font-face` (local files), body, focus ring, `kbd`.
  - Components: `Pane` (title on the border, optional title on the right), `Marker` (status → shape/color, blinking), `StatusText`, `Button` (primary / secondary / quiet; shortcut hint on the right), `Kbd`, `Switch`, `Stepper`, `ProgressBar`, `Segments`.
  - `frontend/src/i18n/tr.ts`: key structure and the `t()` helper; the status texts live here.
  - A gallery page at `/#/gallery` that shows all components and all states side by side.
- **Acceptance:**
  - `Marker` draws all ten states as in the table in `docs/06`; the square/circle rule is right.
  - No blinking under `prefers-reduced-motion`.
  - No hard-coded colors in components, only tokens.
  - Every button can be focused with the keyboard and its focus ring is visible.
- **Verify:** `cd frontend && npm test -- --run && npm run build`
- **Note:** `Button` has four variants: `primary`, `plain`, `outline` (the "your turn" row), `quiet`.

### 2b · Main window with sample data
- **Status:** done
- **Depends on:** 2a
- **Branch:** `task/2b-main-static`
- **Read:** `docs/06-interface.md` (main window, bottom bar, narrow windows)
- **Do:**
  - `screens/MainWindow`: five regions. The data comes from `testdata/snapshot.json`.
  - Components: `TopBar`, `PlanPane`, `AttentionPane` + `AttentionRow`, `BoardPane` + `PhaseRow` + `TaskCard` + connector line, `AgentsPane`, `TaskDetailPane`, `StatusBar`.
  - The number of columns is computed from the longest phase; if a phase is longer than 3, the pane scrolls horizontally.
  - No interaction in this task: the selected task is fixed (`2b`), buttons can be clicked but do nothing.
- **Acceptance:**
  - In a 1360×1020 window, placed side by side with the screenshot, the layout, colors and texts are the same.
  - At widths of 1100px and 760px the rules for narrow windows in `docs/06` work; no text overflows or is cut off (except for the `…` in titles).
  - Every kind of card (normal, selected, dashed) and every kind of connector (solid, dashed) is drawn correctly.
- **Verify:** `cd frontend && npm test -- --run && npm run build`
- **Note:** The main window was compared with `design/main-window.png` in a browser at widths of 1360, 1100 and 760. Differences: the "your turn" list starts with the oldest (K-09), and the permission task has an `ask in the terminal` button. At 1100px the card columns do not go below 202px and the pane scrolls horizontally; otherwise the status text was cut off. Written together with 2c.

### 2c · Interaction and keyboard
- **Status:** done
- **Depends on:** 2b
- **Branch:** `task/2c-interaction`
- **Read:** `docs/06-interface.md` (keyboard, button table of the selected task pane, edge cases)
- **Do:**
  - `store.ts`: a single source of state for the snapshot and the id of the selected task. For now actions go to an `actions` interface; its fake implementation writes to the console.
  - Selection: clicking a card, a "your turn" row or a row in the agents pane selects the same task; all three show the selected state.
  - Keyboard: all shortcuts in the table in `docs/06`. Disabled while an input has focus.
  - Search: filters by id, title, agent and branch; cards that do not match fade.
  - The plan controls (stepper, switch, pause) work on local state.
  - A confirmation row for `start now` on a `blocked` task.
  - Screens for the edge cases: no project, plan with errors, plan not started, all done. Add them to the gallery.
  - A shortcut list that opens with `?`.
- **Acceptance:**
  - Every task can be reached and its primary action triggered without a mouse.
  - When the selected task changes, the buttons in the right-hand pane change according to the table in `docs/06` (a test for every state).
  - The selection is kept when the snapshot is refreshed; if the selected task was deleted from the plan, it moves to the first "your turn" task.
- **Verify:** `cd frontend && npm test -- --run && npm run build`
- **Note:** The interaction code is in the same commit as 2b, its tests are here. The pause button is hidden on a finished plan. Focus on the search field or on a button swallows the shortcuts; space presses the focused button.

### 2d · Live data
- **Status:** done
- **Depends on:** 2c, 1d
- **Branch:** `task/2d-live-data`
- **Read:** `docs/03-data-model.md` (section 3, methods exposed to the interface), `docs/02-architecture.md` (app package)
- **Do:**
  - `internal/app`: the Wails service. `GetSnapshot`, `Act`, `SetMaxParallel`, `SetAutoAdvance`, `SetRunState`, `GetTaskEvents`. In this task `Act` returns a "not available yet" error for everything except `markDone` and `runVerify`; the settings methods write to the database.
  - A `snapshot:changed` event is emitted when the snapshot changes. Add a simple subscriber mechanism to the store for change notifications.
  - Wails bindings replace the fake `actions` in the interface; sample data stays only in the gallery and the tests.
  - The last open project is loaded when the application starts; if there is none, the "no project" screen. For now the project path is read from `~/.kule/config.yaml` (the screen for adding a project comes in 7a).
  - Showing errors: a failed action appears as a one-line error in the bottom bar and disappears after 6 s.
- **Acceptance:**
  - When an event is added to the store from within the application, `snapshot:changed` reaches the interface (integration test). The real hook flow is tested in 3f.
  - The same state is shown after the application is closed and reopened.
  - The interface receives no data shape other than `PlanSnapshot` from the backend (except for `GetTaskEvents`).
- **Verify:** `go test ./internal/app/... && (cd frontend && npm test -- --run && npm run build) && task build`
- **Note:** The temporary project path in `config.yaml` was not written; adding a project (folder picker and database) was done here directly, its menu is in 7a. Bindings are not generated, the interface calls the methods by name. Tried in a browser with a `-tags server` build: settings persist, a failed action shows up in the bottom bar.
