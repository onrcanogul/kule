package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/state"
)

const session = "22222222-bbbb-4bbb-8bbb-000000000001"

func load(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../testdata/hooks/codex", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestNormalizeSamples(t *testing.T) {
	want := map[string]state.Event{
		"session_start":      {Kind: state.SessionStarted},
		"user_prompt_submit": {Kind: state.PromptSubmitted},
		"post_tool_use":      {Kind: state.ToolUsed, Tool: "Bash", Summary: "Bash"},
		"permission_request": {Kind: state.PermissionRequested, Tool: "Bash", Summary: "docker compose up -d postgres",
			Question: "docker compose up -d postgres\nsandbox_permissions: require_escalated"},
		"stop":        {Kind: state.TurnCompleted, Message: "bitti: dosya okundu"},
		"interrupt":   {Kind: state.TurnCompleted},
		"session_end": {Kind: state.SessionEnded},
	}
	files, err := filepath.Glob("../../../testdata/hooks/codex/*.json")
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
	for raw, kind := range map[string]state.Kind{
		`{"hook_event_name":"PreModelRequest"}`: state.Ignored,
		`{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"kulectl task done"}}`: state.DoneReported,
	} {
		got, err := Adapter{}.Normalize([]byte(raw))
		if err != nil || got.Kind != kind {
			t.Errorf("%s: got %s %v", raw, got.Kind, err)
		}
	}
}

func TestDecisionsAndPaths(t *testing.T) {
	a := Adapter{}
	if got := string(a.PermissionResponse(false, "olmaz")); !strings.Contains(got, `"behavior":"deny","message":"olmaz"`) {
		t.Error(got)
	}
	t.Setenv("CODEX_HOME", "")
	if got := a.SettingsPath("/h", "/p", true); got != "/h/.codex/hooks.json" {
		t.Error(got)
	}
	t.Setenv("CODEX_HOME", "/c")
	if got := a.SettingsPath("/h", "/p", true); got != "/c/hooks.json" {
		t.Error(got)
	}
	if got := a.SettingsPath("/h", "/p", false); got != "/p/.codex/hooks.json" {
		t.Error(got)
	}
	if got := string(a.HookConfig("kulectl hook codex", 90)); !strings.Contains(got, `"command":"kulectl hook codex --decide","timeout":90`) {
		t.Error(got)
	}
}

func TestPermissionDetail(t *testing.T) {
	for want, input := range map[string]string{
		"a.go, b/c.go": `{"command":"*** Begin Patch\n*** Update File: a.go\n@@\n-x\n+y\n*** Add File: b/c.go\n+z\n*** End Patch"}`,
		"ls -la":       `{"command":["ls","-la"]}`,
		"apply_patch":  `{}`,
	} {
		ev, err := Adapter{}.Normalize([]byte(`{"hook_event_name":"PermissionRequest","session_id":"s","tool_name":"apply_patch","tool_input":` + input + `}`))
		if err != nil || ev.Summary != want {
			t.Errorf("got %q, want %q (%v)", ev.Summary, want, err)
		}
	}
}
