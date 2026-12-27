package runner

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/hooks"
	"kule/internal/i18n"
)

// Launcher opens agent sessions, each in its own worktree.
type Launcher struct {
	Git    Git
	Tmux   Tmux
	Exec   Exec
	Checks *Verifier
	Paths  config.Paths
	Home   string // the user's home directory, for user level hooks
	Path   string // PATH given to agents, without kule's own directory
	Now    func() time.Time
	// Settle is how long a new session must survive to count as opened.
	Settle time.Duration
}

// NewLauncher returns a launcher for real programs.
func NewLauncher(ctx context.Context, paths config.Paths) (Launcher, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Launcher{}, err
	}
	sys := NewSystem(ctx)
	return Launcher{
		Git: Git{Exec: sys}, Tmux: Tmux{Exec: sys, Pause: 300 * time.Millisecond}, Exec: sys, Checks: &Verifier{Env: sys.Env},
		Paths: paths, Home: home, Path: sys.Path, Now: time.Now, Settle: 700 * time.Millisecond,
	}, nil
}

// ShellPath is the PATH of the user's own shell.
func (l Launcher) ShellPath() string { return l.Path }

// Has reports whether the user's shell would find a program.
func (l Launcher) Has(program string) bool {
	_, err := l.Exec.LookPath(program)
	return err == nil
}

// Output runs a program and returns what it prints.
func (l Launcher) Output(ctx context.Context, args ...string) (string, error) {
	return l.Exec.Run(ctx, Command{Dir: l.Home, Args: args})
}

// Ask runs a program of the user's in dir, with text on its standard input. What
// it printed comes back even when it failed.
func (l Launcher) Ask(ctx context.Context, dir, text string, args ...string) (string, error) {
	return l.Exec.Run(ctx, Command{Dir: dir, Stdin: text, Args: args})
}

// Talk writes text to a program that stays open and returns the first line it
// prints that contains mark. The program is then stopped.
func (l Launcher) Talk(ctx context.Context, text, mark string, args ...string) (string, error) {
	return l.Exec.Talk(ctx, Command{Dir: l.Home, Stdin: text, Args: args}, mark)
}

// Job is everything needed to open a task.
type Job struct {
	Project  string // project root
	Plan     string // plan name
	PlanID   int64
	TaskID   int64
	Key      string
	Title    string
	Prompt   string
	Verify   string
	Agent    string
	Branch   string   // branch of an earlier launch, if any
	Base     string   // branch of the task this one builds on, if any
	PlanBase string   // branch to start from otherwise; empty for the main branch
	Tmux     string   // name of the session opened earlier, if any
	Command  []string // argument template from config.yaml; empty means the agent's default
	Wait     time.Duration
}

// Session names the job's tmux session.
func (j Job) Session() string {
	if j.Tmux != "" { // the plan may have been renamed since
		return j.Tmux
	}
	return SessionName(j.Plan, j.Key, j.TaskID)
}

// Workspace is where a job runs.
type Workspace struct {
	Worktree
	Tmux string
}

// Launch opens the job's agent. When any step fails, what the earlier steps
// made is taken back.
func (l Launcher) Launch(ctx context.Context, j Job) (Workspace, error) { return l.launch(ctx, j, "") }

func (l Launcher) launch(ctx context.Context, j Job, note string) (w Workspace, err error) {
	adapter, ok := agents.All[j.Agent]
	if !ok {
		return w, i18n.Err("unknown agent: %s", j.Agent)
	}
	if err := l.Tmux.Check(ctx); err != nil {
		return w, err
	}
	argv := agents.Command(adapter, j.Command, "")
	program, err := l.Exec.LookPath(argv[0])
	if err != nil {
		return w, err
	}
	if adapter.UserHooks() && !hooks.Installed(adapter, adapter.SettingsPath(l.Home, j.Project, true)) {
		return w, i18n.Err("%s is not connected to kule. connect it under connections (top right) or run: kulectl install-hooks --agent %s", j.Agent, j.Agent)
	}

	w.Tmux = j.Session()
	if err := l.Tmux.Kill(ctx, w.Tmux); err != nil { // left over from an earlier run
		return w, err
	}
	if j.Base != "" && !l.Git.BranchExists(ctx, j.Project, j.Base) {
		j.Base = "" // merged and deleted
	}
	if j.Base == "" && j.PlanBase != "" {
		if !l.Git.BranchExists(ctx, j.Project, j.PlanBase) {
			return w, i18n.Err("the base branch in kule.yaml was not found: %s", j.PlanBase)
		}
		j.Base = j.PlanBase
	}
	w.Worktree, err = l.Git.Create(ctx, j.Project, j.Key, j.Title, j.Base, j.Branch)
	if err != nil {
		return w, err
	}
	defer func() {
		if err != nil {
			// The launch may have failed because ctx ended.
			clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			err = errors.Join(err, l.Tmux.Kill(clean, w.Tmux), l.Git.Undo(clean, j.Project, w.Worktree))
		}
	}()
	if !adapter.UserHooks() {
		if err := l.installHooks(ctx, adapter, j, w.Path); err != nil {
			return w, err
		}
	}
	if !w.Created && note == "" {
		note = i18n.T(resumeNote)
	}
	argv = agents.Command(adapter, j.Command, Prompt(j.Key, joinNote(j.Prompt, note), j.Verify, w.Branch))
	argv[0] = program
	env := []string{
		"KULE_TASK_ID=" + j.Key, "KULE_PLAN_ID=" + strconv.FormatInt(j.PlanID, 10), "KULE_HOME=" + l.Paths.Dir,
		"PATH=" + l.Paths.Bin() + string(os.PathListSeparator) + l.Path,
	}
	if err := l.Tmux.Start(ctx, w.Tmux, w.Path, env, argv); err != nil {
		return w, err
	}
	select {
	case <-ctx.Done():
		return w, ctx.Err()
	case <-time.After(l.Settle):
	}
	if !l.Tmux.IsAlive(ctx, w.Tmux) {
		return w, i18n.Err("%s closed as soon as it opened. to see why, run this in a terminal: %s", j.Agent, filepath.Base(program))
	}
	return w, nil
}

const resumeNote = "This task was started before. Look at the changes in this folder and at the git history first, then carry on from there."

func joinNote(prompt, note string) string {
	if note == "" {
		return prompt
	}
	return prompt + "\n\n" + note
}

// installHooks writes the agent's hook settings into the worktree. The
// project's own local settings come along, because git does not carry them.
func (l Launcher) installHooks(ctx context.Context, a agents.Adapter, j Job, worktree string) error {
	path := a.SettingsPath(l.Home, worktree, false)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		raw, err := os.ReadFile(a.SettingsPath(l.Home, j.Project, false))
		if err == nil {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				return err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	rel, err := filepath.Rel(worktree, path)
	if err != nil {
		return err
	}
	for _, pattern := range []string{"/" + rel, "/" + rel + ".kule-*"} {
		if err := l.Git.Exclude(ctx, worktree, pattern); err != nil {
			return err
		}
	}
	_, err = hooks.Install(a, path, config.HookCommand(l.Paths, a.Name()), hooks.PermissionTimeout(j.Wait), l.Now())
	return err
}

// SendPrompt passes text to the job's agent. A closed session is reopened with
// the text added to the original prompt; opened reports that this happened.
func (l Launcher) SendPrompt(ctx context.Context, j Job, text string) (w Workspace, opened bool, err error) {
	if name := j.Session(); l.Tmux.IsAlive(ctx, name) {
		return w, false, l.Tmux.Send(ctx, name, text)
	}
	w, err = l.launch(ctx, j, text)
	return w, true, err
}

// Kill ends the job's session.
func (l Launcher) Kill(ctx context.Context, j Job) error { return l.Tmux.Kill(ctx, j.Session()) }

// SetAside clears the way for a task that starts over.
func (l Launcher) SetAside(ctx context.Context, j Job, worktree string) error {
	if worktree == "" {
		return nil
	}
	return l.Git.SetAside(ctx, j.Project, worktree)
}

// Sessions lists the open tmux sessions by name.
func (l Launcher) Sessions(ctx context.Context) (map[string]bool, error) { return l.Tmux.Sessions(ctx) }

// Verify runs a check of a project. Its log stays out of the project's git.
func (l Launcher) Verify(ctx context.Context, project string, c Check) (CheckResult, error) {
	if err := l.Git.Exclude(ctx, project, ".kule/"); err != nil {
		return CheckResult{}, err
	}
	return l.Checks.Run(ctx, c)
}

// CancelVerify stops a running check.
func (l Launcher) CancelVerify(taskID int64) { l.Checks.Cancel(taskID) }
