package claude

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"kule/internal/state"
)

const (
	tailBytes   = 4 << 20 // of a transcript; some are hundreds of megabytes
	promptRunes = 1500
	replyRunes  = 4000
)

var (
	sessionID = regexp.MustCompile(`^[0-9a-fA-F-]{8,64}$`)
	hostID    = regexp.MustCompile(`^local_[0-9a-fA-F-]+$`)
)

// Link opens a session in the desktop app. It is empty for a session the app
// does not have, such as one in a terminal.
func (Adapter) Link(home, id string) string {
	for _, r := range desktop.read(recordsDir(home)) {
		if r.AgentSession == id && hostID.MatchString(r.Host) {
			return "claude://claude.ai/epitaxy/" + r.Host
		}
	}
	return ""
}

// Detail reads the end of a session's transcript: what was asked, what Claude
// answered and its task list. Lines it does not understand are skipped.
func (Adapter) Detail(home, id string) (state.SessionDetail, error) {
	d := state.SessionDetail{Steps: []state.Step{}}
	if !sessionID.MatchString(id) {
		return d, nil
	}
	paths, _ := filepath.Glob(filepath.Join(home, ".claude/projects/*", id+".jsonl")) // the pattern is well formed
	if len(paths) == 0 {
		return d, nil
	}
	raw, err := tail(paths[0], tailBytes)
	if err != nil {
		return d, err
	}
	for line := range bytes.Lines(raw) {
		readLine(&d, line)
	}
	return d, nil
}

// tail returns the last whole lines of a file.
func tail(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	start := max(0, info.Size()-limit)
	raw, err := io.ReadAll(io.NewSectionReader(f, start, info.Size()-start))
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if start > 0 {
		_, raw, _ = bytes.Cut(raw, []byte("\n"))
	}
	return raw, nil
}

type block struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

func readLine(d *state.SessionDetail, line []byte) {
	var l struct {
		Type       string `json:"type"`
		LastPrompt string `json:"lastPrompt"`
		Branch     string `json:"gitBranch"`
		Timestamp  string `json:"timestamp"`
		Sidechain  bool   `json:"isSidechain"`
		Meta       bool   `json:"isMeta"`
		Summary    bool   `json:"isCompactSummary"`
		Origin     *struct {
			Kind string `json:"kind"`
		} `json:"origin"`
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &l) != nil || l.Sidechain {
		return
	}
	if l.Branch != "" {
		d.Branch = l.Branch
	}
	var blocks []block
	var text string
	if json.Unmarshal(l.Message.Content, &text) != nil && json.Unmarshal(l.Message.Content, &blocks) == nil {
		var parts []string
		for _, b := range blocks {
			if b.Type == "text" {
				parts = append(parts, b.Text)
			}
		}
		text = strings.Join(parts, "\n")
	}
	text = strings.TrimSpace(text)
	switch l.Type {
	case "last-prompt":
		if d.Prompt == "" && typed(l.LastPrompt) {
			d.Prompt = clip(l.LastPrompt, promptRunes)
		}
	case "user":
		if human := l.Origin != nil && l.Origin.Kind == "human"; human && text != "" || l.Origin == nil && !l.Meta && !l.Summary && typed(text) {
			d.Prompt, d.PromptAt = clip(text, promptRunes), stamp(l.Timestamp)
			d.Ask, d.Recap = "", ""
		} else if text != "" && !l.Meta && !l.Summary {
			d.Recap = "" // a new turn, but nobody answered the question
		}
	case "assistant":
		if text != "" {
			d.Reply, d.ReplyAt = clip(text, replyRunes), stamp(l.Timestamp)
		}
		for _, b := range blocks {
			if b.Type == "tool_use" {
				useTool(d, b)
			}
		}
	}
}

// typed tells the user's own words from what the harness sends in their name.
func typed(text string) bool {
	text = strings.TrimSpace(text)
	return text != "" && !strings.HasPrefix(text, "<") && !strings.HasPrefix(text, "This session is being continued")
}

func useTool(d *state.SessionDetail, b block) {
	var in struct {
		Description string `json:"description"`
		Command     string `json:"command"`
		FilePath    string `json:"file_path"`
		Todos       []step `json:"todos"`
		Items       []step `json:"items"`
		Advance     bool   `json:"advance"`
		Done        []int  `json:"done"`
		Start       int    `json:"start"`
		Ask         string `json:"ask"`
		Recap       string `json:"recap"`
	}
	_ = json.Unmarshal(b.Input, &in) // a tool with other fields has nothing to show
	switch {
	case b.Name == "TodoWrite":
		d.Steps = steps(in.Todos)
	case strings.HasSuffix(b.Name, "__update_plan"):
		if len(in.Items) > 0 {
			d.Steps = steps(in.Items)
		}
		if in.Advance {
			advance(d.Steps)
		}
		for _, n := range in.Done {
			mark(d.Steps, n, state.StepDone)
		}
		mark(d.Steps, in.Start, state.StepActive)
	case strings.HasSuffix(b.Name, "__wrap_up"):
		d.Ask, d.Recap = clip(in.Ask, promptRunes), clip(in.Recap, promptRunes)
		for i := range d.Steps {
			d.Steps[i].Status = state.StepDone
		}
	default:
		name := b.Name[strings.LastIndex(b.Name, "__")+1:]
		name = strings.TrimPrefix(name, "_")
		for _, s := range []string{in.Description, in.FilePath, in.Command} {
			if s != "" {
				name += ": " + s
				break
			}
		}
		d.Activity = state.OneLine(name, 200)
	}
}

type step struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

func steps(in []step) []state.Step {
	out := make([]state.Step, 0, len(in))
	for _, s := range in {
		status := state.StepPending
		switch s.Status {
		case "completed":
			status = state.StepDone
		case "in_progress":
			status = state.StepActive
		}
		out = append(out, state.Step{Text: state.OneLine(s.Content, 300), Status: status})
	}
	return out
}

func advance(list []state.Step) {
	for i := range list {
		if list[i].Status == state.StepActive {
			list[i].Status = state.StepDone
		}
	}
	for i := range list {
		if list[i].Status == state.StepPending {
			list[i].Status = state.StepActive
			return
		}
	}
}

func mark(list []state.Step, n int, status string) {
	if n >= 1 && n <= len(list) {
		list[n-1].Status = status
	}
}

func clip(s string, limit int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= limit {
		return string(r)
	}
	return strings.TrimSpace(string(r[:limit])) + "…"
}

func stamp(s string) string {
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}
