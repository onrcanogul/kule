// Package agents is the registry of supported coding agents.
package agents

import (
	"slices"
	"strings"

	"kule/internal/agents/claude"
	"kule/internal/agents/codex"
	"kule/internal/state"
)

// Adapter hides everything that differs between agents.
type Adapter interface {
	Name() string
	// Normalize turns a raw hook payload into a common event. Events kule does
	// not know become state.Ignored; only unreadable payloads are errors.
	Normalize(raw []byte) (state.Event, error)
	// Listing returns the sessions the agent itself knows of. run calls a
	// program found on the user's PATH. With an error the list may be partial.
	Listing(home string, run func(args ...string) (string, error)) ([]state.Listed, error)
	// Detail reads what the agent recorded about one of its sessions.
	Detail(home, id string) (state.SessionDetail, error)
	// Link is an address that opens a session in the agent's own app, or empty.
	Link(home, id string) string
	// CanDecide reports whether allow or deny fully answers the request.
	CanDecide(ev state.Event) bool
	// PermissionResponse is the hook output that carries a decision.
	PermissionResponse(allow bool, message string) []byte
	// HookConfig is the "hooks" object of the agent's settings file. command
	// is the hook command line; permissionTimeout is in seconds.
	HookConfig(command string, permissionTimeout int) []byte
	// UserHooks reports whether hooks belong in the user's own settings by
	// default (V-05 in docs/07-decisions.md), not next to the project.
	UserHooks() bool
	SettingsPath(home, project string, user bool) string
	// DefaultCommand is the argument list that opens an interactive session;
	// "{prompt}" stands for the first prompt.
	DefaultCommand() []string
}

// All lists the adapters by name.
var All = map[string]Adapter{
	claude.Adapter{}.Name(): claude.Adapter{},
	codex.Adapter{}.Name():  codex.Adapter{},
}

// Planner is the agent that splits a request into tasks (K-38).
var Planner = claude.Adapter{}

// Manager is the agent that decides what the user's sessions do next (K-39).
var Manager = codex.Adapter{}

// ManagerListMark is part of the line that answers its ListRequest.
const ManagerListMark = codex.ListMark

// Conversation is one the user has with the manager's agent.
type Conversation = codex.Conversation

// Names lists the agent names in order.
func Names() []string {
	names := make([]string, 0, len(All))
	for name := range All {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

const promptMark = "{prompt}"

// Command fills the prompt into an argument template. The prompt stays one
// argument, so nothing in it is ever read by a shell. A template without the
// mark gets the prompt as its last argument.
func Command(a Adapter, template []string, prompt string) []string {
	if len(template) == 0 {
		template = a.DefaultCommand()
	}
	out := make([]string, 0, len(template)+1)
	found := false
	for _, arg := range template {
		found = found || strings.Contains(arg, promptMark)
		out = append(out, strings.ReplaceAll(arg, promptMark, prompt))
	}
	if !found {
		out = append(out, prompt)
	}
	return out
}
