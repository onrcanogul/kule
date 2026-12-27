package plan

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"kule/internal/i18n"
)

// FileName is the plan file expected at a project root.
const FileName = "kule.yaml"

// MaxParallelLimit is the highest number of agents a plan may run at once.
const MaxParallelLimit = 8

// KnownAgents lists the agents a task may name.
var KnownAgents = []string{"claude", "codex"}

//go:embed example.yaml
var example []byte

//go:embed example.tr.yaml
var exampleTurkish []byte

// Example is the commented plan offered to a project that has none.
func Example(language string) []byte {
	if language == i18n.Turkish {
		return exampleTurkish
	}
	return example
}

type Plan struct {
	Name        string
	Base        string // branch that tasks start from; empty for the main branch
	MaxParallel int
	AutoAdvance bool
	AutoVerify  bool
	Phases      []Phase
	Hash        string
}

type Phase struct {
	Key   string
	Name  string
	Tasks []Task
}

type Task struct {
	Key    string
	Title  string
	Prompt string
	Agent  string
	Verify string
	Needs  []string
	Line   int
}

// Error is one validation problem. Line is zero when no single line is at fault.
type Error struct {
	File    string
	Line    int
	Message string
}

func (e Error) Error() string {
	if e.Line == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Message)
}

// Errors holds every problem found in one file.
type Errors []Error

func (e Errors) Error() string {
	lines := make([]string, len(e))
	for i, item := range e {
		lines[i] = item.Error()
	}
	return strings.Join(lines, "\n")
}

// keys become directory, branch and session names, so path characters are out.
var keyPattern = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]*$`)

// Load reads and validates a plan. Validation problems are returned as Errors.
func Load(path string) (*Plan, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, i18n.Err("the plan could not be read: %w", err)
	}
	return Parse(filepath.Base(path), raw)
}

// Parse validates raw plan content; file is only used in messages.
func Parse(file string, raw []byte) (*Plan, error) {
	p := &parser{file: file}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		p.syntax(err)
		return nil, p.errs
	}
	if len(doc.Content) == 0 {
		p.fail(1, "the file is empty")
		return nil, p.errs
	}
	out := p.plan(doc.Content[0])
	if len(p.errs) > 0 {
		slices.SortStableFunc(p.errs, func(a, b Error) int { return a.Line - b.Line })
		return nil, p.errs
	}
	sum := sha256.Sum256(raw)
	out.Hash = hex.EncodeToString(sum[:])
	return out, nil
}

type parser struct {
	file string
	errs Errors
}

func (p *parser) fail(line int, format string, args ...any) {
	p.errs = append(p.errs, Error{File: p.file, Line: line, Message: i18n.T(format, args...)})
}

var yamlLine = regexp.MustCompile(`line (\d+): (.*)`)

func (p *parser) syntax(err error) {
	line, msg := 1, err.Error()
	if m := yamlLine.FindStringSubmatch(msg); m != nil {
		line, _ = strconv.Atoi(m[1])
		msg = m[2]
	}
	p.fail(line, "yaml could not be read: %s", msg)
}

// deref follows YAML aliases to the node they point at.
func deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func child(n *yaml.Node, key string) *yaml.Node {
	n = deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return deref(n.Content[i+1])
		}
	}
	return nil
}

// text returns the literal scalar, so ids such as 1, 0b and 1e3 stay as written.
func (p *parser) text(parent *yaml.Node, key string) string {
	n := child(parent, key)
	if n == nil || n.Tag == "!!null" {
		return ""
	}
	if n.Kind != yaml.ScalarNode {
		p.fail(n.Line, "%q must be text", key)
		return ""
	}
	return strings.TrimSpace(n.Value)
}

func (p *parser) boolean(parent *yaml.Node, key string, def bool) bool {
	n := child(parent, key)
	if n == nil {
		return def
	}
	var v bool
	if err := n.Decode(&v); err != nil {
		p.fail(n.Line, "%q must be true or false", key)
		return def
	}
	return v
}

func (p *parser) list(parent *yaml.Node, key string) []*yaml.Node {
	n := child(parent, key)
	if n == nil || n.Tag == "!!null" {
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		p.fail(n.Line, "%q must be a list", key)
		return nil
	}
	return n.Content
}

func (p *parser) agent(parent *yaml.Node, def string) string {
	name := p.text(parent, "agent")
	if name == "" {
		return def
	}
	if !slices.Contains(KnownAgents, name) {
		p.fail(child(parent, "agent").Line, "unknown agent %q (%s)", name, strings.Join(KnownAgents, ", "))
	}
	return name
}

type needRef struct {
	line   int
	target string
}

func (p *parser) plan(root *yaml.Node) *Plan {
	if deref(root).Kind != yaml.MappingNode {
		p.fail(root.Line, "the plan must be a mapping (version, name, phases)")
		return nil
	}
	if v := child(root, "version"); v != nil && v.Value != "1" {
		p.fail(v.Line, "plan version %q is not supported (1)", v.Value)
	}
	settings, defaults := child(root, "settings"), child(root, "defaults")
	out := &Plan{
		Name:        p.text(root, "name"),
		Base:        p.text(settings, "base"),
		MaxParallel: 3,
		AutoAdvance: p.boolean(settings, "auto_advance", true),
		AutoVerify:  p.boolean(settings, "auto_verify", true),
	}
	if out.Name == "" {
		p.fail(root.Line, `the plan has no "name"`)
	}
	if n := child(settings, "max_parallel"); n != nil {
		v, err := strconv.Atoi(n.Value)
		if err != nil || v < 1 || v > MaxParallelLimit {
			p.fail(n.Line, `"max_parallel" must be between 1 and %d`, MaxParallelLimit)
		}
		out.MaxParallel = v
	}
	defAgent := p.agent(defaults, "claude")
	defVerify := p.text(defaults, "verify")

	taskLines, phaseLines := map[string]int{}, map[string]int{}
	refs := map[string][]needRef{}
	for _, pn := range p.list(root, "phases") {
		pn = deref(pn)
		phase := Phase{Key: p.key(pn, "phase", phaseLines), Name: p.text(pn, "name")}
		if phase.Name == "" {
			phase.Name = "faz " + phase.Key
		}
		previous := ""
		for _, tn := range p.list(pn, "tasks") {
			tn = deref(tn)
			task := Task{
				Key:    p.key(tn, "task", taskLines),
				Title:  p.text(tn, "title"),
				Prompt: p.text(tn, "prompt"),
				Agent:  p.agent(tn, defAgent),
				Verify: defVerify,
				Needs:  []string{},
				Line:   tn.Line,
			}
			if child(tn, "verify") != nil {
				task.Verify = p.text(tn, "verify")
			}
			if task.Prompt == "" {
				p.fail(tn.Line, `the task has no "prompt"`)
			}
			if task.Title == "" {
				p.fail(tn.Line, `the task has no "title"`)
			}
			if child(tn, "needs") != nil {
				for _, item := range p.list(tn, "needs") {
					target := deref(item).Value
					if slices.Contains(task.Needs, target) {
						continue
					}
					task.Needs = append(task.Needs, target)
					refs[task.Key] = append(refs[task.Key], needRef{item.Line, target})
				}
			} else if previous != "" {
				task.Needs = []string{previous}
			}
			previous = task.Key
			phase.Tasks = append(phase.Tasks, task)
		}
		out.Phases = append(out.Phases, phase)
	}
	if len(taskLines) == 0 && len(p.errs) == 0 {
		p.fail(root.Line, "the plan has no tasks")
	}
	for _, task := range out.Tasks() {
		for _, ref := range refs[task.Key] {
			if _, ok := taskLines[ref.target]; !ok {
				p.fail(ref.line, `unknown task in "needs": %q`, ref.target)
			}
		}
	}
	if len(p.errs) == 0 {
		if cycle := out.cycle(); cycle != nil {
			p.fail(0, "cycle: %s", strings.Join(cycle, " → "))
		}
	}
	return out
}

func (p *parser) key(n *yaml.Node, what string, seen map[string]int) string {
	key := p.text(n, "id")
	if key == "" {
		p.fail(n.Line, `%s without an "id"`, i18n.T(what))
		return ""
	}
	line := child(n, "id").Line
	if !keyPattern.MatchString(key) {
		p.fail(line, "%s id %q may only have letters, digits, dots, dashes and underscores", i18n.T(what), key)
	}
	same := strings.ToLower(key) // the disk does not tell 1A from 1a either
	if first, dup := seen[same]; dup {
		p.fail(line, "%s id %q is already used on line %d", i18n.T(what), key, first)
	} else {
		seen[same] = line
	}
	return key
}

// Tasks returns every task in phase order, then position order.
func (p *Plan) Tasks() []Task {
	var out []Task
	for _, phase := range p.Phases {
		out = append(out, phase.Tasks...)
	}
	return out
}

// cycle returns the first dependency loop, starting and ending with the same key.
func (p *Plan) cycle() []string {
	needs := map[string][]string{}
	for _, t := range p.Tasks() {
		needs[t.Key] = t.Needs
	}
	state := map[string]int{} // 1 = on the current path, 2 = finished
	var path, found []string
	var visit func(string) bool
	visit = func(key string) bool {
		if state[key] == 2 {
			return false
		}
		path = append(path, key)
		if state[key] == 1 {
			found = append(found, path[slices.Index(path, key):]...)
			return true
		}
		state[key] = 1
		if slices.ContainsFunc(needs[key], visit) {
			return true
		}
		state[key] = 2
		path = path[:len(path)-1]
		return false
	}
	for _, t := range p.Tasks() {
		if visit(t.Key) {
			return found
		}
	}
	return nil
}

// TopoOrder returns task keys with every dependency before its dependents,
// keeping file order wherever the graph allows it.
func (p *Plan) TopoOrder() []string {
	placed := map[string]bool{}
	tasks := p.Tasks()
	var out []string
	for len(out) < len(tasks) {
		before := len(out)
		for _, t := range tasks {
			ready := !slices.ContainsFunc(t.Needs, func(n string) bool { return !placed[n] })
			if !placed[t.Key] && ready {
				placed[t.Key] = true
				out = append(out, t.Key)
			}
		}
		if len(out) == before {
			return out // unreachable for validated plans
		}
	}
	return out
}

// Dependents returns the tasks that directly need key.
func (p *Plan) Dependents(key string) []string {
	var out []string
	for _, t := range p.Tasks() {
		if slices.Contains(t.Needs, key) {
			out = append(out, t.Key)
		}
	}
	return out
}

// LongestChain returns the longest dependency path through the plan.
func (p *Plan) LongestChain() []string {
	needs := map[string][]string{}
	for _, t := range p.Tasks() {
		needs[t.Key] = t.Needs
	}
	chains := map[string][]string{}
	var best []string
	for _, key := range p.TopoOrder() {
		var longest []string
		for _, n := range needs[key] {
			if len(chains[n]) > len(longest) {
				longest = chains[n]
			}
		}
		chains[key] = append(slices.Clone(longest), key)
		if len(chains[key]) > len(best) {
			best = chains[key]
		}
	}
	return best
}

// Find walks up from dir to the closest directory holding a plan file.
func Find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		path := filepath.Join(dir, FileName)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", i18n.Err("%s not found", FileName)
		}
		dir = parent
	}
}
