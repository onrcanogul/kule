package codex

import (
	"encoding/json"
	"strings"
	"time"

	"kule/internal/i18n"
	"kule/internal/state"
)

// Programs are where Codex can be, best first. The ChatGPT app brings its own,
// which is kept up to date and signed in.
func (Adapter) Programs() []string {
	return []string{"/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex", "codex"}
}

// AskCommand continues a conversation, or starts one when thread is empty. The
// text comes on standard input. Codex can read files but change nothing, and
// kule's own hooks stay out of it.
// Reference: https://developers.openai.com/codex/noninteractive
func (Adapter) AskCommand(program, thread, dir, schemaFile string) []string {
	args := ask(program)
	if thread == "" {
		return append(args, "-C", dir, "--json", "--skip-git-repo-check", "--output-schema", schemaFile, "-")
	}
	return append(args, "resume", "--json", "--skip-git-repo-check", "--output-schema", schemaFile, thread, "-")
}

func ask(program string) []string {
	return []string{program, "exec", "--sandbox", "read-only", "--disable", "hooks", "--config", `approval_policy="never"`}
}

// CopyCommand asks in a copy of the conversation, which knows everything said
// so far and has an id of its own.
func (Adapter) CopyCommand(program, thread, schemaFile string) []string {
	return append(ask(program), "fork", "--json", "--skip-git-repo-check", "--output-schema", schemaFile, thread, "-")
}

// InUse tells whether the conversation could not be continued because it is
// open elsewhere, for example in the ChatGPT app: only one program may write.
func (Adapter) InUse(printed string, err error) bool {
	const mark = "already has an active writer"
	return strings.Contains(printed, mark) || err != nil && strings.Contains(err.Error(), mark)
}

// Answer takes the conversation's id and the last thing said out of what
// AskCommand printed, one JSON object per line.
func (Adapter) Answer(printed string) (thread, text string, err error) {
	failed := ""
	for line := range strings.Lines(printed) {
		var ev struct {
			Type     string `json:"type"`
			ThreadID string `json:"thread_id"`
			Message  string `json:"message"`
			Item     struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "thread.started":
			thread = ev.ThreadID
		case "item.completed":
			if ev.Item.Type == "agent_message" {
				text = ev.Item.Text
			}
		case "error":
			failed = ev.Message
		case "turn.failed":
			failed = ev.Error.Message
			text = ""
		}
	}
	if text != "" {
		return thread, text, nil
	}
	if failed != "" {
		return thread, "", i18n.Err("codex could not answer: %s", state.OneLine(failed, 300))
	}
	return thread, "", i18n.Err("codex did not answer")
}

// ListCommand and ListRequest ask Codex for the user's conversations. The
// answer is the line that contains ListMark; Codex has to be kept open until then.
func (Adapter) ListCommand(program string) []string { return []string{program, "app-server"} }

const ListMark = `"id":2,`

func (Adapter) ListRequest() string {
	return `{"id":1,"method":"initialize","params":{"clientInfo":{"name":"kule","title":"kule","version":"1"}}}
{"method":"initialized"}
{"id":2,"method":"thread/list","params":{"limit":40}}
`
}

// Conversation is one of the user's own.
type Conversation struct {
	ID   string
	Name string
	Dir  string
	At   time.Time
}

func (Adapter) Conversations(line string) ([]Conversation, error) {
	var res struct {
		Result struct {
			Data []struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Preview   string `json:"preview"`
				Cwd       string `json:"cwd"`
				UpdatedAt int64  `json:"updatedAt"`
			} `json:"data"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &res); err != nil {
		return nil, i18n.Err("codex did not answer")
	}
	if res.Error != nil {
		return nil, i18n.Err("codex could not answer: %s", state.OneLine(res.Error.Message, 300))
	}
	out := []Conversation{}
	for _, x := range res.Result.Data {
		name := x.Name
		if name == "" {
			name = x.Preview
		}
		out = append(out, Conversation{ID: x.ID, Name: state.OneLine(name, 80), Dir: x.Cwd, At: time.Unix(x.UpdatedAt, 0)})
	}
	return out, nil
}
