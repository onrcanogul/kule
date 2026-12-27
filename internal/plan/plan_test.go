package plan

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kule/internal/i18n"
)

func TestLoadDocumentedExample(t *testing.T) {
	p, err := Load("../../testdata/plans/example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "backend v1" || p.MaxParallel != 3 || !p.AutoAdvance || !p.AutoVerify || p.Hash == "" {
		t.Fatalf("unexpected plan header: %+v", p)
	}
	byKey := map[string]Task{}
	for _, task := range p.Tasks() {
		byKey[task.Key] = task
	}
	tests := []struct {
		key, agent, verify string
		needs              []string
	}{
		{"1a", "claude", "go test ./internal/user/...", nil},
		{"1b", "claude", "go test ./internal/auth/...", []string{"1a"}},
		{"1c", "claude", "go test ./...", []string{"1b"}},
		{"2a", "codex", "go test ./...", nil},
		{"2b", "claude", "go test ./...", []string{"2a", "1a"}},
	}
	for _, tt := range tests {
		got := byKey[tt.key]
		if got.Agent != tt.agent || got.Verify != tt.verify || !slices.Equal(got.Needs, tt.needs) {
			t.Errorf("%s = %+v", tt.key, got)
		}
	}
	if got := p.TopoOrder(); !slices.Equal(got, []string{"1a", "1b", "1c", "2a", "2b"}) {
		t.Errorf("TopoOrder = %v", got)
	}
	if got := p.Dependents("1a"); !slices.Equal(got, []string{"1b", "2b"}) {
		t.Errorf("Dependents = %v", got)
	}
	if got := p.LongestChain(); !slices.Equal(got, []string{"1a", "1b", "1c"}) {
		t.Errorf("LongestChain = %v", got)
	}
}

func TestProjectPlanLoads(t *testing.T) {
	if _, err := Load("../../tasks/plan.yaml"); err != nil {
		t.Fatal(err)
	}
}

func TestValidationErrors(t *testing.T) {
	const head = "version: 1\nname: p\nphases:\n  - id: 1\n    name: a\n    tasks:\n"
	tests := []struct {
		name, src string
		want      []string
	}{
		{"duplicate", head + "      - {id: 2a, title: x, prompt: y}\n      - {id: 2a, title: x, prompt: y}\n",
			[]string{`kule.yaml:8: task id "2a" is already used on line 7`}},
		{"unknown reference", head + "      - id: 1a\n        title: x\n        prompt: y\n        needs: [9z]\n",
			[]string{`kule.yaml:10: unknown task in "needs": "9z"`}},
		{"cycle", head + "      - {id: 2b, title: x, prompt: y, needs: [1a]}\n      - {id: 1a, title: x, prompt: y, needs: [2b]}\n",
			[]string{"cycle: 2b → 1a → 2b"}},
		{"self reference", head + "      - {id: 1a, title: x, prompt: y, needs: [1a]}\n",
			[]string{"cycle: 1a → 1a"}},
		{"unknown agent", head + "      - id: 1a\n        title: x\n        agent: gemini\n        prompt: y\n",
			[]string{`kule.yaml:9: unknown agent "gemini" (claude, codex)`}},
		{"missing prompt", head + "      - id: 1a\n        title: x\n",
			[]string{`kule.yaml:7: the task has no "prompt"`}},
		{"path characters", head + "      - {id: ../x, title: x, prompt: y}\n",
			[]string{`kule.yaml:7: task id "../x" may only have letters, digits, dots, dashes and underscores`}},
		{"several at once", head + "      - {id: 1a, title: x}\n      - {id: 1b, title: x, agent: z, prompt: y}\n",
			[]string{`kule.yaml:7: the task has no "prompt"`, `kule.yaml:8: unknown agent "z" (claude, codex)`}},
		{"parallel range", "version: 1\nname: p\nsettings: {max_parallel: 0}\nphases:\n - id: 1\n   tasks: [{id: 1a, title: x, prompt: y}]\n",
			[]string{`kule.yaml:3: "max_parallel" must be between 1 and 8`}},
		{"no tasks", "version: 1\nname: p\n", []string{"kule.yaml:1: the plan has no tasks"}},
		{"empty", "", []string{"kule.yaml:1: the file is empty"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(FileName, []byte(tt.src))
			var errs Errors
			if !errors.As(err, &errs) {
				t.Fatalf("err = %v", err)
			}
			if got := strings.Split(errs.Error(), "\n"); !slices.Equal(got, tt.want) {
				t.Fatalf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
	if _, err := Parse(FileName, []byte("name: [\n")); err == nil || !strings.HasPrefix(err.Error(), "kule.yaml:") {
		t.Errorf("syntax error without position: %v", err)
	}
}

func TestNeedsDefaultAndEmptyList(t *testing.T) {
	src := "version: 1\nname: p\nphases:\n - id: 1\n   tasks:\n" +
		"    - {id: a, title: x, prompt: y}\n" +
		"    - {id: b, title: x, prompt: y}\n" +
		"    - {id: c, title: x, prompt: y, needs: []}\n"
	p, err := Parse(FileName, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	tasks := p.Tasks()
	if !slices.Equal(tasks[1].Needs, []string{"a"}) {
		t.Errorf("omitted needs = %v, want previous task", tasks[1].Needs)
	}
	if len(tasks[2].Needs) != 0 {
		t.Errorf("empty needs = %v, want none", tasks[2].Needs)
	}
}

func TestUnquotedIDsStayText(t *testing.T) {
	for _, id := range []string{"1", "0b", "1e3", "0x1f", "true", "1_0", `"1"`} {
		src := "version: 1\nname: p\nphases:\n - id: 1\n   tasks:\n" +
			"    - {id: " + id + ", title: x, prompt: y}\n" +
			"    - {id: z, title: x, prompt: y, needs: [" + id + "]}\n"
		p, err := Parse(FileName, []byte(src))
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		if got := p.Tasks()[0].Key; got != strings.Trim(id, `"`) {
			t.Errorf("id %s read as %q", id, got)
		}
	}
}

func TestFindWalksUp(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(deep); err == nil {
		t.Fatal("expected an error without a plan file")
	}
	want := filepath.Join(root, FileName)
	if err := os.WriteFile(want, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(deep); err != nil || got != want {
		t.Fatalf("Find = %q, %v", got, err)
	}
}

func TestExampleIsValid(t *testing.T) {
	for _, language := range i18n.Languages {
		p, err := Parse("kule.yaml", Example(language))
		if err != nil {
			t.Fatal(language, err)
		}
		if len(p.Phases) != 2 || len(p.Tasks()) != 3 {
			t.Errorf("%s: %d phases, %d tasks", language, len(p.Phases), len(p.Tasks()))
		}
	}
}

func TestBaseBranch(t *testing.T) {
	for settings, want := range map[string]string{"{}": "", "{base: develop}": "develop", "{base: feature/base}": "feature/base"} {
		p, err := Parse("kule.yaml", []byte("version: 1\nname: p\nsettings: "+settings+"\nphases:\n - id: 1\n   tasks: [{id: 1a, title: x, prompt: y}]\n"))
		if err != nil || p.Base != want {
			t.Errorf("%s: %+v %v", settings, p, err)
		}
	}
}
