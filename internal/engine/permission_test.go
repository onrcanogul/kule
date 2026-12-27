package engine

import (
	"context"
	"fmt"
	"strings"
	"sync"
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

// sessionAsks sends a request from a session outside the plan.
func (f *fixture) sessionAsks(ctx context.Context, uid, tool, command string) chan collector.Decision {
	f.t.Helper()
	body := sample(f.t, "claude/permission_request", map[string]any{
		"session_id": "outside", "cwd": f.repo, "tool_name": tool, "tool_input": map[string]any{"command": command},
	})
	id, err := f.store.AppendEvent(store.EventRow{UID: uid, ReceivedAt: f.now(), Agent: "claude", Kind: collector.RawKind, Raw: string(body)})
	if err != nil {
		f.t.Fatal(err)
	}
	out := make(chan collector.Decision, 1)
	go func() {
		out <- f.HandlePermission(ctx, collector.Incoming{RawID: id, Agent: "claude", Body: body, At: f.now()})
	}()
	return out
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
	f.mu.Lock()
	f.cfg.PermissionWait = 150 * time.Millisecond
	f.mu.Unlock()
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
	command := "echo ok # harmless\n" + strings.Repeat("x", 400) + "\nrm -rf ~/work"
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

// surfacing is like online, and counts how often the window is asked forward.
func surfacing(t *testing.T) (*fixture, func() []Request) {
	t.Helper()
	f := start(t, testPlan)
	f.Close()
	var mu sync.Mutex
	var seen []Request
	f.opts.Surface = func(r Request) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, r)
	}
	f.reopen()
	return f, func() []Request {
		mu.Lock()
		defer mu.Unlock()
		out := seen
		seen = nil
		return out
	}
}

func TestSessionPermissions(t *testing.T) {
	f, surfaced := surfacing(t)
	for i, allow := range []bool{true, false} {
		ch := f.sessionAsks(t.Context(), fmt.Sprint("p", i), "Bash", "rm a\nrm b")
		f.open(1)
		x := f.snap().Unmatched[0]
		if x.Status != state.Waiting || x.Request == nil || x.Request.Detail != "rm a\nrm b" || x.Request.Tool != "Bash" {
			t.Fatalf("%+v", x)
		}
		// Parallel work in the same session does not answer the question.
		body := sample(t, "claude/post_tool_use", map[string]any{"session_id": "outside", "cwd": f.repo})
		if err := f.HandleEvent(collector.Incoming{RawID: int64(1000 + i), Agent: "claude", Body: body, At: f.now()}); err != nil {
			t.Fatal(err)
		}
		if x := f.snap().Unmatched[0]; x.Status != state.Waiting {
			t.Fatalf("%+v", x)
		}
		if err := f.AnswerSession(x.Request.ID+100, true); err == nil {
			t.Error("an answer to a request nobody saw must fail")
		}
		if err := f.AnswerSession(x.Request.ID, allow); err != nil {
			t.Fatal(err)
		}
		want := collector.Deny
		if allow {
			want = collector.Allow
		}
		got(t, ch, want)
		s := f.snap()
		if x := s.Unmatched[0]; x.Status != state.Running || x.Request != nil {
			t.Errorf("%+v", x)
		}
		if a := s.Approvals.Recent; len(a) != i+1 || a[0].Decision != string(want) || a[0].Detail != "rm a rm b" {
			t.Errorf("%+v", a)
		}
		if r := surfaced(); len(r) != 1 || r[0] != (Request{Project: f.repo, Held: true}) {
			t.Errorf("%+v", r)
		}
	}
}

func TestSessionAnswersItself(t *testing.T) {
	f, _ := surfacing(t)
	ctx, cancel := context.WithCancel(t.Context())
	ch := f.sessionAsks(ctx, "p", "Bash", "rm a")
	f.open(1)
	cancel()
	got(t, ch, collector.Ask)
	eventually(t, "only claude can answer", func() bool {
		x := f.snap().Unmatched[0]
		return x.Request == nil && x.Status == state.Waiting
	})
}

func TestApprovalRule(t *testing.T) {
	f, surfaced := surfacing(t)
	if m := f.snap().Approvals.Mode; m != "ask" {
		t.Fatalf("a project starts with %q", m)
	}
	if err := f.SetApproval("hep"); err == nil {
		t.Error("unknown modes must fail")
	}
	if err := f.SetApproval("safe"); err != nil {
		t.Fatal(err)
	}
	got(t, f.sessionAsks(t.Context(), "a", "Bash", "ls"), collector.Allow)
	s := f.snap()
	if a := s.Approvals; a.Mode != "safe" || len(a.Recent) != 1 || a.Recent[0].Decision != "auto" || a.Recent[0].Detail != "ls" {
		t.Errorf("%+v", a)
	}
	if x := s.Unmatched[0]; x.Status != state.Running {
		t.Errorf("%+v", x)
	}
	if r := surfaced(); len(r) != 0 {
		t.Errorf("nobody is asked, yet the window came forward: %+v", r)
	}

	ch := f.sessionAsks(t.Context(), "b", "Bash", "rm -rf x")
	f.open(1)
	// A harmless request passes meanwhile and leaves the open one alone.
	got(t, f.sessionAsks(t.Context(), "c", "Bash", "ls"), collector.Allow)
	x := f.snap().Unmatched[0]
	if x.Status != state.Waiting || x.Request == nil {
		t.Fatalf("%+v", x)
	}
	if err := f.AnswerSession(x.Request.ID, false); err != nil {
		t.Fatal(err)
	}
	got(t, ch, collector.Deny)
	surfaced()

	if err := f.SetApproval("all"); err != nil {
		t.Fatal(err)
	}
	got(t, f.sessionAsks(t.Context(), "d", "Bash", "rm -rf x"), collector.Allow)
	// A question is not a permission: only the user knows the answer.
	got(t, f.sessionAsks(t.Context(), "e", "AskUserQuestion", ""), collector.Ask)
	if r := surfaced(); len(r) != 1 || r[0].Held {
		t.Errorf("%+v", r)
	}
}

func TestApprovalRuleForTasks(t *testing.T) {
	f, surfaced := surfacing(t)
	f.fire("1a", state.Event{Kind: state.SessionStarted})
	if err := f.SetApproval("safe"); err != nil {
		t.Fatal(err)
	}
	got(t, f.asking(t.Context(), "a", "Bash", "ls"), collector.Allow)
	f.expect("1a", state.Running, "")
	ch := f.asking(t.Context(), "b", "Bash", "rm x")
	f.open(1)
	got(t, f.asking(t.Context(), "c", "Bash", "ls"), collector.Allow)
	f.expect("1a", state.Waiting, state.ReasonPermission)
	if err := f.Act("1a", snapshot.ActionAllow, f.view("1a").Attention.PermissionID); err != nil {
		t.Fatal(err)
	}
	got(t, ch, collector.Allow)
	if r := surfaced(); len(r) != 1 || r[0] != (Request{Project: f.repo, TaskKey: "1a", Held: true}) {
		t.Errorf("%+v", r)
	}
	if a := f.snap().Approvals.Recent; len(a) != 3 || a[0].TaskKey != "1a" {
		t.Errorf("%+v", a)
	}
}

func TestLateRequestsAreNeverAllowed(t *testing.T) {
	f, _ := surfacing(t)
	if err := f.SetApproval("all"); err != nil {
		t.Fatal(err)
	}
	// It waited in the spool: the agent has long asked on its own.
	body := sample(t, "claude/permission_request", map[string]any{"session_id": "outside", "cwd": f.repo})
	if err := f.HandleEvent(collector.Incoming{RawID: 1, Agent: "claude", Body: body, At: f.now()}); err != nil {
		t.Fatal(err)
	}
	if s := f.snap(); s.Unmatched[0].Status != state.Waiting || len(s.Approvals.Recent) != 0 {
		t.Errorf("%+v", s)
	}
}

func TestAllowingEverythingAnswersOpenRequests(t *testing.T) {
	f, _ := surfacing(t)
	f.fire("1a", state.Event{Kind: state.SessionStarted})
	task := f.asking(t.Context(), "a", "Bash", "rm x")
	first := f.sessionAsks(t.Context(), "b", "Bash", "rm y")
	second := f.sessionAsks(t.Context(), "c", "Bash", "rm z")
	f.open(3)
	if err := f.SetApproval("safe"); err != nil {
		t.Fatal(err)
	}
	f.open(3) // only allowing everything answers what is open
	if err := f.SetApproval("all"); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []chan collector.Decision{task, first, second} {
		got(t, ch, collector.Allow)
	}
	f.expect("1a", state.Running, "")
	if x := f.snap().Unmatched[0]; x.Status != state.Running || x.Request != nil {
		t.Errorf("%+v", x)
	}
}

// A project is followed without a plan, so its requests are answered too.
func TestSessionPermissionWithoutAPlan(t *testing.T) {
	f := start(t, "")
	ch := f.sessionAsks(t.Context(), "p", "Bash", "rm a")
	f.open(1)
	rows := f.snap().Unmatched
	if len(rows) != 1 || rows[0].Request == nil || rows[0].Request.Detail != "rm a" {
		t.Fatalf("%+v", rows)
	}
	if err := f.AnswerSession(rows[0].Request.ID, true); err != nil {
		t.Fatal(err)
	}
	got(t, ch, collector.Allow)
}

func TestSessionPermissionNotice(t *testing.T) {
	f := start(t, "")
	notices := make(chan Notice, 1)
	f.opts.Notify = func(n Notice) { notices <- n }
	f.Engine.opts.Notify = f.opts.Notify
	ch := f.sessionAsks(t.Context(), "p", "Bash", "rm a\nrm b")
	if n := <-notices; n.Session == 0 || n.Project != f.repo || !strings.HasSuffix(n.Title, " needs permission") || n.Body != "rm a rm b" {
		t.Errorf("%+v", n)
	}
	f.open(1)
	if err := f.AnswerSession(f.snap().Unmatched[0].Request.ID, false); err != nil {
		t.Fatal(err)
	}
	got(t, ch, collector.Deny)
}
