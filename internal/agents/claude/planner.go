package claude

import (
	"encoding/json"

	"kule/internal/i18n"
	"kule/internal/state"
)

// plannerName marks the run in Claude's own session list, which calls it
// interactive like any other.
const plannerName = "kule-planner"

// PlanCommand asks once and ends. The request comes on standard input. Claude
// can only read files; hooks, plugins and MCP servers stay out of it, and no
// session is kept. Reference: https://code.claude.com/docs/en/cli-reference
func (Adapter) PlanCommand(schema string) []string {
	return []string{
		"claude", "--print", "--safe-mode", "--tools", "Read,Glob,Grep", "--permission-mode", "dontAsk",
		"--no-session-persistence", "--name", plannerName, "--output-format", "json", "--json-schema", schema,
	}
}

// PlanAnswer takes the answer out of what PlanCommand printed. A failed run
// says why in the same place.
func (Adapter) PlanAnswer(printed string) ([]byte, error) {
	var out struct {
		IsError    bool            `json:"is_error"`
		Result     string          `json:"result"`
		Structured json.RawMessage `json:"structured_output"`
	}
	if err := json.Unmarshal([]byte(printed), &out); err != nil {
		return nil, i18n.Err("claude did not answer in the expected form")
	}
	if out.IsError {
		return nil, i18n.Err("claude could not answer: %s", state.OneLine(out.Result, 300))
	}
	if len(out.Structured) > 0 && string(out.Structured) != "null" {
		return out.Structured, nil
	}
	return []byte(out.Result), nil
}
