package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/snapshot"
	"kule/internal/store"
)

const proposal = `{"is_error":false,"structured_output":{"name":"login","phases":[
 {"name":"login","tasks":[{"id":"a","title":"Endpoint","prompt":"write it","verify":"go test ./login"},{"id":"b","title":"Page","prompt":"draw it"}]}]}}`

func (f *fixture) answers(printed string, err error) {
	f.run.mu.Lock()
	defer f.run.mu.Unlock()
	f.run.answers = func(string, string) (string, error) { return printed, err }
}

func (f *fixture) draft(text string) *snapshot.Draft {
	f.t.Helper()
	if err := f.DraftPlan(text); err != nil {
		f.t.Fatal(err)
	}
	eventually(f.t, "the proposal", func() bool { d := f.snap().Draft; return d != nil && d.Status != snapshot.DraftWorking })
	return f.snap().Draft
}

func (f *fixture) file() string {
	raw, err := os.ReadFile(filepath.Join(f.repo, "kule.yaml"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		f.t.Fatal(err)
	}
	return string(raw)
}

func TestDraftBecomesTheFirstPlan(t *testing.T) {
	f := start(t, "")
	f.answers(proposal, nil)
	d := f.draft("add a login")
	if d.Status != snapshot.DraftReady || d.Phases[0].Tasks[1].Key != "1b" || d.Phases[0].Tasks[0].VerifyCmd != "go test ./login" {
		t.Fatalf("%+v", d)
	}
	if f.file() != "" || !f.run.did()() {
		t.Fatal("something happened before the user agreed")
	}
	if err := f.AcceptDraft(d.ID, true); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the first session", f.run.did("launch 1a"))
	s := f.snap()
	if s.Draft != nil || s.Problem != nil || s.Plan.Name != "login" || s.Plan.RunState != store.Running || len(s.Plan.PendingCommands) > 0 {
		t.Errorf("%+v", s.Plan)
	}
	if !strings.Contains(f.file(), "base: main") {
		t.Errorf("%s", f.file())
	}
	if err := f.AcceptDraft(d.ID, true); err == nil {
		t.Error("the proposal was accepted twice")
	}
}

func TestDraftJoinsAPlan(t *testing.T) {
	for name, trusted := range map[string]bool{"approved commands": true, "commands not approved yet": false} {
		t.Run(name, func(t *testing.T) {
			f := start(t, testPlan)
			if !trusted {
				f.edit(`verify: "true"`, `verify: "false"`)
			}
			f.answers(proposal, nil)
			d := f.draft("add a login")
			if err := f.AcceptDraft(d.ID, false); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(f.file(), "version: 1\nname: deneme\n") || f.view("3b").Needs[0] != "3a" {
				t.Errorf("%s", f.file())
			}
			s := f.snap()
			if (len(s.Plan.PendingCommands) == 0) != trusted || s.Plan.RunState != store.Idle {
				t.Errorf("%+v", s.Plan)
			}
		})
	}
}

func TestDraftIsChanged(t *testing.T) {
	f := start(t, testPlan)
	f.answers(proposal, nil)
	f.draft("add a login")
	f.answers(strings.Replace(proposal, "Endpoint", "Login endpoint", 1), nil)
	d := f.draft("a longer title")
	if d.Phases[0].Tasks[0].Title != "Login endpoint" || d.Request != "add a login\n\na longer title" {
		t.Fatalf("%+v", d)
	}
	if q := f.run.asked[1]; !strings.Contains(q, "add a login") || !strings.Contains(q, `"write it"`) || !strings.HasSuffix(q, "a longer title") {
		t.Errorf("%s", q)
	}
	// A change that fails leaves the proposal as it was.
	f.answers(`{"is_error":true,"result":"usage limit reached"}`, errors.New("exit 1"))
	d = f.draft("shorter")
	if d.Status != snapshot.DraftReady || !strings.Contains(d.Error, "usage limit reached") || d.Phases[0].Tasks[0].Title != "Login endpoint" {
		t.Fatalf("%+v", d)
	}
	// So does one that is given up.
	f.run.mu.Lock()
	f.run.answers = nil
	f.run.mu.Unlock()
	if err := f.DraftPlan("something else"); err != nil {
		t.Fatal(err)
	}
	if err := f.DraftPlan("again"); err == nil {
		t.Error("two requests at once")
	}
	working := f.snap().Draft
	if working.Status != snapshot.DraftWorking || len(working.Phases) != 1 {
		t.Fatalf("%+v", working)
	}
	if err := f.AcceptDraft(working.ID, true); err == nil {
		t.Error("accepted while it was being changed")
	}
	if err := f.DropDraft(working.ID); err != nil {
		t.Fatal(err)
	}
	if d = f.snap().Draft; d == nil || d.Status != snapshot.DraftReady {
		t.Fatalf("%+v", d)
	}
	if err := f.DropDraft(d.ID); err != nil || f.snap().Draft != nil {
		t.Errorf("%v %+v", err, f.snap().Draft)
	}
}

func TestDraftFails(t *testing.T) {
	f := start(t, testPlan)
	before := f.file()
	for name, printed := range map[string]string{
		"not logged in": `{"is_error":true,"result":"Not logged in"}`,
		"nothing":       "",
		"bad ids":       strings.Replace(proposal, `"id":"b"`, `"id":"a"`, 1),
	} {
		var err error
		if printed == "" {
			err = errors.New("claude is not installed")
		}
		f.answers(printed, err)
		if d := f.draft("add a login"); d.Status != snapshot.DraftFailed || d.Error == "" || d.Request != "add a login" {
			t.Errorf("%s: %+v", name, d)
		}
	}
	if f.file() != before {
		t.Error("the plan file changed")
	}
	if err := f.DraftPlan("  "); err == nil {
		t.Error("an empty request was taken")
	}
	write(t, filepath.Join(f.repo, "kule.yaml"), strings.Replace(testPlan, "version: 1", "version: 9", 1))
	if err := f.reloadIfChanged(); err != nil {
		t.Fatal(err)
	}
	if err := f.DraftPlan("more"); err == nil {
		t.Error("a broken plan was extended")
	}
}
