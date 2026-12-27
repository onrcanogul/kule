package engine

import (
	"os"
	"path/filepath"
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

func TestCompose(t *testing.T) {
	long := strings.Repeat("ğ ", 200)
	for _, c := range []struct {
		name        string
		status      state.Status
		reason      string
		last        string
		detail      string
		title, body string
	}{
		{"permission", state.Waiting, state.ReasonPermission, "old", "docker compose up -d postgres", "2b needs permission", "docker compose up -d postgres"},
		{"permission without detail", state.Waiting, state.ReasonPermission, "", "", "2b needs permission", "Stok"},
		{"stopped", state.Waiting, state.ReasonTurnEnded, "Which table\nshould I use?", "", "2b needs an answer", "Which table should I use?"},
		{"stopped, long message", state.Waiting, state.ReasonTurnEnded, long, "", "2b needs an answer", strings.Repeat("ğ ", 59) + "ğ…"},
		{"stopped without a word", state.Waiting, state.ReasonTurnEnded, "", "", "2b needs an answer", "claude code stopped and waits for your answer"},
		{"session closed", state.Waiting, state.ReasonSessionClosed, "old", "", "2b needs an answer", "the claude code session closed"},
		{"never reported", state.Waiting, state.ReasonNoSignal, "", "", "2b needs an answer", "claude code opened but has not reported, look at its terminal"},
		{"review", state.Review, "", "done", "", "2b is done, your review", "Stok"},
		{"failed", state.Failed, state.ReasonVerifyFailed, "", "2 tests failed", "2b: check failed", "2 tests failed"},
	} {
		task := store.Task{Key: "2b", Title: "Stok", Agent: "claude", State: state.TaskState{Status: c.status, Reason: c.reason, LastMessage: c.last}}
		title, body := compose(task, c.detail)
		if title != c.title || body != c.body {
			t.Errorf("%s: got %q / %q", c.name, title, body)
		}
		if len([]rune(body)) > noticeLength {
			t.Errorf("%s: %d characters", c.name, len([]rune(body)))
		}
	}
}

// clock is a settable time source.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) get() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) add(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

func quiet(t *testing.T, planText string) (*fixture, *clock, func() []string) {
	t.Helper()
	f := start(t, planText)
	f.Close()
	c := &clock{now: time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)}
	var got []string
	f.opts.Now = c.get
	f.opts.Notify = func(n Notice) {
		if n.Project != f.repo || n.TaskID == 0 && n.Session == 0 {
			t.Errorf("%+v", n)
		}
		got = append(got, n.Title)
	}
	f.reopen()
	return f, c, func() []string { out := got; got = nil; return out }
}

func (f *fixture) fire(key string, ev state.Event) {
	f.t.Helper()
	if _, err := f.emit(mustTask(f.t, f, key).ID, ev); err != nil {
		f.t.Fatal(err)
	}
}

func same(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s: got %q, want %q", what, got, want)
	}
}

func TestSecondNoticeWithinAMinuteIsHeldBack(t *testing.T) {
	f, c, got := quiet(t, testPlan)
	if err := f.SetRunState("running"); err != nil {
		t.Fatal(err)
	}
	if err := f.SetRunState("paused"); err != nil { // pausing only stops new starts
		t.Fatal(err)
	}
	f.fire("1a", state.Event{Kind: state.SessionStarted})
	same(t, "running", got())
	f.fire("1a", state.Event{Kind: state.TurnCompleted})
	same(t, "first", got(), "1a needs an answer")
	c.add(59 * time.Second)
	f.fire("1a", state.Event{Kind: state.PermissionRequested, Summary: "ls"})
	same(t, "59 s later", got())
	f.fire("2a", state.Event{Kind: state.SessionStarted})
	f.fire("2a", state.Event{Kind: state.SessionEnded})
	same(t, "another task", got(), "2a needs an answer")
	c.add(time.Second)
	f.fire("1a", state.Event{Kind: state.TurnCompleted})
	same(t, "60 s later", got(), "1a needs an answer")
}

func TestNoticeLevelsAndAge(t *testing.T) {
	f, c, got := quiet(t, testPlan)
	f.fire("1a", state.Event{Kind: state.SessionStarted})
	f.notify(mustTask(t, f, "1a"), "", c.get().Add(-2*time.Minute))
	same(t, "from the spool", got())
	f.mu.Lock()
	f.cfg.Notifications = config.NotifyOff
	f.mu.Unlock()
	f.fire("1a", state.Event{Kind: state.TurnCompleted})
	same(t, "off", got())
	f.mu.Lock()
	f.cfg.Notifications = config.NotifyAttention
	f.mu.Unlock()
	f.fire("1a", state.Event{Kind: state.PermissionRequested})
	same(t, "attention_only", got(), "1a needs permission")
}

func TestSilence(t *testing.T) {
	f, c, got := quiet(t, testPlan)
	check := func() {
		t.Helper()
		if err := f.checkSilence(true); err != nil {
			t.Fatal(err)
		}
	}
	f.fire("1a", state.Event{Kind: state.SessionStarted})
	f.fire("2a", state.Event{Kind: state.SessionStarted})
	f.fire("2a", state.Event{Kind: state.TurnCompleted})
	got()
	c.add(10*time.Minute - time.Second)
	check()
	same(t, "just under", got())
	c.add(2*time.Minute + time.Second)
	check()
	same(t, "silent", got(), "1a has been silent for 12 minutes")
	if !f.view("1a").Stale || f.view("2a").Stale {
		t.Error("only a running task can be stale")
	}
	c.add(5 * time.Minute)
	check()
	same(t, "said once", got())

	f.fire("1a", state.Event{Kind: state.ToolUsed})
	if f.view("1a").Stale {
		t.Error("an event must clear the flag at once")
	}
	c.add(11 * time.Minute)
	f.mu.Lock()
	f.cfg.Notifications = config.NotifyAttention
	f.mu.Unlock()
	check()
	same(t, "attention_only", got())
	if !f.view("1a").Stale {
		t.Error("the flag does not depend on notifications")
	}
}

func TestLaunchThatNeverReports(t *testing.T) {
	f, c, got := quiet(t, testPlan)
	check := func() {
		t.Helper()
		if err := f.checkSilence(true); err != nil {
			t.Fatal(err)
		}
	}
	block := make(chan struct{})
	f.run.set(func() { f.run.block = block })
	f.act("1a", snapshot.ActionStartNow)
	c.add(5 * time.Minute) // a large repository takes its time
	check()
	f.expect("1a", state.Ready, state.ReasonLaunching)
	close(block)
	eventually(t, "the session", func() bool {
		task := mustTask(t, f, "1a")
		f.mu.Lock()
		defer f.mu.Unlock()
		return task.TmuxName != "" && f.launching[task.ID] == nil
	})
	c.add(launchGrace - time.Second)
	check()
	f.expect("1a", state.Ready, state.ReasonLaunching)
	same(t, "too early", got())
	c.add(time.Second)
	check()
	check()
	f.expect("1a", state.Waiting, state.ReasonNoSignal)
	same(t, "once", got(), "1a needs an answer")
	if a := f.view("1a").Attention; a == nil || a.Kind != snapshot.AttentionNoSignal || a.Primary != snapshot.ActionOpenTerminal || a.Secondary != snapshot.ActionStop {
		t.Errorf("%+v", a)
	}
	f.fire("1a", state.Event{Kind: state.SessionStarted}) // the user answered in the terminal
	f.expect("1a", state.Running, "")
}

func TestSessionsTellHowTheyEnded(t *testing.T) {
	f, c, got := quiet(t, testPlan)
	const id = "11111111-aaaa"
	dir := filepath.Join(f.opts.Home, ".claude/projects/-p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	hook := func(name string) {
		t.Helper()
		body := sample(t, "claude/"+name, map[string]any{"session_id": id, "cwd": f.repo})
		if err := f.HandleEvent(collector.Incoming{RawID: c.now.UnixNano(), Agent: "claude", At: c.get(), Body: body}); err != nil {
			t.Fatal(err)
		}
	}
	read := func() {
		t.Helper()
		if err := f.readProgress(); err != nil {
			t.Fatal(err)
		}
	}
	name := "claude code · " + filepath.Base(f.repo)
	for _, x := range []struct{ reply, kind, title string }{
		{"The lobby is connected.", state.OutcomeDone, name + " is done"},
		{"Ready. Shall I push?", state.OutcomeAsks, name + " waits for your answer"},
		{"7K build'i bekleniyor.", state.OutcomeWaits, ""},
	} {
		c.add(time.Minute)
		hook("post_tool_use")
		read()
		if s := f.snap().Unmatched[0]; s.Outcome != nil {
			t.Errorf("%s: still working: %+v", x.kind, s.Outcome)
		}
		write(t, filepath.Join(dir, id+".jsonl"), `{"type":"assistant","message":{"content":[{"type":"text","text":"`+x.reply+`"}]}}`+"\n")
		c.add(time.Second)
		hook("stop")
		read()
		same(t, "too early", got())
		c.add(recordDelay)
		read()
		read()
		if x.title == "" {
			same(t, x.kind, got())
		} else {
			same(t, x.kind, got(), x.title)
		}
		s := f.snap().Unmatched[0]
		if s.Outcome == nil || s.Outcome.Kind != x.kind || s.NeedsUser() != (x.kind == state.OutcomeAsks) {
			t.Errorf("%s: %+v", x.kind, s)
		}
	}
}

func TestDoneNotices(t *testing.T) {
	f, _, got := quiet(t, testPlan)
	f.run.block = make(chan struct{}) // the check itself never ends; its result is given here
	pass := func(key string) {
		f.fire(key, state.Event{Kind: state.SessionStarted})
		f.fire(key, state.Event{Kind: state.PermissionRequested}) // a notice a moment ago holds nothing back
		f.fire(key, state.Event{Kind: state.DoneReported, Verify: true})
		got()
		f.fire(key, state.Event{Kind: state.VerifyPassed})
	}
	pass("1a")
	same(t, "one of three", got(), "1a is done")
	f.fire("1b", state.Event{Kind: state.SessionStarted})
	f.fire("1b", state.Event{Kind: state.DoneReported})
	got()
	f.fire("1b", state.Event{Kind: state.UserAction, Action: state.MarkDone})
	same(t, "by the user", got())
	f.mu.Lock()
	f.cfg.Notifications = config.NotifyAttention
	f.mu.Unlock()
	pass("2a")
	same(t, "attention_only", got())
	f.fire("2a", state.Event{Kind: state.UserAction, Action: state.Reset})
	f.mu.Lock()
	f.cfg.Notifications = config.NotifyAll
	f.mu.Unlock()
	pass("2a")
	same(t, "the last one", got(), "the plan is finished")
}
