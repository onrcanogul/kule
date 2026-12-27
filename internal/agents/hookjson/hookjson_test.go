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

func TestOneLine(t *testing.T) {
	if got := OneLine(" a\n\tb  c "); got != "a b c" {
		t.Error(got)
	}
	if got := OneLine(strings.Repeat("ş", 500)); len([]rune(got)) != maxLine || !strings.HasSuffix(got, "…") {
		t.Error(len([]rune(got)))
	}
}

func TestDecodeRejects(t *testing.T) {
	for _, raw := range []string{"", "{", "[]", "{}"} {
		if _, err := Decode([]byte(raw)); err == nil {
			t.Errorf("%q accepted", raw)
		}
	}
}
