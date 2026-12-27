package hookjson

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReportsDone(t *testing.T) {
	for command, want := range map[string]bool{
		"kulectl task done":                          true,
		"  kulectl task done\n":                      true,
		"go test ./... && kulectl task done":         true,
		"/Applications/kule.app/x/kulectl task done": true,
		"cd a; kulectl task done; ls":                true,
		"kulectl task done2":                         false,
		"echo kulectl task done":                     false,
		`git commit -m "run kulectl task done"`:      false,
		"kulectl status":                             false,
		"":                                           false,
	} {
		if got := ReportsDone(command); got != want {
			t.Errorf("%q: got %v", command, got)
		}
	}
}

func TestDetail(t *testing.T) {
	for _, c := range []struct{ tool, input, want string }{
		{"Bash", `{"command":"docker compose up","description":"start"}`, "docker compose up"},
		{"shell", `{"command":["git","push"]}`, "git push"},
		{"Write", `{"file_path":"/a/b.go","content":"x"}`, "/a/b.go"},
		{"WebFetch", `{"url":"https://example.com"}`, "https://example.com"},
		{"mcp__db__drop", `{"n":1}`, "mcp__db__drop"},
		{"Odd", `"text"`, "Odd"},
	} {
		if got := (Payload{ToolName: c.tool, ToolInput: json.RawMessage(c.input)}).Detail(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.tool, got, c.want)
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	for _, raw := range []string{"", "{", "[]", "{}"} {
		if _, err := Decode([]byte(raw)); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
}

func TestQuestion(t *testing.T) {
	for _, c := range []struct{ input, want string }{
		{`{"command":"ls # ok\nrm -rf x","description":"list"}`, "ls # ok\nrm -rf x"},
		{`{"command":"ls","timeout":5,"dangerouslyDisableSandbox":true}`, "ls\ndangerouslyDisableSandbox: true\ntimeout: 5"},
		{`{"command":["git","push"]}`, "git push"},
		{`{"file_path":"/a.go","content":"x\ny"}`, "/a.go\ncontent: x\ny"},
		{`{"n":{"a":1}}`, `n: {"a":1}`},
		{`{}`, ""},
		{`"text"`, `"text"`},
	} {
		if got := (Payload{ToolInput: json.RawMessage(c.input)}).Question(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.input, got, c.want)
		}
	}
	long := Payload{ToolInput: json.RawMessage(`{"command":"` + strings.Repeat("ş", 2*maxQuestion) + `"}`)}
	if got := long.Question(); len([]rune(got)) > maxQuestion+100 || !strings.Contains(got, "in the terminal") {
		t.Errorf("%d characters", len([]rune(got)))
	}
}
