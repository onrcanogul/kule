package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/snapshot"
	"kule/internal/store"
	"kule/internal/worksheet"
)

// managerSays has the manager give these answers one after the other, and keeps
// what it was asked.
func managerSays(t *testing.T, list ...string) (*fixture, store.Session, chan string) {
	t.Helper()
	questions := make(chan string, 20)
	next := make(chan string, len(list))
	for _, a := range list {
		next <- a
	}
	f, x := managedBy(t, func(q string) (string, error) {
		questions <- q
		select {
		case a := <-next:
			return a, nil
		default:
			return `{"note":"","messages":[],"decisions":[],"work":[]}`, nil
		}
	})
	return f, x, questions
}

func TestDecisionsAreKeptAndTold(t *testing.T) {
	f, x, questions := managerSays(t,
		`{"note":"","messages":[],"decisions":[{"text":"The app store waits until spring.","why":"Web first.","replaces":""}]}`,
		`{"note":"","messages":[],"decisions":[{"text":"The app store comes first.","why":"the web shop is done.","replaces":"d1"},{"text":"The app store comes first.","why":"","replaces":""},{"text":"No new colors.","why":"","replaces":"d99"}]}`,
	)
	if err := f.ConnectManager("t1", "gm", "go on", ""); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, "the log is new") {
		t.Errorf("%s", q)
	}
	f.settled()
	if err := f.AddDecision("  The name is\nBlue Shop. "); err != nil {
		t.Fatal(err)
	}
	f.ends(x.ID, "the web shop is done")
	q := <-questions
	for _, want := range []string{"- d1 | ", "by you | The app store waits until spring. | because: Web first.", "- d2 | ", "by the user | The name is Blue Shop.\n"} {
		if !strings.Contains(q, want) {
			t.Errorf("%q is missing in\n%s", want, q)
		}
	}
	f.settled()
	got := f.snap().Decisions
	if len(got) != 4 || got[0].Status != snapshot.DecisionChanged || got[0].ReplacedBy != 3 || got[1].By != snapshot.ByUser || got[2].Text != "The app store comes first." || got[3].Status != snapshot.DecisionHolds {
		t.Fatalf("%+v", got)
	}
	if err := f.TakeBackDecision(2, true); err != nil {
		t.Fatal(err)
	}
	if err := f.TakeBackDecision(1, false); err != nil { // was changed and stays so
		t.Fatal(err)
	}
	got = f.snap().Decisions
	if got[1].Status != snapshot.DecisionTakenBack || got[0].Status != snapshot.DecisionChanged {
		t.Errorf("%+v", got)
	}
	text, err := f.DecisionsFile()
	if err != nil || !strings.Contains(text, "→ d3") || !strings.Contains(text, "## no longer hold") {
		t.Errorf("%v\n%s", err, text)
	}
	// Another manager gets what holds, and only that.
	if err := f.ConnectManager("t2", "new", "take over", ""); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, "The app store comes first.") || strings.Contains(q, "The app store waits until spring.") || strings.Contains(q, "Blue Shop") {
		t.Errorf("%s", q)
	}
	if err := f.TakeBackDecision(2, false); err != nil {
		t.Fatal(err)
	}
	if got := f.snap().Decisions; got[1].Status != snapshot.DecisionHolds {
		t.Errorf("%+v", got[1])
	}
}

func TestKuleKeepsItsWorkSheet(t *testing.T) {
	f, x, questions := managerSays(t,
		`{"note":"","messages":[],"decisions":[{"text":"Menu first.","why":"","replaces":""}],"work":[{"id":"","area":"ui","title":"Main menu","status":"in progress","priority":"high","depends":"","note":"started"},{"id":"","area":"net","title":"Sync","status":"planned","priority":"","depends":"W-001","note":""}]}`,
		`{"note":"","messages":[],"decisions":[],"work":[{"id":"W-001","area":"","title":"","status":"done","priority":"","depends":"","note":"40 tests pass"}]}`,
	)
	if err := f.UseWorkSheet(""); err != nil {
		t.Fatal(err)
	}
	view := f.snap().WorkSheet
	path := filepath.Join(f.repo, view.Name)
	if !view.Own || view.Name == "" || view.Total != 0 || view.Error != "" {
		t.Fatalf("%+v", view)
	}
	if err := f.ConnectManager("t1", "gm", "go on", ""); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, workRulesNew) || !strings.Contains(q, workRulesOwn) {
		t.Errorf("%s", q)
	}
	f.settled()
	if view := f.snap().WorkSheet; view.Total != 2 || view.Open != 2 {
		t.Fatalf("%+v", view)
	}
	f.ends(x.ID, "the menu is there, 40 tests pass")
	if q := <-questions; !strings.Contains(q, "- W-001 | in progress | high | Main menu | area: ui") {
		t.Errorf("%s", q)
	}
	f.settled()
	f.ends(x.ID, "nothing new")
	q := <-questions
	open, news, _ := strings.Cut(q, "New or changed since your last answer, in full:")
	if strings.Contains(open, "Main menu") || !strings.Contains(open, "- W-002 | planned | Sync") || !strings.Contains(news, "40 tests pass") || strings.Contains(news, "- W-002") {
		t.Errorf("%s", q)
	}
	f.settled()

	// A lost file comes back with everything in it.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if view := f.snap().WorkSheet; view.Error == "" {
		t.Errorf("%+v", view)
	}
	if err := f.UseWorkSheet(""); err != nil {
		t.Fatal(err)
	}
	items, err := worksheet.Read(path)
	if err != nil || len(items) != 2 || !items[0].Closed || !strings.Contains(items[0].Rest, "40 tests pass") {
		t.Errorf("%v %+v", err, items)
	}
}

func TestWorkWaitsWhileTheFileIsOpen(t *testing.T) {
	f, _, _ := managerSays(t)
	if err := f.UseWorkSheet(""); err != nil {
		t.Fatal(err)
	}
	p, _ := f.following()
	name := f.snap().WorkSheet.Name
	lock := filepath.Join(f.repo, "~$"+name)
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.logWork(p.ID, []managerWork{{Title: "Menu", Status: "done"}}); err != nil {
		t.Fatal(err)
	}
	if view := f.snap().WorkSheet; view.Total != 0 || view.Error != worksheet.ErrBusy.Error() {
		t.Errorf("%+v", view)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	f.keepSheets()
	if view := f.snap().WorkSheet; view.Total != 1 || view.Error != "" {
		t.Errorf("%+v", view)
	}
	before, _ := os.Stat(filepath.Join(f.repo, name))
	f.sheets = map[int64]*sheetState{} // as after a restart
	f.snap()
	f.keepSheets()
	if after, _ := os.Stat(filepath.Join(f.repo, name)); !after.ModTime().Equal(before.ModTime()) {
		t.Error("a start changed the file")
	}
}

func TestWorkSheetOfTheSessionsIsOnlyRead(t *testing.T) {
	f, x, questions := managerSays(t, `{"note":"","messages":[],"work":[{"title":"Mine","status":"done"}]}`)
	raw, err := os.ReadFile("../../testdata/worksheet.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.repo, "plan.xlsx")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if view := f.snap().WorkSheet; len(view.Found) != 1 || view.Found[0] != "plan.xlsx" {
		t.Fatalf("%+v", view)
	}
	for _, name := range []string{"../plan.xlsx", "none.xlsx"} {
		if f.UseWorkSheet(name) == nil {
			t.Errorf("%s was taken", name)
		}
	}
	if err := f.UseWorkSheet("plan.xlsx"); err != nil {
		t.Fatal(err)
	}
	if err := f.ConnectManager("t1", "gm", "go on", ""); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, workRulesTheirs) || strings.Contains(q, workRulesOwn) || !strings.Contains(q, "- T-2 | Bekliyor | Yüksek | Ödeme sayfası") {
		t.Errorf("%s", q)
	}
	f.settled()
	f.ends(x.ID, "done")
	<-questions
	f.settled()
	if now, _ := os.ReadFile(path); string(now) != string(raw) {
		t.Error("the file was changed")
	}
	if err := f.DropWorkSheet(); err != nil || f.snap().WorkSheet.Name != "" {
		t.Error(err)
	}
}

func TestSchemaAsksForEverything(t *testing.T) {
	// Codex only takes a schema that requires every property.
	var check func(name string, v any)
	check = func(name string, v any) {
		m, _ := v.(map[string]any)
		if props, ok := m["properties"].(map[string]any); ok {
			if required, _ := m["required"].([]any); len(required) != len(props) || m["additionalProperties"] != false {
				t.Errorf("%s: %v", name, m["required"])
			}
			for k, p := range props {
				check(k, p)
			}
		}
		if items, ok := m["items"]; ok {
			check(name+"[]", items)
		}
	}
	var schema any
	if err := json.Unmarshal([]byte(managerSchema), &schema); err != nil {
		t.Fatal(err)
	}
	check("answer", schema)
	if _, ok := findAnswer(webRules); !ok {
		t.Error("the example in the rules for a web chat is not an answer")
	}
}
