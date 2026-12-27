package plan

import (
	"reflect"
	"strings"
	"testing"
)

const answer = `{"name":"Second anomaly","phases":[
 {"name":"design: first","tasks":[
  {"id":"x","title":"Write\nthe design","prompt":"line one\n\n  indented: yes\n# not a comment\n- item","verify":"test -s A.md && echo \"ok\""},
  {"id":"y","title":"Code it","prompt":"code"}]},
 {"name":"empty","tasks":[]},
 {"name":"sound","tasks":[{"id":"z","title":"Sound","prompt":"sound","needs":["x"]}]}]}`

func numbered(t *testing.T, used ...string) Draft {
	t.Helper()
	d, err := ParseDraft([]byte(answer))
	if err != nil {
		t.Fatal(err)
	}
	if d, err = d.Number(used); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDraftIsAppended(t *testing.T) {
	task := "    tasks:\n      - {id: 1a, title: Old, prompt: old}\n"
	cases := map[string]struct {
		file       string
		base       string
		used, want []string
		keeps      string
	}{
		"a new file":          {base: "develop", want: []string{"1a", "1b", "2a"}, keeps: "base: develop"},
		"phases last":         {file: "name: p # mine\nphases:\n  - id: 1\n" + task, used: []string{"1a"}, want: []string{"1a", "2a", "2b", "3a"}, keeps: "name: p # mine\n"},
		"no last line break":  {file: "name: p\nphases:\n  - id: 1\n" + strings.TrimRight(task, "\n"), used: []string{"1a"}, want: []string{"1a", "2a", "2b", "3a"}},
		"phases in between":   {file: "name: p\nphases:\n  - id: 1\n" + task + "\n# how it runs\nsettings: {base: x}\n", used: []string{"1a"}, want: []string{"1a", "2a", "2b", "3a"}, keeps: "\n# how it runs\nsettings: {base: x}\n"},
		"no indentation":      {file: "name: p\nphases:\n- id: 1\n  tasks:\n  - {id: 1a, title: Old, prompt: old}\n", used: []string{"1a"}, want: []string{"1a", "2a", "2b", "3a"}},
		"removed tasks count": {file: "name: p\nphases:\n  - id: 1\n" + task, used: []string{"1a", "7c", "note"}, want: []string{"1a", "8a", "8b", "9a"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var raw []byte
			if c.file != "" {
				raw = []byte(c.file)
			}
			out, err := numbered(t, c.used...).Append(raw, c.base)
			if err != nil {
				t.Fatal(err)
			}
			p, err := Parse(FileName, out)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			var keys []string
			for _, x := range p.Tasks() {
				keys = append(keys, x.Key)
			}
			if !reflect.DeepEqual(keys, c.want) || !strings.Contains(string(out), c.keeps) {
				t.Fatalf("%v\n%s", keys, out)
			}
			tasks := p.Tasks()[len(keys)-3:]
			first := tasks[0]
			if first.Title != "Write the design" || first.Prompt != "line one\n\n  indented: yes\n# not a comment\n- item" || first.Verify != `test -s A.md && echo "ok"` {
				t.Errorf("%+v", first)
			}
			if !reflect.DeepEqual(tasks[1].Needs, []string{first.Key}) || !reflect.DeepEqual(tasks[2].Needs, []string{first.Key}) {
				t.Errorf("%v %v", tasks[1].Needs, tasks[2].Needs)
			}
		})
	}
}

func TestDraftRefusals(t *testing.T) {
	for name, raw := range map[string]string{
		"not json":     "hello",
		"no tasks":     `{"name":"x","phases":[{"name":"a","tasks":[]}]}`,
		"unknown need": `{"name":"x","phases":[{"name":"a","tasks":[{"id":"a","title":"t","prompt":"p","needs":["b"]}]}]}`,
		"same id":      `{"name":"x","phases":[{"name":"a","tasks":[{"id":"a","title":"t","prompt":"p"},{"id":"a","title":"t","prompt":"p"}]}]}`,
		"no prompt":    `{"name":"x","phases":[{"name":"a","tasks":[{"id":"a","title":"t","prompt":" "}]}]}`,
		"cycle":        `{"name":"x","phases":[{"name":"a","tasks":[{"id":"a","title":"t","prompt":"p","needs":["b"]},{"id":"b","title":"t","prompt":"p"}]}]}`,
	} {
		d, err := ParseDraft([]byte(raw))
		if err == nil {
			d, err = d.Number(nil)
		}
		if err == nil {
			_, err = d.Append(nil, "")
		}
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	flow := "name: p\nphases: [{id: 1, tasks: [{id: 1a, title: t, prompt: p}]}]\n"
	if _, err := numbered(t, "1a").Append([]byte(flow), ""); err == nil {
		t.Error("a flow list was accepted")
	}
}
