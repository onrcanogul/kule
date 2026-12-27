# kule

A macOS desktop app for running several coding agents (Claude Code, Codex) side by side without losing track of them.

kule shows which agent is working, which one is done and which one needs something from you, and lets you answer permission requests from one window. If you write a plan, it also runs it: tasks are split into phases such as `1a → 1b → 1c`, and each one starts in its own git worktree when the one before it is done and its check has passed.

> *kule* is Turkish for *tower*. The app speaks English and Turkish.

![The sessions screen: what waits for you, what is in progress](docs/images/sessions.png)

## What it does

- **Follows your sessions.** Every Claude Code session of the project is listed, including the ones you opened yourself, with its current step, its last message and whether it is working, done, on hold or asking you something.
- **Tells you when it is your turn.** The menu bar icon shows the count, and a notification with a sound arrives when an agent finishes, asks for permission or has a question.
- **Answers permission requests.** Allow or deny in the window, or choose per project what runs without asking: nothing, everything that does not look risky, or everything.
- **Runs a plan.** Describe the work and Claude proposes the tasks, or write them yourself. Tasks start on their own, up to a limit you set. A task is done when its check command passes, not when the agent says so.

How a session ended is read from its last message by rules, without calling a model. A rule can be wrong, so the sentence it was read from is always shown. "Risky" is judged by the text of a command and can miss some; it is a convenience, not a safety boundary.

Everything stays on your computer: kule listens on the loopback address only, keeps its data in `~/.kule`, and sends nothing anywhere itself. The agents it opens, and Claude when it splits a plan, use your own accounts.

![The task plan: phases as rows, steps as columns](docs/images/task-plan.png)

## Getting started

You need macOS 13 or later, Go 1.26+, Node 20.19+ and [Task](https://taskfile.dev) (`brew install go-task`). Starting tasks from kule also needs tmux (`brew install tmux`). There is no signed download yet, so build it yourself:

```sh
task build && open bin/kule.app
```

1. **Let kule notify you.** macOS asks once, at the first start. You can change it later in System Settings > Notifications > kule.
2. **Add your project.** Pick the folder of a git repository.
3. **Connect the agents.** The `connected` button at the top right shows what is missing. `connect` adds the hooks of kule to the settings file of the agent and backs up the file first; `disconnect` takes them out again. Codex also has to trust them: open codex, type `/hooks` and trust the hooks of kule.
4. **Watch the `your turn` list.** That is all you need to follow your own sessions.

Optional: let a manager direct your sessions. `connect a manager` picks one of your Codex conversations, starts a new one, or uses a chat on chatgpt.com. When a session finishes, kule asks it what comes next and passes the answer on, after you approve it or on its own. chatgpt.com does not let programs write into a chat, so there you paste the question and copy the answer yourself, one button each. This needs the ChatGPT app or Codex, signed in; the last messages of your sessions go to OpenAI and use your allowance there. Claude Code has to be connected again if you connected it with an older kule.

With a manager, two things keep the project's memory: the **decisions** log, and a **work sheet**, an Excel file in the project with what is done and what is left. Connect one your sessions already keep (kule only reads it) or let kule make one and write into it. The manager gets both before it decides.

To run a plan as well:

5. **Press `new plan` and say what you want done.** Claude looks through the project and splits it into tasks with check commands. You can ask for changes; nothing is written or started until you approve. This uses your Claude account.

   You can also write `kule.yaml` yourself. kule can create a commented example; the format is in [docs/03-data-model.md](docs/03-data-model.md). There is a small one to try in [testdata/demo](testdata/demo).
   ![A proposal: tasks with their order and check commands](docs/images/new-plan.png)

6. **Start.** The check commands of a plan do not run until you approve them; approving a proposal covers the commands in it. From then on kule opens each task in its own worktree and tmux session and starts the next one when it is done. A failed check can be sent back to the agent together with its output, and `go to terminal` opens the session of a task.

Every task ends on its own branch (`task/<id>-<name>`); merging is up to you.

Agents are not affected while kule is closed: events collect in `~/.kule/spool` and are read at the next start. `kulectl run 1a` opens a task in your own terminal, `kulectl status` prints the state of the plan.

## Settings

The language is switched at the bottom of the window. Everything else is in the optional file `~/.kule/config.yaml`, read when the app starts. What you leave out keeps its default:

```yaml
language: en              # en | tr; the language of the system if left out
port: 4317
notifications: all        # all | attention_only | off
stale_after: 10m          # a task that is silent for this long is marked
permission_bridge: on     # off: permissions are only asked in the terminal
permission_wait: 60s      # how long a request waits in the window before it moves to the terminal
verify_timeout: 10m
terminal: Terminal        # iTerm, Ghostty, Alacritty, kitty, WezTerm or a command containing "{command}"
agents:
  claude:
    command: ["claude", "--model", "opus", "{prompt}"]
```

## Documents

| Path | Contents |
|---|---|
| [docs/01-product.md](docs/01-product.md) | The problem, the concepts, the scope |
| [docs/02-architecture.md](docs/02-architecture.md) | Components, technology, directory layout |
| [docs/03-data-model.md](docs/03-data-model.md) | The `kule.yaml` format, the database, the contract with the interface |
| [docs/04-state-machine.md](docs/04-state-machine.md) | Task statuses, transitions, scheduler rules |
| [docs/05-agent-integration.md](docs/05-agent-integration.md) | Hooks of Claude Code and Codex, starting sessions, the permission bridge |
| [docs/06-interface.md](docs/06-interface.md) | Screens, components, color and type tokens, keyboard, texts |
| [docs/07-decisions.md](docs/07-decisions.md) | Decisions and open questions |
| [design/](design) | The first design and its source files |
| [tasks/PLAN.md](tasks/PLAN.md) | How kule itself was built, phase by phase |

## Development

```sh
task dev     # development mode, needs wails3
task test    # all tests
task lint
```

The rules of the code base and the full list of commands are in [CLAUDE.md](CLAUDE.md). To add a language, see the end of [docs/06-interface.md](docs/06-interface.md).

## License

kule is under the [MIT License](LICENSE). The bundled typeface is [JetBrains Mono](https://www.jetbrains.com/lp/mono/), under the [SIL Open Font License](frontend/public/fonts/OFL.txt).
