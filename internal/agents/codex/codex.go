// Package codex speaks Codex's hook and command line dialect.
// Reference: https://developers.openai.com/codex/hooks
package codex

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"kule/internal/agents/hookjson"
	"kule/internal/state"
)

type Adapter struct{}

func (Adapter) Name() string { return "codex" }

// Listing is empty: Codex sessions are known from their hooks only.
func (Adapter) Listing(string, func(...string) (string, error)) ([]state.Listed, error) {
	return nil, nil
}

// Detail is empty and Link too: Codex sessions are only known by their hooks.
func (Adapter) Detail(string, string) (state.SessionDetail, error) {
	return state.SessionDetail{Steps: []state.Step{}}, nil
}

func (Adapter) Link(string, string) string { return "" }

// Normalize translates one hook payload.
func (Adapter) Normalize(raw []byte) (state.Event, error) {
	p, err := hookjson.Decode(raw)
	if err != nil {
		return state.Event{}, err
	}
	switch p.Event {
	case "SessionStart":
		return p.Make(state.SessionStarted, ""), nil
	case "UserPromptSubmit":
		return p.Make(state.PromptSubmitted, ""), nil
	case "PostToolUse":
		return p.Tool(), nil
	case "PermissionRequest":
		return p.Make(state.PermissionRequested, detail(p)), nil
	case "Stop", "Interrupt":
		return p.Make(state.TurnCompleted, ""), nil
	case "SessionEnd":
		return p.Make(state.SessionEnded, ""), nil
	}
	return p.Make(state.Ignored, p.Event), nil
}

var patchedFile = regexp.MustCompile(`(?m)^\*\*\* (?:Add|Update|Delete) File: (.+)$`)

// detail is the command, or for a patch the files it touches.
func detail(p hookjson.Payload) string {
	text := p.Detail()
	var files []string
	for _, m := range patchedFile.FindAllStringSubmatch(text, -1) {
		files = append(files, strings.TrimSpace(m[1]))
	}
	if len(files) > 0 {
		return strings.Join(files, ", ")
	}
	return text
}

// CanDecide reports whether a yes or no from kule answers the request.
func (Adapter) CanDecide(state.Event) bool { return true }

// PermissionResponse answers a request. When several hooks answer, Codex lets
// any deny win, so an allow from kule never overrides the user's own hooks.
func (Adapter) PermissionResponse(allow bool, message string) []byte {
	return hookjson.Decision(allow, message)
}

// HookConfig is the "hooks" object for hooks.json.
func (Adapter) HookConfig(command string, permissionTimeout int) []byte {
	hooks := []hookjson.Hook{{Event: "PermissionRequest", Args: " --decide", Timeout: permissionTimeout}}
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "Stop", "Interrupt", "SessionEnd"} {
		hooks = append(hooks, hookjson.Hook{Event: event})
	}
	return hookjson.Config(command, hooks)
}

// UserHooks is true, see SettingsPath.
func (Adapter) UserHooks() bool { return true }

// SettingsPath prefers the user level: trust is given once per hook file, and
// a file per worktree would need it every time.
func (Adapter) SettingsPath(home, project string, user bool) string {
	if !user {
		return filepath.Join(project, ".codex", "hooks.json")
	}
	dir := os.Getenv("CODEX_HOME")
	if dir == "" {
		dir = filepath.Join(home, ".codex")
	}
	return filepath.Join(dir, "hooks.json")
}

// DefaultCommand opens an interactive session with a first prompt. The shared
// background server would run every session's hooks with the environment of the
// first one, so KULE_TASK_ID would name the wrong task.
func (Adapter) DefaultCommand() []string { return []string{"codex", "--no-daemon", "{prompt}"} }
