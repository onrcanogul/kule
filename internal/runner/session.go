package runner

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kule/internal/i18n"
)

// Tmux keeps agent terminals alive independently of the app.
type Tmux struct {
	Exec   Exec
	Socket string        // another tmux server, for tests
	Pause  time.Duration // between pasting a message and pressing enter
}

const (
	tmuxMajor, tmuxMinor = 3, 2 // the first version with new-session -e

	// tmux passes commands to its server in one message of at most 16 KB.
	maxCommand = 14_000
)

func (t Tmux) args(args ...string) []string {
	if t.Socket != "" {
		return append([]string{"tmux", "-L", t.Socket}, args...)
	}
	return append([]string{"tmux"}, args...)
}

func (t Tmux) run(ctx context.Context, args ...string) (string, error) {
	return t.Exec.Run(ctx, Command{Args: t.args(args...)})
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)`)

// Check explains what to do when tmux is missing or too old.
func (t Tmux) Check(ctx context.Context) error {
	out, err := t.run(ctx, "-V")
	if errors.Is(err, ErrNotInstalled) {
		return i18n.Err("tmux is not installed. to install it: brew install tmux")
	}
	if err != nil {
		return err
	}
	m := versionPattern.FindStringSubmatch(out)
	if m == nil {
		return nil // a development build
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	if major < tmuxMajor || major == tmuxMajor && minor < tmuxMinor {
		return i18n.Err("tmux %s is too old, %d.%d or newer is needed. to upgrade it: brew upgrade tmux", m[0], tmuxMajor, tmuxMinor)
	}
	return nil
}

// Start opens a detached session that runs argv, without a shell in between.
func (t Tmux) Start(ctx context.Context, name, dir string, env, argv []string) error {
	// tmux expands formats in the directory and falls back to $HOME, silently,
	// when the result does not exist.
	dir = strings.ReplaceAll(dir, "#", "##")
	args := []string{"new-session", "-d", "-s", name, "-c", dir, "-x", "160", "-y", "48"}
	// tmux gives new sessions the PATH of whoever calls it, whatever -e says,
	// so PATH goes through env(1). That also keeps a lone argument from being
	// read as a shell command.
	command := []string{"--", "/usr/bin/env"}
	for _, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			command = append(command, e)
		} else {
			args = append(args, "-e", e)
		}
	}
	args = append(append(args, command...), argv...)
	size := 0
	for _, a := range args {
		size += len(a) + 1
	}
	if size > maxCommand {
		return i18n.Err("the prompt is too long (%d bytes). move the details to a file in the repository and point the prompt to it", size)
	}
	_, err := t.run(ctx, args...)
	return err
}

// target matches the whole session name; tmux would also accept a prefix.
func target(name string) string { return "=" + name }

// pane is the active pane of a session, which some commands want instead.
func pane(name string) string { return "=" + name + ":" }

func (t Tmux) IsAlive(ctx context.Context, name string) bool {
	_, err := t.run(ctx, "has-session", "-t", target(name))
	return err == nil
}

// Sessions lists what is running. No tmux server means no sessions.
func (t Tmux) Sessions(ctx context.Context) (map[string]bool, error) {
	out, err := t.run(ctx, "list-sessions", "-F", "#{session_name}")
	var exit *ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		return map[string]bool{}, nil
	}
	alive := map[string]bool{}
	for name := range strings.Lines(out) {
		alive[strings.TrimSpace(name)] = true
	}
	return alive, err
}

// Kill ends a session. A session that is already gone is fine.
func (t Tmux) Kill(ctx context.Context, name string) error {
	if !t.IsAlive(ctx, name) {
		return nil
	}
	_, err := t.run(ctx, "kill-session", "-t", target(name))
	return err
}

// Send types a message into the session and submits it. It is pasted as one
// block, so line breaks do not submit it early.
func (t Tmux) Send(ctx context.Context, name, text string) error {
	if _, err := t.Exec.Run(ctx, Command{Stdin: text, Args: t.args("load-buffer", "-b", name, "-")}); err != nil {
		return err
	}
	if _, err := t.run(ctx, "paste-buffer", "-p", "-d", "-b", name, "-t", pane(name)); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(t.Pause):
	}
	_, err := t.run(ctx, "send-keys", "-t", pane(name), "Enter")
	return err
}

// AttachCommand is what a terminal runs to show the session.
func (t Tmux) AttachCommand(name string) []string {
	return t.args("attach-session", "-t", target(name))
}
