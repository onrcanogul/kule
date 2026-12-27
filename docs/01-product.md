# 01 · Product

## Problem

When you run several coding agents in one project, you lose track of two things:

1. **Who is doing what?** Which agent is working, which one is waiting for permission, which one has finished, which one is stuck.
2. **What comes next?** Work is handed out in order, like `1a → 1b → 1c`; who starts `1b` once `1a` is done, and when, is something you have to keep in your head.

The result: wandering between terminal tabs, noticing finished work late, forgetting the agent that is waiting for permission.

## Solution

Kule does two things:

- **It watches:** it listens to the lifecycle events (hooks) of the agents and derives the status of every task from them. It does not trust an agent that says "I'm done"; it verifies finished work with a check command.
- **It manages:** it reads a plan file, starts each task by itself in a free agent slot once its dependencies are done, and limits how many agents run at the same time.

## Concepts

| Concept | Meaning |
|---|---|
| **project** | A git repository on disk. It contains a `kule.yaml`. |
| **plan** | All the work to be done in a project: phases and tasks. |
| **phase** | A line of work made of tasks that depend on each other in order. Phases move forward in parallel. |
| **task** | A single piece of work given to an agent: id (`1b`), title, prompt, check command, agent. |
| **agent** | The tool that does the task: `claude` (Claude Code) or `codex`. |
| **session** | An agent run opened for a task. It lives in its own git worktree and its own terminal session. |
| **check** | The command that runs when a task is finished (test, build). If it passes, the task is `done`; if it fails, `check failed`. |
| **your turn** | Tasks that need something from you: a permission, a review or a failed check. |

## How it is used

1. Add the project and write the phases and tasks into `kule.yaml` (or edit them from the app).
2. "start plan". Kule starts the tasks that have no dependencies in their own worktrees, up to the parallel limit.
3. While it runs:
   - If an agent asks for permission, the task moves to "your turn"; you choose `allow` / `deny` in the app or go to the terminal.
   - If an agent reports that it has finished, the check command runs.
   - If the check passes, the task is done and the next task in the same phase starts automatically.
   - If the check fails, the task moves to "your turn": `try again` or `open log`.
4. While the window is closed, the menu bar icon shows the count, and a notification arrives when something new is "your turn".

## Scope

### Version 1: watch and notify

- Reading and validating the plan file
- Collecting hook events, the state machine
- Main window and menu bar window (read-only + starting/finishing a task by hand)
- Notifications

### Version 2: start and manage

- Starting agents by opening a worktree and a terminal session
- Scheduler: parallel limit, automatic advance, pausing
- Running the check command automatically
- Permission bridge: allowing / denying from the app
- New plan: describing the work in the window and having Claude split it into tasks (K-38)
- Manager: a Codex conversation decides what the user's own sessions do next; kule carries the messages back and forth (K-39)

### Later

- Editing single tasks in the window; for now you ask for a change to a proposal, or edit `kule.yaml`
- Agent-based view (row = agent)
- Windows and Linux
- Automatic updates, signed builds

The task plan (`tasks/`) follows this order: version 1 = phases 0–4, version 2 = phases 5–6, later = phase 7.

In version 1 you start the agent yourself: the `kulectl run 1b` command puts the task id into the environment and opens the agent, and kule links that session to the task.

## Out of scope

- Writing code in place of the agent. Prompts can be proposed by Claude from your description, but you approve them (K-38).
- Agents running on a remote machine. Everything is on this computer.
- Team features, accounts, cloud sync.
- Merging and opening PRs. Kule prepares the branch and the worktree; merging is up to you.

## Measure of success

While running three agents at once, being able to answer these three questions from the app without looking at terminal tabs: what is needed from me right now, what is each agent doing, where does the plan stand.
