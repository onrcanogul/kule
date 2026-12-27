package claude

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"kule/internal/state"
)

func TestListing(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "Library/Application Support/Claude/claude-code-sessions/a/b")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	put := func(name, text string, age time.Duration) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, time.Time{}, time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	put("local_1.json", `{"cliSessionId":"rest","title":"Ses","cwd":"/p","lastActivityAt":1000}`, time.Hour)
	put("local_2.json", `{"cliSessionId":"busy","title":"UI","cwd":"/p","lastActivityAt":2000}`, time.Hour)
	put("local_3.json", `{"cliSessionId":"old","title":"Eski","cwd":"/p","isArchived":true,"lastActivityAt":1}`, time.Hour)
	put("local_4.json", `{"title":"never started"}`, time.Hour)
	put("local_5.json", `{"cliSessionId":`, time.Hour)

	answer, fail := `[{"sessionId":"busy","name":"x","cwd":"/p","kind":"interactive","status":"busy"},
		{"sessionId":"term","name":"Terminal","cwd":"/q","kind":"interactive","status":"waiting","startedAt":3000},
		{"sessionId":"plan","name":"kule-planner","cwd":"/p","kind":"interactive","status":"busy"},
		{"sessionId":"job","kind":"background","status":"busy"}]`, error(nil)
	check := func(want map[string]state.Listed) {
		t.Helper()
		got, err := Adapter{}.Listing(home, func(...string) (string, error) { return answer, fail })
		if (err != nil) != (fail != nil) || len(got) != len(want) {
			t.Fatalf("%v %+v", err, got)
		}
		for _, x := range got {
			w := want[x.AgentSession]
			w.AgentSession = x.AgentSession
			if x != w {
				t.Errorf("got  %+v\nwant %+v", x, w)
			}
		}
	}
	rest := state.Listed{Title: "Ses", Cwd: "/p", Status: state.Idle, Host: "local_1", At: time.UnixMilli(1000)}
	busy := state.Listed{Title: "UI", Cwd: "/p", Status: state.Running, Host: "local_2", At: time.UnixMilli(2000)}
	old := state.Listed{Title: "Eski", Cwd: "/p", Status: state.Idle, At: time.UnixMilli(1), Archived: true, Host: "local_3"}
	term := state.Listed{Title: "Terminal", Cwd: "/q", Status: state.Waiting, Reason: state.ReasonPermissionTerminal, At: time.UnixMilli(3000)}
	check(map[string]state.Listed{"rest": rest, "busy": busy, "old": old, "term": term})

	put("local_1.json", `{"cliSessionId":"rest","title":"Ses 2","cwd":"/p","lastActivityAt":1000}`, 0)
	put("local_2.json", `{"cliSess`, 0) // being written right now
	rest.Title = "Ses 2"
	check(map[string]state.Listed{"rest": rest, "busy": busy, "old": old, "term": term})

	answer, fail = "", errors.New("not installed") // then nobody knows who is busy
	rest.Status, busy.Status, old.Status = "", "", ""
	check(map[string]state.Listed{"rest": rest, "busy": busy, "old": old})
}
