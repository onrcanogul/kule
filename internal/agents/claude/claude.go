// Package claude speaks Claude Code's hook and command line dialect.
// Reference: https://code.claude.com/docs/en/hooks
package claude

import (
	"path/filepath"
	"slices"
	"time"

	"kule/internal/agents/hookjson"
	"kule/internal/state"
)

type Adapter struct{}

func (Adapter) Name() string { return "claude" }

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
	case "PostToolUseFailure":
		return p.Failed(), nil
	case "PermissionRequest":
		return p.Make(state.PermissionRequested, p.Detail()), nil
	case "Notification":
		switch p.NotificationType {
		case "permission_prompt":
			// No tool name: PermissionRequest already described this one,
			// unless the prompt is about something that has no such hook.
			return p.Make(state.PermissionRequested, p.Message), nil
		case "idle_prompt": // the turn ended and its Stop never reached us
			return p.Make(state.TurnCompleted, ""), nil
		}
	case "Stop":
		if waitsForAgents(p) {
			return p.Make(state.ToolUsed, ""), nil
		}
		return p.Make(state.TurnCompleted, ""), nil
	case "StopFailure":
		return p.Make(state.TurnCompleted, p.Error), nil
	case "Interrupt":
		return p.Make(state.TurnCompleted, ""), nil
	case "SessionEnd":
		// /clear and /resume swap the conversation; the terminal stays open.
		if p.Reason != "clear" && p.Reason != "resume" {
			return p.Make(state.SessionEnded, ""), nil
		}
	}
	return p.Make(state.Ignored, p.Event), nil
}

// waitsForAgents reports a pause, not an end: background agents will wake the
// session up again. Background shells (a dev server, say) do not count.
func waitsForAgents(p hookjson.Payload) bool {
	for _, t := range p.BackgroundTasks {
		if slices.Contains([]string{"subagent", "workflow", "teammate", "cloud session"}, t.Type) {
			return true
		}
	}
	return false
}

// CanDecide reports whether a yes or no from kule answers the request. These
// two tools need an answer with content, so only the terminal can give it.
func (Adapter) CanDecide(ev state.Event) bool {
	return ev.Tool != "AskUserQuestion" && ev.Tool != "ExitPlanMode"
}

func (Adapter) PermissionResponse(allow bool, message string) []byte {
	return hookjson.Decision(allow, message)
}

// ListenArg makes the hook wait for a message instead of reporting an event,
// for at most ListenFor.
const (
	ListenArg = "--listen"
	ListenFor = 24 * time.Hour
)

// HookConfig is the "hooks" object for the settings file.
func (Adapter) HookConfig(command string, permissionTimeout int) []byte {
	hooks := []hookjson.Hook{{Event: "PermissionRequest", Args: " --decide", Timeout: permissionTimeout}}
	for _, event := range []string{
		"SessionStart", "UserPromptSubmit", "PostToolUse", "PostToolUseFailure", "Notification", "Stop", "StopFailure", "Interrupt", "SessionEnd",
	} {
		hooks = append(hooks, hookjson.Hook{Event: event})
	}
	// Waits next to an idle session for a message from the manager: after a
	// turn, and when the session is opened again.
	for _, event := range []string{"Stop", "SessionStart"} {
		hooks = append(hooks, hookjson.Hook{Event: event, Args: " " + ListenArg, Timeout: int(ListenFor.Seconds()), Wakes: true})
	}
	return hookjson.Config(command, hooks)
}

// UserHooks is false: each project and worktree gets its own.
func (Adapter) UserHooks() bool { return false }

// SettingsPath is where the hooks go: next to the project, not shared, unless
// the user asks for all projects.
func (Adapter) SettingsPath(home, project string, user bool) string {
	if user {
		return filepath.Join(home, ".claude", "settings.json")
	}
	return filepath.Join(project, ".claude", "settings.local.json")
}

// DefaultCommand opens an interactive session with a first prompt.
func (Adapter) DefaultCommand() []string { return []string{"claude", "{prompt}"} }
