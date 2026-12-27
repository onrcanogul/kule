package codex

import (
	"errors"
	"slices"
	"testing"
)

func TestAskCommand(t *testing.T) {
	first := Adapter{}.AskCommand("codex", "", "/p", "/s.json")
	next := Adapter{}.AskCommand("codex", "t1", "/p", "/s.json")
	copied := Adapter{}.CopyCommand("codex", "t1", "/s.json")
	for name, args := range map[string][]string{"new": first, "resumed": next, "copied": copied} {
		// Codex may read but never change anything, and kule's hooks stay out.
		if i := slices.Index(args, "--sandbox"); i < 0 || args[i+1] != "read-only" || !slices.Contains(args, "hooks") || args[len(args)-1] != "-" {
			t.Errorf("%s: %q", name, args)
		}
	}
	if slices.Contains(first, "resume") || !slices.Contains(next, "resume") || next[len(next)-2] != "t1" {
		t.Errorf("%q\n%q", first, next)
	}
	if slices.Contains(copied, "resume") || !slices.Contains(copied, "fork") || copied[len(copied)-2] != "t1" {
		t.Errorf("%q", copied)
	}
}

func TestAnswer(t *testing.T) {
	const started = `{"type":"thread.started","thread_id":"t1"}` + "\n"
	for name, c := range map[string]struct {
		printed, text string
		fails         bool
	}{
		"answer":        {started + `{"type":"item.completed","item":{"type":"agent_message","text":"{}"}}` + "\n" + `{"type":"turn.completed"}`, "{}", false},
		"last one wins": {started + `{"type":"item.completed","item":{"type":"agent_message","text":"hm"}}` + "\n" + `{"type":"item.completed","item":{"type":"agent_message","text":"{}"}}`, "{}", false},
		"a warning":     {started + `{"type":"item.completed","item":{"type":"error","message":"old config"}}` + "\n" + `{"type":"item.completed","item":{"type":"agent_message","text":"{}"}}`, "{}", false},
		"limit reached": {started + `{"type":"turn.failed","error":{"message":"usage limit"}}`, "", true},
		"nothing":       {started + "not json\n", "", true},
	} {
		thread, text, err := Adapter{}.Answer(c.printed)
		if thread != "t1" || text != c.text || (err != nil) != c.fails {
			t.Errorf("%s: %q %q %v", name, thread, text, err)
		}
	}
}

func TestConversations(t *testing.T) {
	list, err := Adapter{}.Conversations(`{"id":2,"result":{"data":[{"id":"a","name":"Game","preview":"x","cwd":"/g","updatedAt":1700000000},{"id":"b","preview":"first\nline","cwd":"/h","updatedAt":1}]}}`)
	if err != nil || len(list) != 2 || list[0].Name != "Game" || list[0].Dir != "/g" || list[0].At.Unix() != 1700000000 || list[1].Name == "" {
		t.Errorf("%+v %v", list, err)
	}
	for _, bad := range []string{"", `{"id":2,"error":{"message":"signed out"}}`} {
		if _, err := (Adapter{}).Conversations(bad); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
}

func TestInUse(t *testing.T) {
	busy := errors.New("codex exec: Error: thread/resume: thread/resume failed: thread t1 already has an active writer (code -32600)")
	for name, c := range map[string]struct {
		printed string
		err     error
		want    bool
	}{
		"open elsewhere":  {"", busy, true},
		"said in a line":  {`{"type":"error","message":"thread t1 already has an active writer"}`, nil, true},
		"another failure": {"", errors.New("not signed in"), false},
		"fine":            {"{}", nil, false},
	} {
		if got := (Adapter{}).InUse(c.printed, c.err); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
