package runner

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"kule/internal/config"
)

func TestTerminalCommand(t *testing.T) {
	argv := []string{"/bin/tmux", "attach-session", "-t", "=it's"}
	for terminal, want := range map[string][]string{
		"Terminal":                {"/usr/bin/open", "-a", "Terminal", "/s.command"},
		"iterm":                   {"/usr/bin/open", "-a", "iTerm", "/s.command"},
		"Başka":                   {"/usr/bin/open", "-a", "Başka", "/s.command"},
		"ghostty":                 append([]string{"/usr/bin/open", "-na", "Ghostty", "--args", "-e"}, argv...),
		"/bin/xterm -e {command}": append([]string{"/bin/xterm", "-e"}, argv...),
		"/bin/x --run={command}":  {"/bin/x", `--run='/bin/tmux' 'attach-session' '-t' '=it'\''s'`},
	} {
		got, script := terminalCommand(terminal, "/s.command", argv)
		if !slices.Equal(got, want) || script != slices.Contains(want, "/s.command") {
			t.Errorf("%s: got %q, want %q", terminal, got, want)
		}
	}
}

func TestOpenTerminal(t *testing.T) {
	l, w, j := launcher(t)
	l.Paths = config.Paths{Dir: t.TempDir()}
	l.Now = time.Now
	if err := l.OpenTerminal(t.Context(), j, "Terminal"); !errors.Is(err, ErrNoSession) {
		t.Errorf("got %v", err)
	}
	w.sessions[j.Session()] = true
	if err := l.OpenTerminal(t.Context(), j, "Terminal"); err != nil {
		t.Fatal(err)
	}
	call := strings.Fields(w.calls[len(w.calls)-1])
	raw, err := os.ReadFile(call[len(call)-1])
	if err != nil || !strings.Contains(string(raw), "exec '/bin/tmux' 'attach-session' '-t' '="+j.Session()+"'\n") {
		t.Errorf("%s %v", raw, err)
	}
	if info, _ := os.Stat(call[len(call)-1]); info.Mode().Perm() != 0o700 {
		t.Error(info.Mode())
	}
}
