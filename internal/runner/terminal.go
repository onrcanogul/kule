package runner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kule/internal/i18n"
)

// Terminals that open a script file on their own, without the Automation
// permission AppleScript would need.
var scriptTerminals = []string{"Terminal", "iTerm"}

// Terminals that take the command after -e.
var argumentTerminals = []string{"Ghostty", "Alacritty", "kitty", "WezTerm"}

const commandMark = "{command}"

// terminalCommand is the call that shows argv in the user's terminal. script
// is a file that runs argv; it is written only when the call needs it.
func terminalCommand(terminal, script string, argv []string) (call []string, needsScript bool) {
	is := func(name string) bool { return strings.EqualFold(name, terminal) }
	if i := slices.IndexFunc(argumentTerminals, is); i >= 0 {
		return append([]string{"/usr/bin/open", "-na", argumentTerminals[i], "--args", "-e"}, argv...), false
	}
	if strings.Contains(terminal, commandMark) {
		for _, word := range strings.Fields(terminal) {
			if word == commandMark {
				call = append(call, argv...)
			} else {
				call = append(call, strings.ReplaceAll(word, commandMark, shellQuote(argv)))
			}
		}
		return call, false
	}
	if i := slices.IndexFunc(scriptTerminals, is); i >= 0 {
		terminal = scriptTerminals[i]
	}
	return []string{"/usr/bin/open", "-a", terminal, script}, true
}

func shellQuote(argv []string) string {
	quoted := make([]string, len(argv))
	for i, a := range argv {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(quoted, " ")
}

var ErrNoSession = i18n.Err("the task has no open session")

// OpenTerminal attaches the user's terminal to the job's session.
func (l Launcher) OpenTerminal(ctx context.Context, j Job, terminal string) error {
	name := j.Session()
	if !l.Tmux.IsAlive(ctx, name) {
		return ErrNoSession
	}
	argv := l.Tmux.AttachCommand(name)
	var err error
	if argv[0], err = l.Exec.LookPath(argv[0]); err != nil {
		return err
	}
	script := filepath.Join(l.Paths.Dir, "terminal", name+".command")
	call, needsScript := terminalCommand(terminal, script, argv)
	if needsScript {
		if err := os.MkdirAll(filepath.Dir(script), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(script, []byte("#!/bin/sh\nclear\nexec "+shellQuote(argv)+"\n"), 0o700); err != nil {
			return err
		}
	}
	_, err = l.Exec.Run(ctx, Command{Args: call})
	return err
}

// Diff shows what a task changed. A task that ran outside kule has no branch;
// the project's uncommitted changes stand in for it.
func (l Launcher) Diff(ctx context.Context, project, worktree, base, branch string) (string, error) {
	if branch == "" {
		return l.Git.Diff(ctx, project, project, "HEAD", "HEAD")
	}
	return l.Git.Diff(ctx, project, worktree, base, branch)
}
