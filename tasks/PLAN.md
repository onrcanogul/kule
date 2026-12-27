# Task plan

32 tasks, 8 phases. Each task is small enough to finish in a single agent session and has its own verification command.

## Phases

| Phase | File | Tasks | Version |
|---|---|---|---|
| 0 · skeleton | `phase-0-skeleton.md` | 0a, 0b | 1 |
| 1 · core | `phase-1-core.md` | 1a, 1b, 1c, 1d | 1 |
| 2 · interface | `phase-2-interface.md` | 2a, 2b, 2c, 2d | 1 |
| 3 · collector and hooks | `phase-3-collector.md` | 3a, 3b, 3c, 3d, 3e, 3f | 1 |
| 4 · menu bar and notifications | `phase-4-menu-bar.md` | 4a, 4b, 4c | 1 |
| 5 · runner | `phase-5-runner.md` | 5a, 5b, 5c, 5d, 5e | 2 |
| 6 · permissions and actions | `phase-6-permissions.md` | 6a, 6b, 6c, 6d | 2 |
| 7 · release | `phase-7-release.md` | 7a, 7b, 7c, 7d | later |

**Version 1 = phases 0–4:** you start the agents (`kulectl run 1b`), kule watches and notifies.
**Version 2 = phases 5–6:** kule runs the plan itself.

## Dependency map

```mermaid
flowchart LR
    0a --> 0b
    0b --> 1a & 1b & 1c & 2a
    1a & 1b & 1c --> 1d
    2a --> 2b --> 2c
    2c & 1d --> 2d
    1b --> 3a
    1c --> 3b & 3c
    3a --> 3d
    3a & 3b & 3c & 1d --> 3e
    3d & 3e & 2d --> 3f
    2d --> 4a
    3e --> 4b
    3e & 4a --> 4c
    1b --> 5a
    5a & 3b & 3c --> 5b
    1d --> 5c
    5b & 5c & 3e --> 5d
    5d & 2d --> 5e
    3e & 3d --> 6a --> 6b
    5d --> 6c
    6a & 6c --> 6d
    2d & 1a --> 7a
    3d & 7a --> 7b
    4a --> 7c
    7a --> 7d
```

Tasks within a phase are not sequential by default; this map is what counts. The **Depends on** line of each task carries the same information.

## Working in parallel

Tasks in the same wave can be given to different agents at the same time.

| Wave | Tasks | Note |
|---|---|---|
| 1 | 0a | On its own. Add every dependency to `go.mod` and `package.json` here, so that later tasks do not conflict in these files. |
| 2 | 0b | On its own. The contract types are common ground for everyone. |
| 3 | 1a · 1b · 1c · 2a | Four separate packages, no conflicts. |
| 4 | 1d · 2b · 3a · 3b · 3c · 5a | 3b and 3c mirror each other; give them to two agents. |
| 5 | 2c · 3d · 5c | |
| 6 | 2d · 3e · 5b | 2d and 3e both touch `internal/app`: merge them one after the other. |
| 7 | 3f · 4a · 4b · 5d · 7a | **Version 1 works once 3f is done.** |
| 8 | 4c · 5e · 6a · 6c · 7b · 7c | |
| 9 | 6b · 6d · 7d | **Version 2 works once 6d is done.** |

Suggested number of agents: three for waves 3–6, two after that.

### Points of conflict

| File | Who touches it | Precaution |
|---|---|---|
| `go.mod`, `package.json` | everyone | All added in 0a; a task that adds one later says so in its **Note** line |
| `internal/app/*.go` | 2d, 3e, 4a, 4b, 5e, 6d | Merge those in the same wave one after the other |
| `frontend/src/i18n/*.ts` | all interface tasks | Keys are grouped by section; each task adds to its own section |
| `internal/snapshot` types | nobody after 0b | If a change is needed, open a separate small task |

Each task is done on its own branch (`task/<id>-<name>`) and preferably in its own worktree:

```sh
git worktree add ../kule-1a -b task/1a-plan-parser
cd ../kule-1a && claude "Do task 1a in tasks/phase-1-core.md."
```

## Handing out a task

One line is enough; the rules are in `CLAUDE.md`:

```
Do task 1a in tasks/phase-1-core.md.
```

When the agent finishes: look at the output of the verification command, read the diff, merge the branch into the main branch. Start the next wave after the merge, so that new worktrees begin from an up-to-date base.

## Checking the status

```sh
sh tasks/status.sh
```

It reads the `Status:` line of every task and prints a summary. Once kule is up and running (after wave 7) you can run the rest of the plan with kule itself: `tasks/plan.yaml` is the same plan in kule's format.

## Task format

```markdown
### 1a · Title
- **Status:** pending            ← pending | in-progress | done
- **Depends on:** 0b             ← does not start before these are done
- **Branch:** `task/1a-...`
- **Read:** which document sections
- **Do:** scope
- **Acceptance:** what it takes to count as done
- **Verify:** command to run
- **Note:** notes left by the agent
```
