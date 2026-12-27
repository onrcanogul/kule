package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// script is a fake Exec: it records calls and answers by command prefix.
type script struct {
	calls   []string
	stdin   []string
	answers map[string]any // prefix -> string or error
	missing []string
}

func (s *script) Talk(ctx context.Context, c Command, _ string) (string, error) { return s.Run(ctx, c) }

func (s *script) Run(_ context.Context, c Command) (string, error) {
	line := strings.Join(c.Args, " ")
	s.calls = append(s.calls, line)
	if c.Stdin != "" {
		s.stdin = append(s.stdin, c.Stdin)
	}
	if slices.Contains(s.missing, c.Args[0]) {
		return "", fmt.Errorf("%s %w", c.Args[0], ErrNotInstalled)
	}
	best := ""
	for prefix := range s.answers {
		if strings.HasPrefix(line, prefix) && len(prefix) > len(best) {
			best = prefix
		}
	}
	switch a := s.answers[best].(type) {
	case error:
		return "", &ExitError{Args: c.Args, Err: a}
	case string:
		return a, nil
	}
	return "", nil
}

func (s *script) LookPath(name string) (string, error) { return "/bin/" + name, nil }

func TestNames(t *testing.T) {
	for _, c := range []struct{ title, branch string }{
		{"JWT login endpoint", "task/1b-jwt-login-endpoint"},
		{"  İçe aktarma: şema & göç!  ", "task/1b-ice-aktarma-sema-goc"},
		{"Ödeme IŞIK ĞÜ", "task/1b-odeme-isik-gu"},
		{"../../etc; rm -rf $HOME", "task/1b-etc-rm-rf-home"},
		{"日本語", "task/1b"},
		{strings.Repeat("uzun başlık ", 20), "task/1b-uzun-baslik-uzun-baslik-uzun-baslik-uzun"},
		{strings.Repeat("x", 90), "task/1b-" + strings.Repeat("x", 40)},
	} {
		if got := Branch("1b", c.title); got != c.branch {
			t.Errorf("%q: got %q, want %q", c.title, got, c.branch)
		}
	}
	long := strings.Repeat("çok uzun plan adı ", 5)
	for _, c := range []struct {
		plan, key string
		id        int64
		want      string
	}{
		{"backend v1.2: şey", "2b", 31, "kule-backend-v1-2-sey-2b-31"},
		{"", "2b", 31, "kule-2b-31"},
		{"p", "日", 5, "kule-p-5"},
		{long, "a-very-long-key-of-a-task-frontend", 7, "kule-cok-uzun-plan-a-very-long-key-7"},
		{long, "a-very-long-key-of-a-task-backend", 8, "kule-cok-uzun-plan-a-very-long-key-8"},
	} {
		if got := SessionName(c.plan, c.key, c.id); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestTmuxCheck(t *testing.T) {
	for out, want := range map[string]string{
		"tmux 3.8a\n": "", "tmux 3.2": "", "tmux 4.0": "", "tmux master": "",
		"tmux 3.1c": "too old", "tmux 2.9": "too old",
	} {
		err := Tmux{Exec: &script{answers: map[string]any{"tmux -V": out}}}.Check(t.Context())
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", out, err)
		}
	}
	err := Tmux{Exec: &script{missing: []string{"tmux"}}}.Check(t.Context())
	if err == nil || !strings.Contains(err.Error(), "brew install tmux") {
		t.Error(err)
	}
}

func TestTmuxCommands(t *testing.T) {
	s := &script{}
	tm := Tmux{Exec: s}
	if err := tm.Start(t.Context(), "kule-x-1a", "/C#Server/w", []string{"A=1", "PATH=/x"}, []string{"claude", "a b"}); err != nil {
		t.Fatal(err)
	}
	if err := tm.Start(t.Context(), "n", "/w", nil, []string{"claude"}); err != nil {
		t.Fatal(err)
	}
	if err := tm.Send(t.Context(), "n", "bir\niki"); err != nil {
		t.Fatal(err)
	}
	if err := tm.Kill(t.Context(), "n"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tmux new-session -d -s kule-x-1a -c /C##Server/w -x 160 -y 48 -e A=1 -- /usr/bin/env PATH=/x claude a b",
		"tmux new-session -d -s n -c /w -x 160 -y 48 -- /usr/bin/env claude",
		"tmux load-buffer -b n -", "tmux paste-buffer -p -d -b n -t =n:", "tmux send-keys -t =n: Enter",
		"tmux has-session -t =n", "tmux kill-session -t =n",
	}
	if !slices.Equal(s.calls, want) || !slices.Equal(s.stdin, []string{"bir\niki"}) {
		t.Errorf("got\n%s", strings.Join(s.calls, "\n"))
	}
	if err := tm.Start(t.Context(), "n", "/w", nil, []string{"claude", strings.Repeat("x", 20_000)}); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Error(err)
	}
	gone := Tmux{Exec: &script{answers: map[string]any{"tmux": errors.New("exit status 1")}}}
	if err := gone.Kill(t.Context(), "n"); err != nil {
		t.Error("killing a closed session must succeed:", err)
	}
	if alive, err := gone.Sessions(t.Context()); err != nil || len(alive) != 0 {
		t.Error(alive, err)
	}
}

func TestWithEnv(t *testing.T) {
	got := WithEnv([]string{"A=1", "PATH=/x", "AB=2"}, "PATH=/y", "C=3")
	if !slices.Equal(got, []string{"A=1", "AB=2", "PATH=/y", "C=3"}) {
		t.Error(got)
	}
}

func TestTalk(t *testing.T) {
	s := System{Path: "/bin:/usr/bin", Env: os.Environ()}
	line, err := s.Talk(t.Context(), Command{Args: []string{"cat"}, Stdin: "a\nmark b\nc\n"}, "mark")
	if err != nil || line != "mark b\n" { // cat stays open; it is stopped after the line
		t.Errorf("%q %v", line, err)
	}
	if _, err := s.Talk(t.Context(), Command{Args: []string{"sh", "-c", "echo sorry >&2; exit 3"}}, "mark"); err == nil || !strings.Contains(err.Error(), "sorry") {
		t.Error(err)
	}
}
