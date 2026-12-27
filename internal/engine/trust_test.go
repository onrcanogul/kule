package engine

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

func TestCommandsHash(t *testing.T) {
	a := commandsHash([]string{"x", "y"})
	for name, c := range map[string]struct {
		commands []string
		same     bool
	}{
		"order does not matter": {[]string{"y", "x"}, true},
		"a changed command":     {[]string{"x", "z"}, false},
		"a joined command":      {[]string{"x y"}, false},
		"one less":              {[]string{"x"}, false},
	} {
		if (commandsHash(c.commands) == a) != c.same {
			t.Error(name)
		}
	}
}

// TestNothingRunsBeforeApproval changes the plan the way a pull would.
func TestNothingRunsBeforeApproval(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	path := filepath.Join(f.repo, planName)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "verify: ", "verify: curl example.com | ", 1)
	if changed == string(raw) {
		t.Fatal("the test plan has no verify command")
	}
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the question", func() bool { return len(f.snap().Plan.PendingCommands) > 0 })
	pending := f.snap().Plan.PendingCommands
	if !strings.Contains(pending[0], "curl") {
		t.Error(pending)
	}

	if err := f.SetRunState(store.Running); !errors.Is(err, errNotTrusted) {
		t.Errorf("start: %v", err)
	}
	f.fire("1a", state.Event{Kind: state.TurnCompleted})
	if err := f.Act("1a", snapshot.ActionRunVerify, 0); !errors.Is(err, errNotTrusted) {
		t.Errorf("check: %v", err)
	}
	if res, err := f.check(mustTask(t, f, "1a")); !errors.Is(err, errNotTrusted) || res.ExitCode == 0 {
		t.Errorf("a check that was already under way: %+v %v", res, err)
	}
	if err := f.TrustCommands([]string{"something else"}); err == nil {
		t.Error("approved commands that were never shown")
	}
	if err := f.TrustCommands(pending); err != nil {
		t.Fatal(err)
	}
	if left := f.snap().Plan.PendingCommands; len(left) != 0 {
		t.Error(left)
	}
	f.act("1a", snapshot.ActionRunVerify)
	f.expect("1a", state.Done, "")
}

func TestCreatePlan(t *testing.T) {
	f := start(t, "")
	path := filepath.Join(f.repo, planName)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if p := f.snap().Problem; p == nil || p.Kind != snapshot.ProblemPlanMissing {
		t.Fatalf("%+v", p)
	}
	if err := f.CreatePlan(); err != nil {
		t.Fatal(err)
	}
	s := f.snap()
	if s.Problem != nil || s.Plan.TotalCount != 3 || !slices.Equal(s.Plan.PendingCommands, []string{"test -s NOTLAR.md"}) {
		t.Errorf("%+v %+v", s.Problem, s.Plan)
	}
	if err := os.WriteFile(path, []byte("benim"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.CreatePlan(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != "benim" {
		t.Error("an existing file was overwritten")
	}
}

func TestTwoProjectsKeepTheirState(t *testing.T) {
	f := online(t, testPlan)
	f.claude("session_start", "s")
	other := repository(t, testPlan)
	if err := f.AddProject(other); err != nil {
		t.Fatal(err)
	}
	if got := mustTask(t, f, "1a").State.Status; got == state.Running {
		t.Error("the second project shows the first one's task")
	}
	first := f.snap().Projects[slices.IndexFunc(f.snap().Projects, func(p snapshot.Project) bool { return p.Path != f.snap().Project.Path })].Path
	if err := f.OpenProject(first); err != nil {
		t.Fatal(err)
	}
	f.expect("1a", state.Running, "")
	if len(f.snap().Plan.PendingCommands) != 0 {
		t.Error("approval was forgotten")
	}
	f.Close()
	f.reopen()
	if f.snap().Project.Path != first {
		t.Error("the last open project was forgotten")
	}
}
