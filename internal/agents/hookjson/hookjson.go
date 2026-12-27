// Package hookjson decodes and builds the JSON that Claude Code and Codex
// hooks have in common. Everything specific to one agent stays in its adapter.
package hookjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"kule/internal/state"
)

// Payload is the part of a hook payload kule reads.
type Payload struct {
	SessionID        string          `json:"session_id"`
	Cwd              string          `json:"cwd"`
	Event            string          `json:"hook_event_name"`
	Reason           string          `json:"reason"`
	ToolName         string          `json:"tool_name"`
	ToolInput        json.RawMessage `json:"tool_input"`
	LastMessage      string          `json:"last_assistant_message"`
	NotificationType string          `json:"notification_type"`
	Message          string          `json:"message"`
	Error            string          `json:"error"`
	BackgroundTasks  []struct {
		Type string `json:"type"`
	} `json:"background_tasks"`
}

func Decode(raw []byte) (Payload, error) {
	var p Payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, err
	}
	if p.Event == "" {
		return p, errors.New("hook_event_name missing")
	}
	return p, nil
}

// Make builds a normalized event of the given kind from the payload.
func (p Payload) Make(kind state.Kind, summary string) state.Event {
	ev := state.Event{Kind: kind, AgentSession: p.SessionID, Cwd: p.Cwd, Tool: p.ToolName, Summary: OneLine(summary)}
	if kind == state.TurnCompleted {
		ev.Message = p.LastMessage
	}
	return ev
}

// Tool builds the event for a finished tool call. An agent that ran
// "kulectl task done" has reported completion: the command itself may be
// unable to reach kule from inside the agent's sandbox, the hook always can.
func (p Payload) Tool() state.Event {
	if ReportsDone(p.command()) {
		return p.Make(state.DoneReported, "")
	}
	return p.Make(state.ToolUsed, p.ToolName)
}

var doneCommand = regexp.MustCompile(`(?:^|[;&|\n(])\s*(?:\S*/)?kulectl task done(?:\s|$|[;&|)])`)

// ReportsDone reports whether a shell command runs "kulectl task done".
func ReportsDone(command string) bool { return doneCommand.MatchString(command) }

func (p Payload) input() map[string]json.RawMessage {
	var in map[string]json.RawMessage
	if json.Unmarshal(p.ToolInput, &in) != nil {
		return nil
	}
	return in
}

func (p Payload) command() string { return text(p.input()["command"]) }

// Detail is the one line that says what a tool wants to do: the command, or
// the file, or whatever single text the input holds.
func (p Payload) Detail() string {
	in := p.input()
	for _, key := range []string{"command", "file_path", "notebook_path", "path", "url", "query", "pattern", "description"} {
		if s := text(in[key]); s != "" {
			return s
		}
	}
	return p.ToolName
}

func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var list []string // some tools take the command as an argument list
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, " ")
	}
	return ""
}

const maxLine = 300

// OneLine folds whitespace and cuts very long text.
func OneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxLine {
		return string(r[:maxLine-1]) + "…"
	}
	return s
}

// Decision is the stdout of a PermissionRequest hook that decided.
func Decision(allow bool, message string) []byte {
	type decision struct {
		Behavior string `json:"behavior"`
		Message  string `json:"message,omitempty"`
	}
	d := decision{Behavior: "allow"}
	if !allow {
		d = decision{Behavior: "deny", Message: message}
	}
	return encode(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PermissionRequest", "decision": d}})
}

// Hook is one event kule listens to.
type Hook struct {
	Event   string
	Args    string // appended to the command
	Timeout int    // seconds; zero keeps the agent's default
}

// Config renders the "hooks" object of a settings file.
func Config(command string, hooks []Hook) []byte {
	type handler struct {
		Type    string `json:"type"`
		Command string `json:"command"`
		Timeout int    `json:"timeout,omitempty"`
	}
	type group struct {
		Hooks []handler `json:"hooks"`
	}
	out := map[string][]group{}
	for _, h := range hooks {
		out[h.Event] = []group{{[]handler{{"command", command + h.Args, h.Timeout}}}}
	}
	return encode(out)
}

func encode(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil { // only strings, ints and maps of them
		panic(err)
	}
	return bytes.TrimSpace(buf.Bytes())
}
