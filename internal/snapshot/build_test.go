package snapshot

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kule/internal/plan"
	"kule/internal/state"
	"kule/internal/store"
)

type fixture struct {
	t    *testing.T
	st   *store.Store
	plan store.Plan
}

func newFixture(t *testing.T, file string, now time.Time) *fixture {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "kule.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	p, err := plan.Load(file)
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.AddProject("shop-api", "/Users/demo/shop-api", now)
	if err != nil {
		t.Fatal(err)
	}
	row, err := st.SyncPlan(project.ID, p, now)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t, st, row}
}

func (f *fixture) task(key string) store.Task {
	f.t.Helper()
	task, err := f.st.TaskByKey(f.plan.ID, key)
	if err != nil {
		f.t.Fatal(err)
	}
	return task
}

func (f *fixture) apply(key string, now time.Time, ev state.Event) {
	f.t.Helper()
	if _, err := f.st.Apply(f.task(key).ID, ev, store.EventRow{ReceivedAt: now, Agent: "claude"}); err != nil {
		f.t.Fatal(err)
	}
}

func clock(hhmm string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-27 "+hhmm, time.FixedZone("TRT", 3*3600))
	if err != nil {
		panic(err)
	}
	return t
}

// TestBuildReproducesDesignSample drives the store with events until it holds
// the situation in design/ana-pencere.png.
func TestBuildReproducesDesignSample(t *testing.T) {
	want, _ := loadSample(t)
	f := newFixture(t, "../../testdata/plans/shop-api.yaml", clock("12:30"))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(f.st.SetRunState(f.plan.ID, store.Running, clock("12:30")))

	start := func(key, agent, at, branch string) {
		task := f.task(key)
		must(f.st.SetWorkspace(task.ID, branch, "main", "/w/"+key, "kule-1-"+key))
		f.apply(key, clock(at), state.Event{Kind: state.SessionStarted})
		_, err := f.st.SaveSession(store.Session{TaskID: task.ID, Agent: agent, AgentSession: key, StartedAt: clock(at)})
		must(err)
	}
	verify := func(key, at string, code int, summary string) {
		id, err := f.st.StartVerify(store.VerifyRun{TaskID: f.task(key).ID, Command: "x", StartedAt: clock(at)})
		must(err)
		must(f.st.FinishVerify(id, code, summary, clock(at)))
		kind, text := state.VerifyPassed, ""
		if code != 0 {
			kind, text = state.VerifyFailed, summary
		}
		f.apply(key, clock(at), state.Event{Kind: kind, Summary: text})
	}
	done := func(key, at, message string, verify bool) {
		f.apply(key, clock(at), state.Event{Kind: state.DoneReported, Verify: verify})
		f.apply(key, clock(at), state.Event{Kind: state.TurnCompleted, Message: message})
	}

	start("2a", "codex", "12:31", "task/2a-order")
	done("2a", "12:56", "", true)
	verify("2a", "12:57", 0, "passed")
	must(f.st.SettleDeps(f.plan.ID, clock("12:57")))
	start("1a", "claude", "12:31", "task/1a-user-schema")
	done("1a", "13:19", "The migration and the User model are ready, tests included.", true)
	verify("1a", "13:20", 0, "passed")
	must(f.st.SettleDeps(f.plan.ID, clock("13:20")))
	start("4a", "codex", "13:00", "task/4a-report")
	done("4a", "13:45", "The summary query and the endpoint are ready.", true)
	verify("4a", "13:46", 1, "2 tests failed")
	start("3a", "codex", "13:52", "task/3a-mail")
	start("1b", "claude", "13:21", "task/1b-jwt-login")
	done("1b", "13:58", "The login endpoint and token creation are done. I left out rate limiting, do you want it?", false)
	start("2b", "claude", "13:00", "task/2b-stock")
	f.apply("2b", clock("14:01"), state.Event{Kind: state.PermissionRequested, Summary: "docker compose up -d postgres",
		Message: "I need to start the Postgres container for the integration test."})
	_, err := f.st.AddPermission(store.Permission{TaskID: f.task("2b").ID, Tool: "Bash", Detail: "docker compose up -d postgres",
		Raw: "{}", CreatedAt: clock("14:01")})
	must(err)
	f.apply("3a", clock("14:04"), state.Event{Kind: state.ToolUsed, Summary: "apply_patch"})

	got, err := Build(f.st, f.plan.ID, clock("14:04"), 10*time.Minute)
	must(err)
	got.Project, got.Projects = want.Project, want.Projects
	got.Collector, got.Environment = want.Collector, want.Environment

	a, _ := json.MarshalIndent(got, "", " ")
	b, _ := json.MarshalIndent(want, "", " ")
	gl, wl := strings.Split(strings.ReplaceAll(string(a), ".000Z", "Z"), "\n"), strings.Split(string(b), "\n")
	for i := range min(len(gl), len(wl)) {
		if gl[i] != wl[i] {
			t.Fatalf("line %d:\n got %s\nwant %s\ncontext:\n%s", i, gl[i], wl[i], strings.Join(gl[max(0, i-12):i+1], "\n"))
		}
	}
	if len(gl) != len(wl) {
		t.Fatalf("%d lines, want %d", len(gl), len(wl))
	}
}

func TestAttentionTable(t *testing.T) {
	tests := []struct {
		name               string
		events             []state.Event
		kind               AttentionKind
		primary, secondary ActionID
	}{
		{"turn ended", []state.Event{{Kind: state.TurnCompleted}}, AttentionTurnEnded, ActionOpenTerminal, ActionMarkDone},
		{"closed", []state.Event{{Kind: state.SessionEnded}}, AttentionSessionClosed, ActionRestart, ActionMarkDone},
		{"permission without bridge", []state.Event{{Kind: state.PermissionRequested, Summary: "ls"}}, AttentionPermissionTerminal, ActionOpenTerminal, ActionStop},
		{"review", []state.Event{{Kind: state.DoneReported}}, AttentionReview, ActionRunVerify, ActionOpenDiff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, "../../testdata/plans/shop-api.yaml", clock("12:00"))
			f.apply("1a", clock("12:01"), state.Event{Kind: state.SessionStarted})
			for _, ev := range tt.events {
				f.apply("1a", clock("12:02"), ev)
			}
			snap, err := Build(f.st, f.plan.ID, clock("12:03"), time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			a := snap.Phases[0].Tasks[0].Attention
			if a == nil || a.Kind != tt.kind || a.Primary != tt.primary || a.Secondary != tt.secondary {
				t.Fatalf("attention = %+v", a)
			}
		})
	}
}

func TestStaleFlagClearsOnEvent(t *testing.T) {
	f := newFixture(t, "../../testdata/plans/shop-api.yaml", clock("12:00"))
	f.apply("1a", clock("12:00"), state.Event{Kind: state.SessionStarted})
	stale := func(at string) bool {
		snap, err := Build(f.st, f.plan.ID, clock(at), 10*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return snap.Phases[0].Tasks[0].Stale
	}
	if stale("12:09") || !stale("12:10") {
		t.Fatal("stale must start at the threshold")
	}
	f.apply("1a", clock("12:10"), state.Event{Kind: state.ToolUsed})
	if stale("12:11") {
		t.Fatal("a new event must clear the flag")
	}
}
