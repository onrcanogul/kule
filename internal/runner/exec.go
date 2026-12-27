package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"kule/internal/i18n"
)

// Command is one external program call. Arguments are passed as a list, so
// nothing in them is ever read by a shell.
type Command struct {
	Dir   string
	Stdin string
	Args  []string
}

// Exec runs programs. Tests replace it.
type Exec interface {
	Run(ctx context.Context, c Command) (string, error)
	// LookPath finds a program the way the user's shell would.
	LookPath(name string) (string, error)
}

// System runs real programs in the environment of the user's own shell.
type System struct {
	Path string
	Env  []string
}

// NewSystem asks the user's shell for its environment.
func NewSystem(ctx context.Context) System {
	env := LoginEnv(ctx)
	s := System{Env: env}
	for _, e := range env {
		if path, ok := strings.CutPrefix(e, "PATH="); ok {
			s.Path = path
		}
	}
	return s
}

// ExitError carries what a failed program printed.
type ExitError struct {
	Args   []string
	Output string
	Err    error
}

func (e *ExitError) Error() string {
	text := strings.TrimSpace(e.Output)
	if text == "" {
		text = e.Err.Error()
	}
	return fmt.Sprintf("%s: %s", strings.Join(e.Args[:min(2, len(e.Args))], " "), text)
}

func (e *ExitError) Unwrap() error { return e.Err }

func (s System) Run(ctx context.Context, c Command) (string, error) {
	path, err := s.LookPath(c.Args[0])
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, path, c.Args[1:]...)
	cmd.Dir = c.Dir
	cmd.Env = s.Env
	if c.Stdin != "" {
		cmd.Stdin = strings.NewReader(c.Stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return out.String(), &ExitError{Args: c.Args, Output: errOut.String(), Err: err}
	}
	return out.String(), nil
}

// ErrNotInstalled means a program is on none of the user's paths.
var ErrNotInstalled = i18n.Err("is not installed")

func (s System) LookPath(name string) (string, error) {
	if strings.Contains(name, "/") {
		return name, nil
	}
	for _, dir := range filepath.SplitList(s.Path) {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s %w", name, ErrNotInstalled)
}

const envMark = "\x1fkule\x1f"

// ownNames are variables that describe the shell that was asked, not the user.
var ownNames = []string{"_", "PWD", "OLDPWD", "SHLVL", "TMUX", "TMUX_PANE"}

// LoginEnv asks the user's shell for its environment. An app opened from Finder
// gets a bare one, without Homebrew, the agents, proxies or API keys.
func LoginEnv(ctx context.Context) []string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	print := `printf '%s' '` + envMark + `'; `
	cmd := exec.CommandContext(ctx, shell, "-ilc", print+"/usr/bin/env -0; "+print)
	cmd.WaitDelay = time.Second // a daemon started by the profile may hold the pipe
	out, _ := cmd.Output()      // what matters is whether the variables were printed
	_, text, begun := strings.Cut(string(out), envMark)
	text, _, ended := strings.Cut(text, envMark)
	if !begun || !ended || !strings.Contains("\x00"+text, "\x00PATH=") {
		path := []string{os.Getenv("PATH"), "/opt/homebrew/bin", "/usr/local/bin", filepath.Join(os.Getenv("HOME"), ".local/bin")}
		return WithEnv(os.Environ(), "PATH="+strings.Join(path, ":"))
	}
	var set []string
	for e := range strings.SplitSeq(text, "\x00") {
		if name, _, ok := strings.Cut(e, "="); ok && !slices.Contains(ownNames, name) {
			set = append(set, e)
		}
	}
	return WithEnv(os.Environ(), set...)
}
