package plan

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"kule/internal/i18n"
)

// Draft is a proposal for new phases. It is not part of a plan until Append
// writes it into the plan file.
type Draft struct {
	Name   string       `json:"name"`
	Phases []DraftPhase `json:"phases"`
}

type DraftPhase struct {
	Key   string      `json:"-"`
	Name  string      `json:"name"`
	Tasks []DraftTask `json:"tasks"`
}

type DraftTask struct {
	Key    string   `json:"id"`
	Title  string   `json:"title"`
	Prompt string   `json:"prompt"`
	Verify string   `json:"verify,omitempty"`
	Needs  []string `json:"needs,omitempty"` // empty: the task before it in the phase
}

// DraftSchema describes the JSON that ParseDraft reads.
const DraftSchema = `{"type":"object","additionalProperties":false,"required":["name","phases"],"properties":{` +
	`"name":{"type":"string"},"phases":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["name","tasks"],"properties":{` +
	`"name":{"type":"string"},"tasks":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["id","title","prompt"],"properties":{` +
	`"id":{"type":"string"},"title":{"type":"string"},"prompt":{"type":"string"},"verify":{"type":"string"},"needs":{"type":"array","items":{"type":"string"}}}}}}}}}}`

const maxPhaseTasks = 26 // one letter each

// ParseDraft reads a proposal.
func ParseDraft(raw []byte) (Draft, error) {
	var d Draft
	if err := json.Unmarshal(raw, &d); err != nil {
		return d, i18n.Err("the proposal could not be read: %w", err)
	}
	d.Phases = slices.DeleteFunc(d.Phases, func(p DraftPhase) bool { return len(p.Tasks) == 0 })
	if len(d.Phases) == 0 {
		return d, i18n.Err("the proposal has no tasks")
	}
	return d, nil
}

var leadingNumber = regexp.MustCompile(`^\d+`)

// Number gives the phases and tasks of a draft ids that follow the used ones.
// An id that ever belonged to a task must not come back: its state would too.
func (d Draft) Number(used []string) (Draft, error) {
	last := 0
	for _, key := range used {
		if n, err := strconv.Atoi(leadingNumber.FindString(key)); err == nil {
			last = max(last, n)
		}
	}
	out := Draft{Name: d.Name}
	keys := map[string]string{}
	for i, p := range d.Phases {
		if len(p.Tasks) > maxPhaseTasks {
			return out, i18n.Err("a phase of the proposal has more than %d tasks", maxPhaseTasks)
		}
		p.Key = strconv.Itoa(last + 1 + i)
		p.Tasks = slices.Clone(p.Tasks)
		for j := range p.Tasks {
			key := p.Key + string(rune('a'+j))
			if _, twice := keys[p.Tasks[j].Key]; twice {
				return out, i18n.Err("the proposal uses the id %q twice", p.Tasks[j].Key)
			}
			keys[p.Tasks[j].Key] = key
			p.Tasks[j].Key = key
		}
		out.Phases = append(out.Phases, p)
	}
	for _, p := range out.Phases {
		for j, t := range p.Tasks {
			p.Tasks[j].Needs = nil
			for _, need := range t.Needs {
				key, known := keys[need]
				if !known {
					return out, i18n.Err(`unknown task in "needs": %q`, need)
				}
				p.Tasks[j].Needs = append(p.Tasks[j].Needs, key)
			}
		}
	}
	return out, nil
}

// yamlPhase and yamlTask fix the order and the style of what is written.
type yamlPhase struct {
	ID    int        `yaml:"id"`
	Name  string     `yaml:"name"`
	Tasks []yamlTask `yaml:"tasks"`
}

type yamlTask struct {
	ID     string    `yaml:"id"`
	Title  string    `yaml:"title"`
	Needs  []string  `yaml:"needs,omitempty,flow"`
	Prompt yaml.Node `yaml:"prompt"`
	Verify string    `yaml:"verify,omitempty"`
}

func (d Draft) yaml(indent int) (string, error) {
	var phases []yamlPhase
	for _, p := range d.Phases {
		id, err := strconv.Atoi(p.Key)
		if err != nil {
			return "", err
		}
		phase := yamlPhase{ID: id, Name: oneLine(p.Name)}
		for _, t := range p.Tasks {
			phase.Tasks = append(phase.Tasks, yamlTask{
				ID: t.Key, Title: oneLine(t.Title), Needs: t.Needs, Verify: strings.TrimSpace(t.Verify),
				Prompt: yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.LiteralStyle, Value: strings.TrimSpace(t.Prompt) + "\n"},
			})
		}
		phases = append(phases, phase)
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(phases), enc.Close()); err != nil {
		return "", err
	}
	lines := strings.SplitAfter(out.String(), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = strings.Repeat(" ", indent) + line
		}
	}
	return strings.Join(lines, ""), nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Append adds a numbered draft to the end of the phases of a plan file. The
// rest of the file, comments included, stays as it is. Without a file it
// writes a new one, whose tasks start from base.
func (d Draft) Append(raw []byte, base string) ([]byte, error) {
	if raw == nil {
		name, err := yaml.Marshal(map[string]string{"name": oneLine(d.Name)})
		if err != nil {
			return nil, err
		}
		raw = append([]byte("version: 1\n"), name...)
		if base != "" {
			branch, err := yaml.Marshal(map[string]string{"base": base})
			if err != nil {
				return nil, err
			}
			raw = append(append(raw, "\nsettings:\n  "...), branch...)
		}
		text, err := d.yaml(2)
		if err != nil {
			return nil, err
		}
		return d.check(append(raw, "\nphases:\n"+text...), 0)
	}
	before, err := Parse(FileName, raw)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	lines := strings.SplitAfter(string(raw), "\n")
	at, column := len(lines), 0
	root := doc.Content[0].Content
	for i := 0; i+1 < len(root); i += 2 {
		if root[i].Value != "phases" {
			continue
		}
		list := root[i+1]
		if list.Kind != yaml.SequenceNode || list.Style&yaml.FlowStyle != 0 {
			return nil, errShape
		}
		column = list.Column
		if i+2 < len(root) {
			at = root[i+2].Line - 1
			// A comment right above the next key belongs to that key.
			for at > 0 && strings.HasPrefix(lines[at-1], "#") {
				at--
			}
		}
	}
	if column == 0 {
		return nil, errShape
	}
	text, err := d.yaml(column - 1)
	if err != nil {
		return nil, err
	}
	head, tail := strings.TrimRight(strings.Join(lines[:at], ""), "\n"), strings.Join(lines[at:], "")
	if tail != "" {
		tail = "\n" + tail
	}
	return d.check([]byte(head+"\n\n"+text+tail), len(before.Phases))
}

var errShape = i18n.Err("the tasks could not be added to kule.yaml, its phases are written in an unusual way. add them by hand")

// check reads the result the way kule will. known is the number of phases
// that were there before.
func (d Draft) check(raw []byte, known int) ([]byte, error) {
	after, err := Parse(FileName, raw)
	if err != nil {
		return nil, err
	}
	if len(after.Phases) != known+len(d.Phases) {
		return nil, errShape
	}
	for i, p := range d.Phases {
		got := after.Phases[known+i]
		same := got.Key == p.Key && slices.EqualFunc(got.Tasks, p.Tasks, func(a Task, b DraftTask) bool {
			return a.Key == b.Key && a.Prompt == strings.TrimSpace(b.Prompt)
		})
		if !same {
			return nil, errShape
		}
	}
	return raw, nil
}

// Commands lists the distinct check commands of a draft.
func (d Draft) Commands() []string {
	var out []string
	for _, p := range d.Phases {
		for _, t := range p.Tasks {
			if c := strings.TrimSpace(t.Verify); c != "" && !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}
