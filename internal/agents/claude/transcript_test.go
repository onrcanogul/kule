package claude

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kule/internal/state"
)

func TestDetail(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".claude/projects/-p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	const id = "11111111-aaaa"
	path := filepath.Join(dir, id+".jsonl")
	put := func(lines ...string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want state.SessionDetail) {
		t.Helper()
		got, err := Adapter{}.Detail(home, id)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%v\ngot  %+v\nwant %+v", err, got, want)
		}
	}
	prompt := `{"type":"user","timestamp":"2026-12-27T13:00:00.5Z","gitBranch":"main","origin":{"kind":"human"},"message":{"content":"Lobiyi ekle"}}`
	plan := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__ccd_turn__update_plan","input":{"items":[{"content":"Look","status":"in_progress"},{"content":"Write","status":"pending"},{"content":"Dene","status":"pending"}]}}]}}`
	put(prompt, plan,
		`{"type":"user","origin":{"kind":"task-notification"},"message":{"content":"<task-notification>"}}`,
		`{"type":"user","message":{"content":"<system-reminder>x"}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"x"}]}}`,
		`{"type":"assistant","isSidechain":true,"message":{"content":[{"type":"text","text":"alt agent"}]}}`,
		`not json`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__ccd_turn__update_plan","input":{"advance":true}}]}}`,
		`{"type":"assistant","timestamp":"2026-12-27T13:05:00Z","message":{"content":[{"type":"text","text":"Bitiyor."},{"type":"tool_use","name":"Bash","input":{"command":"make","description":"Build it"}}]}}`,
	)
	want := state.SessionDetail{
		Branch: "main", Prompt: "Lobiyi ekle", PromptAt: "2026-12-27T13:00:00Z", Reply: "Bitiyor.", ReplyAt: "2026-12-27T13:05:00Z", Activity: "Bash: Build it",
		Steps: []state.Step{{Text: "Look", Status: state.StepDone}, {Text: "Write", Status: state.StepActive}, {Text: "Dene", Status: state.StepPending}},
	}
	check(want)

	put(plan, `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__ccd_turn__update_plan","input":{"done":[1,9],"start":3}},{"type":"tool_use","name":"mcp__UnityMCP__run_tests","input":{}}]}}`)
	check(state.SessionDetail{Activity: "run_tests", Steps: []state.Step{{Text: "Look", Status: state.StepDone}, {Text: "Write", Status: state.StepPending}, {Text: "Dene", Status: state.StepActive}}})

	put(prompt, `{"type":"user","message":{"content":"`+strings.Repeat("x", tailBytes)+`"}}`, `{"type":"last-prompt","lastPrompt":"Sonra"}`)
	check(state.SessionDetail{Prompt: "Sonra", Steps: []state.Step{}})

	wrap := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"mcp__ccd_turn__wrap_up","input":{"recap":"Hazır.","ask":"Push edeyim mi?"}}]}}`
	put(wrap)
	check(state.SessionDetail{Recap: "Hazır.", Ask: "Push edeyim mi?", Steps: []state.Step{}})
	put(wrap, `{"type":"user","origin":{"kind":"task-notification"},"message":{"content":"<task-notification>"}}`)
	check(state.SessionDetail{Ask: "Push edeyim mi?", Steps: []state.Step{}}) // the user has not answered yet
	put(wrap, `{"type":"user","origin":{"kind":"human"},"message":{"content":"Evet"}}`)
	check(state.SessionDetail{Prompt: "Evet", Steps: []state.Step{}})

	for _, unknown := range []string{"22222222-bbbb", "../../../etc/passwd", "*"} {
		if d, err := (Adapter{}).Detail(home, unknown); err != nil || d.Prompt != "" {
			t.Errorf("%s: %v %+v", unknown, err, d)
		}
	}
}

func TestLink(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(recordsDir(home), "a/b")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "local_12-ab.json"), []byte(`{"cliSessionId":"s1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := (Adapter{}).Link(home, "s1"); got != "claude://claude.ai/epitaxy/local_12-ab" {
		t.Error(got)
	}
	if got := (Adapter{}).Link(home, "s2"); got != "" {
		t.Error(got)
	}
}
