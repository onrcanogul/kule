package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/state"
)

const session = "11111111-aaaa-4aaa-8aaa-000000000001"

func load(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../testdata/hooks/claude", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestNormalizeSamples(t *testing.T) {
	want := map[string]state.Event{
		"session_start":           {Kind: state.SessionStarted},
		"user_prompt_submit":      {Kind: state.PromptSubmitted},
		"post_tool_use":           {Kind: state.ToolUsed, Tool: "Read", Summary: "Read"},
		"permission_request":      {Kind: state.PermissionRequested, Tool: "Bash", Summary: "touch \"b.txt\"", Question: "touch \"b.txt\""},
		"notification_permission": {Kind: state.PermissionRequested, Summary: "Claude needs your permission"},
		"notification_idle":       {Kind: state.TurnCompleted},
		"stop":                    {Kind: state.TurnCompleted, Message: "done"},
		"stop_failure":            {Kind: state.TurnCompleted, Summary: "rate_limit", Message: "API Error: Rate limit reached"},
		"interrupt":               {Kind: state.TurnCompleted},
		"session_end":             {Kind: state.SessionEnded},
	}
	files, err := filepath.Glob("../../../testdata/hooks/claude/*.json")
	if err != nil || len(files) != len(want) {
		t.Fatalf("%d samples, %d expectations (%v)", len(files), len(want), err)
	}
	for name, exp := range want {
		exp.AgentSession, exp.Cwd = session, "/work/shop-api"
		got, err := Adapter{}.Normalize(load(t, name))
		if err != nil || got != exp {
			t.Errorf("%s:\n got %+v %v\nwant %+v", name, got, err, exp)
		}
	}
}

func TestNormalizeVariants(t *testing.T) {
	for _, c := range []struct {
		name, raw string
		kind      state.Kind
	}{
		{"unknown event", `{"hook_event_name":"PreCompact"}`, state.Ignored},
		{"unknown notification", `{"hook_event_name":"Notification","notification_type":"auth_success"}`, state.Ignored},
		{"clear keeps the terminal", `{"hook_event_name":"SessionEnd","reason":"clear"}`, state.Ignored},
		{"resume keeps the terminal", `{"hook_event_name":"SessionEnd","reason":"resume"}`, state.Ignored},
		{"waiting for a subagent", `{"hook_event_name":"Stop","background_tasks":[{"type":"subagent"}]}`, state.ToolUsed},
		{"dev server in background", `{"hook_event_name":"Stop","background_tasks":[{"type":"shell"}]}`, state.TurnCompleted},
		{"done command without a connection", `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":" kulectl task done\n"}}`, state.DoneReported},
		{"done never reached", `{"hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":"go test ./... && kulectl task done"}}`, state.ToolUsed},
		{"done command", `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"kulectl task done"}}`, state.DoneReported},
	} {
		got, err := Adapter{}.Normalize([]byte(c.raw))
		if err != nil || got.Kind != c.kind {
			t.Errorf("%s: got %s %v", c.name, got.Kind, err)
		}
	}
	if _, err := (Adapter{}).Normalize([]byte("{")); err == nil {
		t.Error("broken payload accepted")
	}
}

func TestDecisions(t *testing.T) {
	a := Adapter{}
	if got := string(a.PermissionResponse(true, "x")); got != `{"hookSpecificOutput":{"decision":{"behavior":"allow"},"hookEventName":"PermissionRequest"}}` {
		t.Error(got)
	}
	if got := string(a.PermissionResponse(false, "olmaz")); !strings.Contains(got, `{"behavior":"deny","message":"olmaz"}`) {
		t.Error(got)
	}
	for tool, want := range map[string]bool{"Bash": true, "AskUserQuestion": false, "ExitPlanMode": false} {
		if a.CanDecide(state.Event{Tool: tool}) != want {
			t.Error(tool)
		}
	}
}

func TestHookConfig(t *testing.T) {
	got := string(Adapter{}.HookConfig("kulectl hook claude", 90))
	for _, want := range []string{
		`"PermissionRequest":[{"hooks":[{"type":"command","command":"kulectl hook claude --decide","timeout":90}]}]`,
		`"Stop":[{"hooks":[{"type":"command","command":"kulectl hook claude"}]},{"hooks":[{"type":"command","command":"kulectl hook claude --listen","timeout":86400,"asyncRewake":true}]}]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%s missing in %s", want, got)
		}
	}
}
