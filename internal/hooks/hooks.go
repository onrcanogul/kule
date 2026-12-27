// Package hooks adds kule's entries to an agent's settings file and takes them
// out again without disturbing anything else in it.
package hooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"time"

	"kule/internal/agents"
	"kule/internal/i18n"
)

const backupMark = ".kule-backup-"

// Result tells the user what happened to the settings file.
type Result struct {
	Path    string
	Backup  string // empty when nothing had to be saved
	Changed bool
}

// Install writes the agent's hooks into the file at path. Older kule entries
// are replaced; everything else keeps its place and order.
func Install(a agents.Adapter, path, command string, permissionTimeout int, now time.Time) (Result, error) {
	doc, before, err := read(path)
	if err != nil {
		return Result{}, err
	}
	if err := remove(&doc, a.Name()); err != nil {
		return Result{}, badFile(path, err)
	}
	hooks, err := members(doc.get("hooks"))
	if err != nil {
		return Result{}, badFile(path, err)
	}
	ours, err := members(a.HookConfig(command, permissionTimeout))
	if err != nil {
		return Result{}, err
	}
	for _, event := range ours {
		var have, add []json.RawMessage
		if raw := hooks.get(event.key); raw != nil {
			if err := json.Unmarshal(raw, &have); err != nil {
				return Result{}, badFile(path, err)
			}
		}
		if err := json.Unmarshal(event.raw, &add); err != nil {
			return Result{}, err
		}
		hooks.set(event.key, array(append(have, add...)))
	}
	doc.set("hooks", hooks.bytes())
	return save(path, before, doc.bytes(), now)
}

// Uninstall removes kule's entries. When that leaves exactly what a backup
// holds, the backup's own bytes come back, formatting included.
func Uninstall(a agents.Adapter, path string, now time.Time) (Result, error) {
	doc, before, err := read(path)
	if err != nil || before == nil {
		return Result{Path: path}, err
	}
	if err := remove(&doc, a.Name()); err != nil {
		return Result{}, badFile(path, err)
	}
	after := doc.bytes()
	if same(before, after) {
		return Result{Path: path}, nil
	}
	backups, err := filepath.Glob(path + ".kule-*") // earlier versions used another mark
	if err != nil {
		return Result{}, err
	}
	slices.Sort(backups)
	for _, b := range slices.Backward(backups) {
		if raw, err := os.ReadFile(b); err == nil && equivalent(raw, after) {
			return Result{Path: path, Changed: true}, write(path, raw)
		}
	}
	if len(doc) == 0 { // the file existed only for these hooks
		return Result{Path: path, Changed: true}, os.Remove(path)
	}
	return save(path, before, after, now)
}

// Installed reports whether the file holds a kule entry for the agent.
func Installed(a agents.Adapter, path string) bool {
	doc, before, err := read(path)
	if err != nil || before == nil {
		return false
	}
	return remove(&doc, a.Name()) == nil && !same(before, doc.bytes())
}

// Runs reports whether the file has the agent call kule's hook with arg.
func Runs(a agents.Adapter, path, arg string) bool {
	raw, err := os.ReadFile(path)
	own := regexp.MustCompile(`kulectl[\\'"]* hook ` + regexp.QuoteMeta(a.Name()+" "+arg) + `\b`)
	want := len(own.FindAll(a.HookConfig("kulectl hook "+a.Name(), 1), -1))
	return err == nil && want > 0 && len(own.FindAll(raw, -1)) >= want // fewer were written by an older kule
}

func badFile(path string, err error) error {
	return i18n.Err("%s could not be read and was left alone: %w", path, err)
}

// remove deletes every handler that runs "kulectl hook <agent>".
func remove(doc *object, agent string) error {
	own := regexp.MustCompile(`kulectl['"]? hook ` + regexp.QuoteMeta(agent) + `(\s|$)`)
	raw := doc.get("hooks")
	if raw == nil {
		return nil
	}
	hooks, err := members(raw)
	if err != nil {
		return err
	}
	var kept object
	removed := false
	for _, event := range hooks {
		var groups, left []json.RawMessage
		if err := json.Unmarshal(event.raw, &groups); err != nil {
			return err
		}
		for _, g := range groups {
			group, err := members(g)
			if err != nil {
				return err
			}
			var handlers, others []json.RawMessage
			if raw := group.get("hooks"); raw != nil {
				if err := json.Unmarshal(raw, &handlers); err != nil {
					return err
				}
			}
			for _, h := range handlers {
				var c struct {
					Command string `json:"command"`
				}
				if json.Unmarshal(h, &c) != nil || !own.MatchString(c.Command) {
					others = append(others, h)
				}
			}
			switch {
			case len(others) == len(handlers):
				left = append(left, g)
			case len(others) > 0:
				group.set("hooks", array(others))
				left = append(left, group.bytes())
				removed = true
			default:
				removed = true
			}
		}
		if len(left) > 0 || len(groups) == 0 {
			kept = append(kept, member{event.key, array(left)})
		}
	}
	if !removed {
		return nil
	}
	if len(kept) == 0 {
		doc.drop("hooks")
	} else {
		doc.set("hooks", kept.bytes())
	}
	return nil
}

func read(path string) (object, []byte, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, []byte{}, nil
	}
	doc, err := members(raw)
	if err != nil {
		return nil, nil, badFile(path, err)
	}
	return doc, raw, nil
}

func save(path string, before, after []byte, now time.Time) (Result, error) {
	res := Result{Path: path}
	if same(before, after) {
		return res, nil
	}
	if before != nil {
		res.Backup = path + backupMark + now.Format("20060102-150405.000")
		if err := os.WriteFile(res.Backup, before, 0o600); err != nil {
			return res, err
		}
	}
	var out bytes.Buffer
	if err := json.Indent(&out, after, "", "  "); err != nil {
		return res, err
	}
	out.WriteByte('\n')
	res.Changed = true
	return res, write(path, out.Bytes())
}

// write replaces the file in one step and follows a symlink to its target.
func write(path string, raw []byte) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kule-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op after the rename
	_, err = tmp.Write(raw)
	if err := errors.Join(err, tmp.Chmod(mode), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func same(a, b []byte) bool {
	if len(bytes.TrimSpace(a)) == 0 || len(b) == 0 {
		return len(bytes.TrimSpace(a)) == 0 && (len(b) == 0 || string(b) == "{}") && a != nil
	}
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

// equivalent ignores empty hook lists, which mean the same as none.
func equivalent(a, b []byte) bool {
	return reflect.DeepEqual(withoutEmptyHooks(a), withoutEmptyHooks(b))
}

func withoutEmptyHooks(raw []byte) map[string]any {
	doc := map[string]any{}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	if hooks, ok := doc["hooks"].(map[string]any); ok {
		for event, groups := range hooks {
			if list, ok := groups.([]any); ok && len(list) == 0 {
				delete(hooks, event)
			}
		}
		if len(hooks) == 0 {
			delete(doc, "hooks")
		}
	}
	return doc
}

// object is a JSON object that remembers the order of its keys.
type object []member

type member struct {
	key string
	raw json.RawMessage
}

func members(raw []byte) (object, error) {
	if raw == nil {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil {
		return nil, err
	} else if t != json.Delim('{') {
		return nil, i18n.Err("a JSON object was expected")
	}
	var out object
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var m member
		m.key, _ = t.(string)
		if err := dec.Decode(&m.raw); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, i18n.Err("the file has extra content at the end")
	}
	return out, nil
}

func (o object) get(key string) json.RawMessage {
	for _, m := range o {
		if m.key == key {
			return m.raw
		}
	}
	return nil
}

func (o *object) set(key string, raw json.RawMessage) {
	for i := range *o {
		if (*o)[i].key == key {
			(*o)[i].raw = raw
			return
		}
	}
	*o = append(*o, member{key, raw})
}

func (o *object) drop(key string) {
	*o = slices.DeleteFunc(*o, func(m member) bool { return m.key == key })
}

func (o object) bytes() json.RawMessage {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(m.key) // a string always marshals
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(m.raw)
	}
	buf.WriteByte('}')
	return buf.Bytes()
}

func array(items []json.RawMessage) json.RawMessage {
	return slices.Concat([]byte{'['}, bytes.Join(rawSlices(items), []byte{','}), []byte{']'})
}

func rawSlices(items []json.RawMessage) [][]byte {
	out := make([][]byte, len(items))
	for i, x := range items {
		out[i] = x
	}
	return out
}

// PermissionTimeout is the hook timeout, in seconds, that leaves kule room to
// answer within wait.
func PermissionTimeout(wait time.Duration) int { return int(wait.Seconds()) + 30 }
