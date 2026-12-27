package snapshot

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"kule/internal/state"
)

func loadSample(t *testing.T) (PlanSnapshot, []byte) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/snapshot.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var snap PlanSnapshot
	if err := dec.Decode(&snap); err != nil {
		t.Fatal(err)
	}
	return snap, raw
}

func TestSampleRoundTrip(t *testing.T) {
	snap, raw := loadSample(t)
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(snap); err != nil {
		t.Fatal(err)
	}
	if out.String() != string(raw) {
		t.Fatalf("round trip changed the document:\n%s", out.String())
	}
}

// TestTypeScriptFieldsMatch keeps both sides of the contract in step.
func TestTypeScriptFieldsMatch(t *testing.T) {
	src, err := os.ReadFile("../../frontend/src/types/snapshot.ts")
	if err != nil {
		t.Fatal(err)
	}
	ts := string(src)
	pairs := map[string]any{
		"PlanSnapshot": PlanSnapshot{}, "Project": Project{}, "Problem": Problem{},
		"PlanView": Plan{}, "PhaseView": PhaseView{}, "TaskView": TaskView{}, "TaskEvent": TaskEvent{},
		"Attention": Attention{}, "AgentView": AgentView{}, "UnmatchedSession": UnmatchedSession{},
		"SessionRequest": SessionRequest{}, "Outcome": Outcome{}, "Approvals": Approvals{}, "Answered": Answered{},
		"Manager": Manager{}, "Relay": Relay{}, "Decision": Decision{}, "WorkSheet": WorkSheet{}, "Conversation": Conversation{},
		"SessionDetail": state.SessionDetail{}, "SessionStep": state.Step{},
	}
	field := regexp.MustCompile(`(?m)^  (\w+)(\??):`)
	for name, v := range pairs {
		_, body, ok := strings.Cut(ts, "export interface "+name+" {\n")
		if !ok {
			t.Errorf("%s missing in snapshot.ts", name)
			continue
		}
		body, _, _ = strings.Cut(body, "\n}\n")
		var got, want []string
		for _, m := range field.FindAllStringSubmatch(body, -1) {
			got = append(got, m[1]+m[2])
		}
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			tag, opts, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if opts == "omitempty" {
				tag += "?"
			}
			want = append(want, tag)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: ts %v, go %v", name, got, want)
		}
	}
	for _, s := range state.Statuses {
		if !strings.Contains(ts, "'"+string(s)+"'") {
			t.Errorf("status %q missing in snapshot.ts", s)
		}
	}
}
