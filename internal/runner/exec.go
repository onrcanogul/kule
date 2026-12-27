package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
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

// System runs real programs with the user's own PATH.
type System struct{ Path string }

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
	cmd.Env = WithEnv(os.Environ(), "PATH="+s.Path)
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
var ErrNotInstalled = errors.New("kurulu değil")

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

const pathMark = "\x1fkule\x1f"

// LoginPath asks the user's shell for its PATH. An app opened from Finder gets
// a bare one, without Homebrew or the agents.
func LoginPath(ctx context.Context) string {
	fallback := strings.Join([]string{os.Getenv("PATH"), "/opt/homebrew/bin", "/usr/local/bin", filepath.Join(os.Getenv("HOME"), ".local/bin")}, ":")
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-ilc", `printf '%s%s%s' '`+pathMark+`' "$PATH" '`+pathMark+`'`)
	cmd.WaitDelay = time.Second // a daemon started by the profile may hold the pipe
	out, _ := cmd.Output()      // what matters is whether the PATH was printed
	if parts := strings.Split(string(out), pathMark); len(parts) == 3 && parts[1] != "" {
		return parts[1]
	}
	return fallback
}
