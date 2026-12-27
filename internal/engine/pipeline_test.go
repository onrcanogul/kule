package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/snapshot"
	"kule/internal/spool"
	"kule/internal/state"
	"kule/internal/store"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// online starts an engine whose collector listens on a free port.
func online(t *testing.T, planText string) *fixture {
	t.Helper()
	f := start(t, planText)
	f.Close()
	if err := config.SetPort(f.opts.Paths, freePort(t)); err != nil {
		t.Fatal(err)
	}
	f.reopen()
	f.Start(func(snapshot.PlanSnapshot) {})
	return f
}

// sample loads a recorded payload and overrides some of its fields.
func sample(t *testing.T, name string, set map[string]any) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../testdata/hooks", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for k, v := range set {
		doc[k] = v
	}
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

type delivery struct {
	agent, uid, task string
	body             []byte
}

func (f *fixture) post(d delivery) {
	f.t.Helper()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/v1/events/%s", f.cfg.Port, d.agent), bytes.NewReader(d.body))
	if err != nil {
		f.t.Fatal(err)
	}
	token, err := config.Token(f.paths)
	if err != nil {
		f.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(collector.HeaderEvent, d.uid)
	req.Header.Set(collector.HeaderTask, d.task)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		f.t.Fatalf("%s: %s", d.body, res.Status)
	}
}

func (f *fixture) claude(name, uid string) {
	f.t.Helper()
	f.post(delivery{"claude", uid, "1a", sample(f.t, "claude/"+name, nil)})
}

func (f *fixture) expect(key string, status state.Status, reason string) {
	f.t.Helper()
	eventually(f.t, fmt.Sprintf("%s to be %s/%s", key, status, reason), func() bool {
		t, err := f.task(key)
		return err == nil && t.State.Status == status && t.State.Reason == reason
	})
}

func TestClaudeSessionDrivesTheTask(t *testing.T) {
	f := online(t, testPlan)
	if !f.snap().Collector.Online {
		t.Fatal("collector offline")
	}
	f.expect("1a", state.Ready, "")
	for i, step := range []struct {
		sample string
		status state.Status
		reason string
	}{
		{"session_start", state.Running, ""},
		{"user_prompt_submit", state.Running, ""},
		{"post_tool_use", state.Running, ""},
		{"permission_request", state.Waiting, state.ReasonPermission},
		{"notification_permission", state.Waiting, state.ReasonPermission},
		{"post_tool_use", state.Running, ""},
		{"stop", state.Waiting, state.ReasonTurnEnded},
		{"user_prompt_submit", state.Running, ""},
		{"interrupt", state.Waiting, state.ReasonTurnEnded},
		{"session_end", state.Waiting, state.ReasonSessionClosed},
		{"session_start", state.Running, ""},
	} {
		// The same event arriving twice (spool and live) must change nothing.
		for range 2 {
			f.claude(step.sample, fmt.Sprintf("event-%d", i))
		}
		f.expect("1a", step.status, step.reason)
	}
	history, err := f.store.EventHistory(mustTask(t, f, "1a").ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) < 11 || len(history) > 12 { // 11 samples, plus deps_satisfied
		t.Errorf("%d events in the history", len(history))
	}
	f.replayMatches()
}

func mustTask(t *testing.T, f *fixture, key string) store.Task {
	t.Helper()
	task, err := f.task(key)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

// replayMatches does what `kulectl replay` does.
func (f *fixture) replayMatches() {
	f.t.Helper()
	for _, key := range []string{"1a", "1b", "2a"} {
		task := mustTask(f.t, f, key)
		history, err := f.store.EventHistory(task.ID)
		if err != nil {
			f.t.Fatal(err)
		}
		got := state.TaskState{Status: state.Blocked}
		for _, row := range history {
			ev, err := store.DecodeEvent(row)
			if err != nil {
				f.t.Fatal(err)
			}
			got, _ = state.Reduce(got, ev, row.ReceivedAt)
		}
		if got.Status != task.State.Status || got.Reason != task.State.Reason {
			f.t.Errorf("%s: stored %s/%s, replayed %s/%s", key, task.State.Status, task.State.Reason, got.Status, got.Reason)
		}
	}
}

func TestSessionMatching(t *testing.T) {
	f := online(t, testPlan)
	tree := filepath.Join(f.repo, ".kule", "worktrees", "1b")
	if err := os.MkdirAll(filepath.Join(tree, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := f.store.SetWorkspace(mustTask(t, f, "1b").ID, "task/1b", "", tree, ""); err != nil {
		t.Fatal(err)
	}
	begin := func(session, cwd, header string) {
		f.post(delivery{"codex", "", header, sample(t, "codex/session_start", map[string]any{"session_id": session, "cwd": cwd})})
	}

	begin("s1", filepath.Join(tree, "sub"), "1a") // the worktree beats a stale header
	f.expect("1b", state.Running, "")
	f.expect("1a", state.Ready, "")

	f.post(delivery{"codex", "", "1a", sample(t, "codex/stop", map[string]any{"session_id": "s1", "cwd": "/elsewhere"})}) // a known session beats both
	f.expect("1b", state.Waiting, state.ReasonTurnEnded)
	f.expect("1a", state.Ready, "")

	begin("s2", tree+"-other", "") // a sibling directory is not the worktree
	begin("s3", filepath.Join(f.repo, "x"), "9z")
	begin("s4", "/somewhere/else", "")
	eventually(t, "the project's unmatched sessions", func() bool {
		u := f.snap().Unmatched
		return len(u) == 2 && strings.HasPrefix(u[0].Cwd, f.repo) && strings.HasPrefix(u[1].Cwd, f.repo)
	})
}

func TestOldSessionCannotCloseANewOne(t *testing.T) {
	f := online(t, testPlan)
	send := func(name, session string) {
		f.post(delivery{"claude", "", "1a", sample(t, "claude/"+name, map[string]any{"session_id": session})})
	}
	send("session_start", "old")
	time.Sleep(2 * time.Millisecond)
	send("session_start", "new")
	send("session_end", "old")
	f.expect("1a", state.Running, "")
	send("session_end", "new")
	f.expect("1a", state.Waiting, state.ReasonSessionClosed)
	f.replayMatches()
}

func TestDoneReportedThroughTheToolHook(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "")
	f.post(delivery{"claude", "", "1a", sample(t, "claude/post_tool_use", map[string]any{
		"tool_name": "Bash", "tool_input": map[string]any{"command": "kulectl task done"},
	})})
	f.expect("1a", state.Verifying, "")
}

func TestMissedEventsAreCaughtUp(t *testing.T) {
	f := online(t, testPlan)
	entry := func(name, uid string) spool.Entry {
		return spool.Entry{UID: uid, At: time.Now(), Agent: "claude", Task: "1a", Payload: sample(t, "claude/"+name, nil)}
	}
	f.Close() // a whole turn happens while the app is closed
	for i, name := range []string{"session_start", "user_prompt_submit", "stop"} {
		if err := spool.Append(f.opts.Paths.Spool(), entry(name, strconv.Itoa(i))); err != nil {
			t.Fatal(err)
		}
	}
	f.reopen()
	f.Start(func(snapshot.PlanSnapshot) {})
	f.expect("1a", state.Waiting, state.ReasonTurnEnded)

	if err := spool.Append(f.opts.Paths.Spool(), entry("user_prompt_submit", "late")); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Running, "") // picked up while running
}

func TestUnreadablePayloadIsRecordedOnce(t *testing.T) {
	f := online(t, testPlan)
	f.post(delivery{"claude", "x", "1a", []byte(`{"no":"event name"}`)})
	eventually(t, "the event to be settled", func() bool {
		left, err := f.store.UnprocessedRaw()
		return err == nil && len(left) == 0
	})
	f.expect("1a", state.Ready, "")
}

func TestBusyPort(t *testing.T) {
	f := start(t, testPlan)
	f.Close()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if err := config.SetPort(f.opts.Paths, port); err != nil {
		t.Fatal(err)
	}
	f.reopen()
	f.Start(func(snapshot.PlanSnapshot) {})
	if c := f.snap().Collector; c.Online || c.Error == "" || c.Port != port {
		t.Fatalf("%+v", c)
	}
	if err := f.TryNextPort(); err != nil {
		t.Fatal(err)
	}
	c := f.snap().Collector
	if !c.Online || c.Error != "" || c.Port <= port {
		t.Fatalf("%+v", c)
	}
	if cfg, err := config.Load(f.opts.Paths); err != nil || cfg.Port != c.Port {
		t.Errorf("port not saved: %d %v", cfg.Port, err)
	}
	f.claude("session_start", "")
	f.expect("1a", state.Running, "")
	if f.TryNextPort() == nil {
		t.Error("a working collector must not move")
	}
}

func TestTaskDoneCommand(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s1")
	f.expect("1a", state.Running, "")
	done := func(task, cwd string) error {
		raw, _ := json.Marshal(map[string]string{"cwd": cwd})
		id, err := f.store.AppendEvent(store.EventRow{UID: task + cwd, ReceivedAt: f.now(), Agent: collector.Self, Kind: collector.RawKind, Raw: string(raw)})
		if err != nil {
			t.Fatal(err)
		}
		return f.HandleEvent(collector.Incoming{RawID: id, Agent: collector.Self, Task: task, Body: raw, At: f.now()})
	}
	if err := done("", "/baska/yer"); !errors.Is(err, collector.ErrNoTask) {
		t.Errorf("got %v", err)
	}
	if err := done("1a", "/baska/yer"); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Verifying, "")

	// Without the environment variable the worktree tells the task.
	task := mustTask(t, f, "1b")
	if err := f.store.SetWorkspace(task.ID, "b", "main", f.repo, "x"); err != nil {
		t.Fatal(err)
	}
	f.post(delivery{"claude", "s2", "", sample(t, "claude/session_start", map[string]any{"cwd": f.repo, "session_id": "other"})})
	f.expect("1b", state.Running, "")
	if err := done("", f.repo); err != nil {
		t.Fatal(err)
	}
	f.expect("1b", state.Review, "")
	f.replayMatches()
}

func TestSessionsWithoutATaskAreFollowed(t *testing.T) {
	f, c, _ := quiet(t, testPlan)
	send := func(name string, more map[string]any) {
		t.Helper()
		more["session_id"], more["cwd"] = "s1", f.repo
		if err := f.HandleEvent(collector.Incoming{RawID: c.now.UnixNano(), Agent: "claude", At: c.now, Body: sample(t, "claude/"+name, more)}); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(want snapshot.UnmatchedSession) {
		t.Helper()
		all := f.snap().Unmatched
		if len(all) != 1 {
			t.Fatalf("%+v", all)
		}
		got := all[0]
		want.ID, want.Agent, want.Cwd, want.StartedAt = got.ID, "claude", f.repo, got.StartedAt
		if got != want {
			t.Errorf("got  %+v\nwant %+v", got, want)
		}
	}
	at := func() string { return store.FormatTime(c.now) }

	send("session_start", map[string]any{"session_title": "7K entegrasyonu"})
	expect(snapshot.UnmatchedSession{Title: "7K entegrasyonu", Status: state.Idle, LastEventAt: at(), Current: true})
	c.add(time.Minute)
	send("post_tool_use", map[string]any{}) // carries no title
	expect(snapshot.UnmatchedSession{Title: "7K entegrasyonu", Status: state.Running, LastEventAt: at(), Current: true})
	last := at()
	c.add(11 * time.Minute)
	expect(snapshot.UnmatchedSession{Title: "7K entegrasyonu", Status: state.Running, LastEventAt: last, Current: true, Stale: true})
	send("stop", map[string]any{"session_title": "7K bitti"})
	expect(snapshot.UnmatchedSession{Title: "7K bitti", Status: state.Idle, LastEventAt: at(), Current: true})

	id := f.snap().Unmatched[0].ID
	if err := errors.Join(f.ShelveSession(id, false), f.NoteSession(id, " 7G  bekliyor ")); err != nil {
		t.Fatal(err)
	}
	if x := f.snap().Unmatched[0]; x.Current || x.Note != "7G bekliyor" {
		t.Errorf("%+v", x)
	}
	c.add(time.Minute)
	send("post_tool_use", map[string]any{}) // it works again
	send("stop", map[string]any{})
	if x := f.snap().Unmatched[0]; !x.Current {
		t.Errorf("%+v", x)
	}
	c.add(13 * time.Hour)
	if x := f.snap().Unmatched[0]; x.Current {
		t.Errorf("%+v", x)
	}
	if err := f.ShelveSession(id, true); err != nil {
		t.Fatal(err)
	}
	if x := f.snap().Unmatched[0]; !x.Current {
		t.Errorf("%+v", x)
	}

	// Closing the Claude app sends no goodbye.
	c.add(25 * time.Hour)
	if all := f.snap().Unmatched; len(all) != 0 {
		t.Errorf("%+v", all)
	}
	send("post_tool_use", map[string]any{})
	if all := f.snap().Unmatched; len(all) != 1 {
		t.Errorf("a session that wakes up must return: %+v", all)
	}
}

func TestSessionsFollowTheAgentsOwnList(t *testing.T) {
	f, c, _ := quiet(t, testPlan)
	sync := func(rows string) []snapshot.UnmatchedSession {
		t.Helper()
		f.run.mu.Lock()
		f.run.prints = strings.ReplaceAll("["+rows+"]", "REPO", f.repo)
		f.run.mu.Unlock()
		if err := f.syncListing("claude"); err != nil {
			t.Fatal(err)
		}
		return f.snap().Unmatched
	}
	hook := func(name string) {
		t.Helper()
		body := sample(t, "claude/"+name, map[string]any{"session_id": "s1", "cwd": f.repo})
		if err := f.HandleEvent(collector.Incoming{RawID: c.now.UnixNano(), Agent: "claude", At: c.now, Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	const (
		one   = `{"sessionId":"s1","name":"7G","cwd":"REPO","kind":"interactive","status":"busy","startedAt":1}`
		two   = `{"sessionId":"s2","name":"7F","cwd":"REPO","kind":"interactive","status":"idle","startedAt":2}`
		other = `{"sessionId":"s3","cwd":"/elsewhere","kind":"interactive","status":"busy"}`
		own   = `{"sessionId":"s4","cwd":"REPO/.kule/worktrees/1a","kind":"interactive","status":"busy"}`
	)
	got := sync(two + "," + one + "," + other + "," + own)
	if len(got) != 2 || got[0].Title != "7G" || got[0].Status != state.Running || got[1].Title != "7F" || got[1].Status != state.Idle {
		t.Fatalf("%+v", got)
	}

	c.add(time.Minute)
	hook("notification_permission")
	c.add(time.Second)
	if got := sync(one + "," + two); got[0].Status != state.Waiting {
		t.Errorf("a question must outlive a list that says busy: %+v", got[0])
	}
	hook("session_end") // the app closes the process of a session at rest
	if got := f.snap().Unmatched; len(got) != 2 {
		t.Errorf("still in the list: %+v", got)
	}
	if got := sync(two); len(got) != 1 || got[0].Title != "7F" {
		t.Errorf("gone from the list: %+v", got)
	}
}

func TestOpenSessionLeadsToTheAgentsApp(t *testing.T) {
	f, c, _ := quiet(t, testPlan)
	body := sample(t, "claude/session_start", map[string]any{"session_id": "s1", "cwd": f.repo})
	if err := f.HandleEvent(collector.Incoming{RawID: 1, Agent: "claude", At: c.now, Body: body}); err != nil {
		t.Fatal(err)
	}
	id := f.snap().Unmatched[0].ID
	if d, err := f.SessionDetail(id); err != nil || d.Steps == nil {
		t.Errorf("%v %+v", err, d)
	}
	if err := f.OpenSession(id); !errors.Is(err, errNoLink) {
		t.Errorf("a session in a terminal: %v", err)
	}
	dir := filepath.Join(f.opts.Home, "Library/Application Support/Claude/claude-code-sessions/a/b")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "local_1.json"), `{"cliSessionId":"s1"}`)
	f.run.prints = " "
	if err := f.OpenSession(id); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.run.printed, ","); !strings.Contains(got, "/usr/bin/open claude://claude.ai/epitaxy/local_1") {
		t.Error(got)
	}
}

func TestCurrentSessionsShowTheirProgress(t *testing.T) {
	f, c, _ := quiet(t, testPlan)
	const id = "11111111-aaaa"
	dir := filepath.Join(f.opts.Home, ".claude/projects/-p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	put := func(second string) {
		t.Helper()
		write(t, filepath.Join(dir, id+".jsonl"), `{"type":"assistant","message":{"content":[{"type":"text","text":"Bakıyorum"},{"type":"tool_use","name":"TodoWrite","input":{"todos":[{"content":"Bak","status":"completed"},{"content":"Yaz","status":"`+second+`"}]}}]}}`+"\n")
		body := sample(t, "claude/post_tool_use", map[string]any{"session_id": id, "cwd": f.repo})
		if err := f.HandleEvent(collector.Incoming{RawID: c.now.UnixNano(), Agent: "claude", At: c.now, Body: body}); err != nil {
			t.Fatal(err)
		}
		if err := f.readProgress(); err != nil {
			t.Fatal(err)
		}
	}
	put("in_progress")
	if x := f.snap().Unmatched[0]; x.StepsDone != 1 || x.StepsTotal != 2 || x.Step != "Yaz" || x.LastMessage != "Bakıyorum" {
		t.Errorf("%+v", x)
	}
	c.add(time.Minute)
	put("completed")
	if x := f.snap().Unmatched[0]; x.StepsDone != 2 || x.Step != "" {
		t.Errorf("%+v", x)
	}
}
