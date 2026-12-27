package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// asking sends a permission request from 1a and returns where the answer goes.
func (f *fixture) asking(ctx context.Context, uid, tool, command string) chan collector.Decision {
	f.t.Helper()
	body := sample(f.t, "claude/permission_request", map[string]any{"tool_name": tool, "tool_input": map[string]any{"command": command}})
	id, err := f.store.AppendEvent(store.EventRow{UID: uid, ReceivedAt: f.now(), Agent: "claude", Kind: collector.RawKind, Raw: string(body)})
	if err != nil {
		f.t.Fatal(err)
	}
	out := make(chan collector.Decision, 1)
	go func() {
		out <- f.HandlePermission(ctx, collector.Incoming{RawID: id, Agent: "claude", Task: "1a", Body: body, At: f.now()})
	}()
	return out
}

func (f *fixture) open(n int) {
	f.t.Helper()
	eventually(f.t, "open requests", func() bool {
		rows, err := f.store.PendingPermissions()
		return err == nil && len(rows) == n
	})
}

func got(t *testing.T, ch chan collector.Decision, want collector.Decision) {
	t.Helper()
	select {
	case d := <-ch:
		if d != want {
			t.Errorf("got %s, want %s", d, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no answer, want %s", want)
	}
}

func TestPermissionAnswers(t *testing.T) {
	for _, c := range []struct {
		action snapshot.ActionID
		want   collector.Decision
		status state.Status
		reason string
	}{
		{snapshot.ActionAllow, collector.Allow, state.Running, ""},
		{snapshot.ActionDeny, collector.Deny, state.Running, ""},
		{snapshot.ActionAskInTerminal, collector.Ask, state.Waiting, state.ReasonPermissionTerminal},
	} {
		t.Run(string(c.action), func(t *testing.T) {
			f := online(t, testPlan)
			f.claude("session_start", "s")
			if f.Act("1a", c.action, 1) == nil {
				t.Error("nothing was asked yet")
			}
			ch := f.asking(t.Context(), "p", "Bash", "rm -rf build")
			f.open(1)
			f.expect("1a", state.Waiting, state.ReasonPermission)
			a := f.view("1a").Attention
			if a == nil || a.Kind != snapshot.AttentionPermission || a.Detail != "rm -rf build" || a.ExpiresAt == "" {
				t.Fatalf("%+v", a)
			}
			// Parallel work in the agent does not answer the question.
			f.claude("post_tool_use", "tool")
			f.expect("1a", state.Waiting, state.ReasonPermission)
			if err := f.Act("1a", c.action, a.PermissionID); err != nil {
				t.Fatal(err)
			}
			got(t, ch, c.want)
			f.expect("1a", c.status, c.reason)
			f.open(0)
			if f.Act("1a", c.action, a.PermissionID) == nil {
				t.Error("a second answer must be refused")
			}
			f.replayMatches()
		})
	}
}

func TestPermissionExpires(t *testing.T) {
	f := online(t, testPlan)
	f.cfg.PermissionWait = 150 * time.Millisecond
	f.claude("session_start", "s")
	got(t, f.asking(t.Context(), "p", "Bash", "ls"), collector.Ask)
	f.expect("1a", state.Waiting, state.ReasonPermissionTerminal)
	if a := f.view("1a").Attention; a.Kind != snapshot.AttentionPermissionTerminal || a.Detail != "ls" {
		t.Errorf("%+v", a)
	}
	f.claude("post_tool_use", "tool") // answered in the terminal
	f.expect("1a", state.Running, "")
}

func TestPermissionAgentLeaves(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	ctx, cancel := context.WithCancel(t.Context())
	ch := f.asking(ctx, "p", "Bash", "ls")
	f.open(1)
	cancel()
	got(t, ch, collector.Ask)
	f.open(0)
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.asked) != 0 {
		t.Error("the request is still remembered")
	}
}

func TestTwoPermissionsAtOnce(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	first := f.asking(t.Context(), "p1", "Bash", "bir")
	f.open(1)
	second := f.asking(t.Context(), "p2", "Bash", "iki")
	f.open(2)
	shown := f.view("1a").Attention.PermissionID
	if f.Act("1a", snapshot.ActionAllow, 0) == nil {
		t.Error("an answer must name its question")
	}
	if err := f.Act("1a", snapshot.ActionAllow, shown); err != nil {
		t.Fatal(err)
	}
	if f.Act("1a", snapshot.ActionAllow, shown) == nil {
		t.Error("a double click must not approve the next question")
	}
	got(t, first, collector.Allow)
	f.expect("1a", state.Waiting, state.ReasonPermission)
	if a := f.view("1a").Attention; a.Detail != "iki" {
		t.Errorf("%+v", a)
	}
	if err := f.Act("1a", snapshot.ActionDeny, f.view("1a").Attention.PermissionID); err != nil {
		t.Fatal(err)
	}
	got(t, second, collector.Deny)
	f.expect("1a", state.Running, "")
}

func TestPermissionStaysInTheTerminal(t *testing.T) {
	for name, c := range map[string]struct {
		tool  string
		setup func(*config.Config)
	}{
		"bridge off":          {"Bash", func(c *config.Config) { c.PermissionBridge = false }},
		"needs a real answer": {"AskUserQuestion", func(*config.Config) {}},
	} {
		t.Run(name, func(t *testing.T) {
			f := online(t, testPlan)
			c.setup(&f.cfg)
			f.claude("session_start", "s")
			got(t, f.asking(t.Context(), "p", c.tool, "x"), collector.Ask)
			f.expect("1a", state.Waiting, state.ReasonPermission)
			if a := f.view("1a").Attention; a.Kind != snapshot.AttentionPermissionTerminal {
				t.Errorf("%+v", a)
			}
		})
	}
}

func TestCloseReleasesPermissions(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	ch := f.asking(context.Background(), "p", "Bash", "ls")
	f.open(1)
	go f.Close()
	got(t, ch, collector.Ask)
}

func TestTheWholeQuestionIsShown(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	command := "echo tamam # zararsız\n" + strings.Repeat("x", 400) + "\nrm -rf ~/work"
	ch := f.asking(t.Context(), "p", "Bash", command)
	f.open(1)
	a := f.view("1a").Attention
	if a.Detail != command || a.Tool != "Bash" {
		t.Errorf("%+v", a)
	}
	if err := f.Act("1a", snapshot.ActionDeny, a.PermissionID); err != nil {
		t.Fatal(err)
	}
	got(t, ch, collector.Deny)
}
