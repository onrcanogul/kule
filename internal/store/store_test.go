package store

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"kule/internal/state"
)

var t0 = time.Date(2026, 12, 27, 11, 0, 0, 0, time.UTC)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data", "kule.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// seed creates one plan with a single ready task.
func seed(t *testing.T, s *Store) (Plan, Task) {
	t.Helper()
	p, err := s.AddProject("shop", "/p/shop", t0)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO plans (id, project_id, name, file_hash, file_settings, created_at) VALUES (1, 1, 'v1', 'h', '', '')`,
		`INSERT INTO tasks (id, plan_id, key, phase_key, phase_name, phase_position, position, title, prompt, agent, status)
		 VALUES (1, 1, '1a', '1', 'auth', 0, 0, 'title', 'prompt', 'claude', 'ready')`,
	} {
		if err := s.exec(q); err != nil {
			t.Fatal(err)
		}
	}
	plan, err := s.PlanByProject(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	task, err := s.TaskByKey(plan.ID, "1a")
	if err != nil {
		t.Fatal(err)
	}
	return plan, task
}

func TestMigrationsRunOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kule.db")
	for i := range 2 {
		s, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 13 {
			t.Fatalf("open %d: %d migrations, %v", i, n, err)
		}
		s.Close()
	}
}

func TestFilesArePrivate(t *testing.T) {
	s := open(t)
	seed(t, s)
	var path string
	s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&path)
	dir, _ := os.Stat(filepath.Dir(path))
	if dir.Mode().Perm() != 0o700 {
		t.Errorf("dir mode %v", dir.Mode())
	}
	files, _ := filepath.Glob(path + "*")
	for _, f := range files {
		if info, _ := os.Stat(f); info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %v", f, info.Mode())
		}
	}
}

func TestEventsAreAppendOnly(t *testing.T) {
	s := open(t)
	if _, err := s.AppendEvent(EventRow{ReceivedAt: t0, Agent: "claude", Kind: "raw"}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE events SET kind = 'x'`, `DELETE FROM events`} {
		if _, err := s.db.Exec(q); err == nil || !strings.Contains(err.Error(), "append only") {
			t.Errorf("%s: err = %v", q, err)
		}
	}
	typ := reflect.TypeOf(s)
	for i := range typ.NumMethod() {
		if n := typ.Method(i).Name; strings.Contains(n, "Event") && (strings.HasPrefix(n, "Update") || strings.HasPrefix(n, "Delete")) {
			t.Errorf("store exposes %s", n)
		}
	}
}

func TestDuplicateUIDIsIgnored(t *testing.T) {
	s := open(t)
	row := EventRow{UID: "a", ReceivedAt: t0, Agent: "claude", Kind: "raw"}
	first, err := s.AppendEvent(row)
	if err != nil || first == 0 {
		t.Fatal(first, err)
	}
	if again, err := s.AppendEvent(row); err != nil || again != 0 {
		t.Fatalf("second insert = %d, %v", again, err)
	}
}

func TestApplyStoresEventAndState(t *testing.T) {
	s := open(t)
	_, task := seed(t, s)
	changes := 0
	cancel := s.Subscribe(func() { changes++ })
	got, err := s.Apply(task.ID, state.Event{Kind: state.SessionStarted}, EventRow{UID: "raw:1", ReceivedAt: t0, Agent: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Before.Status != state.Ready || got.Task.State.Status != state.Running || changes != 1 {
		t.Fatalf("applied %+v, %d changes", got, changes)
	}
	// The same event again must not move the task.
	again, err := s.Apply(task.ID, state.Event{Kind: state.SessionEnded}, EventRow{UID: "raw:1", ReceivedAt: t0, Agent: "claude"})
	if err != nil || again.Task.State.Status != state.Running || again.Effects != nil {
		t.Fatalf("duplicate applied: %+v, %v", again, err)
	}
	cancel()

	msg := state.Event{Kind: state.DoneReported, Verify: true, Message: "done", Summary: "summary"}
	if _, err := s.Apply(task.ID, msg, EventRow{ReceivedAt: t0.Add(time.Second), Agent: "claude", Raw: `{"a":1}`}); err != nil {
		t.Fatal(err)
	}
	stored, _ := s.Task(task.ID)
	if stored.State.Status != state.Verifying || stored.State.LastMessage != "done" || stored.State.StartedAt != t0 || changes != 2 {
		t.Fatalf("stored %+v, %d changes", stored.State, changes)
	}
	history, err := s.EventHistory(task.ID)
	if err != nil || len(history) != 2 {
		t.Fatal(history, err)
	}
	if ev, err := DecodeEvent(history[1]); err != nil || ev != msg {
		t.Fatalf("decoded %+v, %v", ev, err)
	}
	if !strings.Contains(history[1].Raw, `"payload":{"a":1}`) {
		t.Fatalf("payload lost: %s", history[1].Raw)
	}
}

func TestApplyRollsBackTogether(t *testing.T) {
	s := open(t)
	if _, err := s.Apply(99, state.Event{Kind: state.ToolUsed}, EventRow{ReceivedAt: t0}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d events left behind", n)
	}
}

func TestUnprocessedRaw(t *testing.T) {
	s := open(t)
	_, task := seed(t, s)
	a, _ := s.AppendEvent(EventRow{ReceivedAt: t0, Agent: "claude", Kind: "raw"})
	b, _ := s.AppendEvent(EventRow{ReceivedAt: t0, Agent: "claude", Kind: "raw"})
	s.Apply(task.ID, state.Event{Kind: state.ToolUsed}, EventRow{UID: RawUID(b), ReceivedAt: t0})
	left, err := s.UnprocessedRaw()
	if err != nil || len(left) != 1 || left[0].ID != a {
		t.Fatalf("left %+v, %v", left, err)
	}
}

func TestSessions(t *testing.T) {
	s := open(t)
	_, task := seed(t, s)
	x, err := s.SaveSession(Session{Agent: "codex", AgentSession: "abc", Cwd: "/w", StartedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveSession(Session{TaskID: task.ID, Agent: "codex", AgentSession: "abc", StartedAt: t0}); err != nil {
		t.Fatal(err)
	}
	// A later event without task or directory keeps what is known.
	x, err = s.SaveSession(Session{Agent: "codex", AgentSession: "abc", TmuxName: "kule-1-1a", StartedAt: t0})
	if err != nil || x.TaskID != task.ID || x.Cwd != "/w" || x.TmuxName != "kule-1-1a" {
		t.Fatalf("%+v, %v", x, err)
	}
	if latest, err := s.LatestSession(task.ID); err != nil || latest.ID != x.ID {
		t.Fatal(latest, err)
	}
	s.EndSession(x.ID, t0.Add(time.Minute))
	if open, _ := s.OpenSessions(); len(open) != 0 {
		t.Fatalf("still open: %+v", open)
	}
	if _, err := s.FindSession("claude", "abc"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestPermissionsAndVerifyRuns(t *testing.T) {
	s := open(t)
	_, task := seed(t, s)
	id, err := s.AddPermission(Permission{TaskID: task.ID, Tool: "Bash", Detail: "ls", Raw: "{}", CreatedAt: t0, ExpiresAt: t0.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := s.PendingPermissions(); len(p) != 1 || p[0].Detail != "ls" || p[0].ExpiresAt != t0.Add(time.Minute) {
		t.Fatalf("pending %+v", p)
	}
	if ok, err := s.DecidePermission(id, "allow", t0); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if ok, _ := s.DecidePermission(id, "deny", t0); ok {
		t.Fatal("decided twice")
	}

	if _, err := s.LastVerify(task.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	run, err := s.StartVerify(VerifyRun{TaskID: task.ID, Command: "go test", LogPath: "/l", StartedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	s.FinishVerify(run, 1, "2 tests failed", t0.Add(time.Second))
	if v, err := s.LastVerify(task.ID); err != nil || v.ExitCode != 1 || v.Summary != "2 tests failed" {
		t.Fatalf("%+v, %v", v, err)
	}
}

func TestProjectsRememberLast(t *testing.T) {
	s := open(t)
	if _, err := s.LastProject(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	a, _ := s.AddProject("a", "/a", t0)
	b, _ := s.AddProject("b", "/b", t0.Add(time.Second))
	s.OpenProject(a.ID, t0.Add(time.Minute))
	if last, _ := s.LastProject(); last != a {
		t.Fatalf("last = %+v", last)
	}
	s.RemoveProject(a.ID)
	if last, _ := s.LastProject(); last != b {
		t.Fatalf("last after removal = %+v", last)
	}
	if again, _ := s.AddProject("a", "/a", t0); again.ID != a.ID {
		t.Fatal("re-adding a project must keep its history")
	}
}

func TestTwoConnectionsReadAndWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kule.db")
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	const n = 50
	var wg sync.WaitGroup
	for _, s := range []*Store{a, b} {
		wg.Go(func() {
			for range n {
				if _, err := s.AppendEvent(EventRow{ReceivedAt: t0, Agent: "claude", Kind: "raw"}); err != nil {
					t.Error(err)
				}
			}
		})
		wg.Go(func() {
			for range n {
				if _, err := s.UnprocessedRaw(); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if rows, _ := a.UnprocessedRaw(); len(rows) != 2*n {
		t.Fatalf("%d events, want %d", len(rows), 2*n)
	}
}
