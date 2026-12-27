package claude

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"kule/internal/state"
)

// Listing returns the sessions Claude itself lists. "claude agents --json"
// says which are open and busy. The desktop app's own records add the ones at
// rest and the archived ones; their format is not documented, so whatever
// cannot be read there is left out.
func (Adapter) Listing(home string, run func(args ...string) (string, error)) ([]state.Listed, error) {
	list := map[string]state.Listed{}
	for _, r := range desktop.read(recordsDir(home)) {
		if old, ok := list[r.AgentSession]; !ok || r.At.After(old.At) {
			list[r.AgentSession] = r
		}
	}
	out, err := run("claude", "agents", "--json")
	var open []struct {
		SessionID string `json:"sessionId"`
		Name      string `json:"name"`
		Cwd       string `json:"cwd"`
		Kind      string `json:"kind"`
		Status    string `json:"status"`
		StartedAt int64  `json:"startedAt"`
	}
	if err == nil {
		err = json.Unmarshal([]byte(out), &open)
	}
	if err == nil {
		for id, x := range list {
			x.Status = state.Idle // unless it is among the open ones
			list[id] = x
		}
	}
	for _, o := range open {
		x, known := list[o.SessionID]
		if !known {
			if o.SessionID == "" || o.Kind != "interactive" || o.Name == plannerName {
				continue
			}
			x = state.Listed{AgentSession: o.SessionID, Title: state.OneLine(o.Name, 200), Cwd: o.Cwd, At: time.UnixMilli(o.StartedAt)}
		}
		switch o.Status {
		case "busy":
			x.Status = state.Running
		case "waiting":
			x.Status, x.Reason = state.Waiting, state.ReasonPermissionTerminal
		default:
			x.Status = state.Idle
		}
		list[o.SessionID] = x
	}
	all := make([]state.Listed, 0, len(list))
	for _, x := range list {
		all = append(all, x)
	}
	return all, err
}

func recordsDir(home string) string {
	return filepath.Join(home, "Library/Application Support/Claude/claude-code-sessions")
}

// records remembers parsed files: there are hundreds, and few ever change.
type records struct {
	mu    sync.Mutex
	files map[string]record
}

type record struct {
	stamp   time.Time
	session state.Listed
}

var desktop records

func (r *records) read(dir string) []state.Listed {
	r.mu.Lock()
	defer r.mu.Unlock()
	paths, _ := filepath.Glob(filepath.Join(dir, "*/*/local_*.json")) // the pattern is constant
	files := make(map[string]record, len(paths))
	var all []state.Listed
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		rec, ok := r.files[path]
		if !ok || !rec.stamp.Equal(info.ModTime()) {
			session, err := readRecord(path)
			if err != nil {
				if ok && !errors.Is(err, fs.ErrNotExist) { // caught in the middle of a write
					files[path] = rec
					all = append(all, rec.session)
				}
				continue
			}
			rec = record{info.ModTime(), session}
		}
		files[path] = rec
		if rec.session.AgentSession != "" {
			all = append(all, rec.session)
		}
	}
	r.files = files
	return all
}

func readRecord(path string) (state.Listed, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return state.Listed{}, err
	}
	var d struct {
		ID       string `json:"cliSessionId"`
		Title    string `json:"title"`
		Cwd      string `json:"cwd"`
		Archived bool   `json:"isArchived"`
		At       int64  `json:"lastActivityAt"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return state.Listed{}, err
	}
	return state.Listed{AgentSession: d.ID, Title: state.OneLine(d.Title, 200), Cwd: d.Cwd, Archived: d.Archived, Host: strings.TrimSuffix(filepath.Base(path), ".json"), At: time.UnixMilli(d.At)}, nil
}
