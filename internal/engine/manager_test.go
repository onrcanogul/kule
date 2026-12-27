package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"kule/internal/collector"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// managedBy starts an engine whose manager answers with say, and one session
// outside the plan.
func managedBy(t *testing.T, say func(question string) (string, error)) (*fixture, store.Session) {
	t.Helper()
	before := listenSettle
	listenSettle = 0
	t.Cleanup(func() { listenSettle = before })
	f := start(t, testPlan)
	f.run.set(func() {
		f.run.prints = "codex-cli 1"
		f.run.answers = func(_, question string) (string, error) {
			answer, err := say(question)
			if err != nil {
				return "", err
			}
			text, _ := json.Marshal(answer)
			return `{"type":"thread.started","thread_id":"t1"}` + "\n" + `{"type":"item.completed","item":{"type":"agent_message","text":` + string(text) + `}}`, nil
		}
	})
	return f, f.outside("s-one")
}

func (f *fixture) outside(id string) store.Session {
	f.t.Helper()
	x, err := f.store.SaveSession(store.Session{Agent: "claude", AgentSession: id, Cwd: f.repo, StartedAt: f.now()})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.store.SeeSession(x.ID, "", state.Running, "", f.now()); err != nil {
		f.t.Fatal(err)
	}
	return x
}

// ends is what the engine does when a session's turn is over.
func (f *fixture) ends(id int64, reply string) {
	f.t.Helper()
	if err := f.store.SeeSession(id, "", state.Idle, "", f.now()); err != nil {
		f.t.Fatal(err)
	}
	x, err := f.store.Session(id)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.report(x, state.SessionDetail{Reply: reply}, state.Outcome{Kind: state.OutcomeDone, Text: reply}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) listens(ctx context.Context, id string) chan collector.Mail {
	f.t.Helper()
	return f.listensAt(ctx, "claude/stop", id)
}

func (f *fixture) listensAt(ctx context.Context, event, id string) chan collector.Mail {
	f.t.Helper()
	out := make(chan collector.Mail, 1)
	body := sample(f.t, event, map[string]any{"session_id": id, "cwd": f.repo})
	go func() { out <- f.HandleListen(ctx, "claude", body) }()
	return out
}

func (f *fixture) listening(id int64) {
	f.t.Helper()
	eventually(f.t, "the session to listen", func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, b := range f.boxes {
			if b.session == id {
				return true
			}
		}
		return false
	})
}

func (f *fixture) relays(kind, status string) []snapshot.Relay {
	f.t.Helper()
	out := []snapshot.Relay{}
	if m := f.snap().Manager; m != nil {
		for _, r := range m.Relays {
			if r.Kind == kind && r.Status == status {
				out = append(out, r)
			}
		}
	}
	return out
}

func (f *fixture) settled() {
	f.t.Helper()
	eventually(f.t, "the manager to finish", func() bool {
		m := f.snap().Manager
		return m != nil && m.AskedAt == ""
	})
}

func message(id int64, text string) string {
	return fmt.Sprintf(`{"note":"next step","messages":[{"session":"s%d","text":%q}]}`, id, text)
}

func answered(t *testing.T, mail chan collector.Mail) collector.Mail {
	t.Helper()
	select {
	case m := <-mail:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("no answer to the listening session")
		return collector.Mail{}
	}
}

func TestManagerMessageWaitsForApproval(t *testing.T) {
	questions := make(chan string, 9)
	var f *fixture
	var x store.Session
	f, x = managedBy(t, func(q string) (string, error) { questions <- q; return message(x.ID, "build the menu"), nil })
	f.ends(x.ID, "nobody asked") // no manager yet
	if err := f.ConnectManager("t1", "gm", "the game is called X", ""); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, "the game is called X") || strings.Contains(q, "nobody asked") || !strings.Contains(q, sessionMark(x.ID)+" |") {
		t.Errorf("%s", q)
	}
	f.settled()
	mail := f.listens(t.Context(), "s-one")
	f.listening(x.ID)
	open := f.relays(store.RelayMessage, store.RelayProposed)
	if len(open) != 1 || open[0].Text != "build the menu" || open[0].SessionName == "" || len(f.relays(store.RelayNote, store.RelayDone)) != 1 {
		t.Fatalf("%+v", f.snap().Manager)
	}
	select {
	case m := <-mail:
		t.Fatalf("sent without approval: %+v", m)
	case <-time.After(50 * time.Millisecond):
	}
	if err := f.AnswerRelay(open[0].ID, "send"); err != nil {
		t.Fatal(err)
	}
	if m := answered(t, mail); !strings.HasSuffix(m.Text, "build the menu") {
		t.Errorf("%+v", m)
	}
	if s, _ := f.store.Session(x.ID); s.Status != state.Running {
		t.Errorf("%+v", s)
	}
	if err := f.AnswerRelay(open[0].ID, "send"); err == nil {
		t.Error("sent twice")
	}
	f.ends(x.ID, "the menu is there")
	if q := <-questions; !strings.Contains(q, "the menu is there") {
		t.Errorf("%s", q)
	}
	f.settled()
	open = f.relays(store.RelayMessage, store.RelayProposed)
	if err := f.AnswerRelay(open[0].ID, "drop"); err != nil {
		t.Fatal(err)
	}
	if err := f.TellManager("take a break"); err != nil {
		t.Fatal(err)
	}
	if q := <-questions; !strings.Contains(q, "held back your message to "+sessionMark(x.ID)) || !strings.Contains(q, "take a break") {
		t.Errorf("%s", q)
	}
}

func TestAutomaticMessagesStopAfterAWhile(t *testing.T) {
	var f *fixture
	var x store.Session
	f, x = managedBy(t, func(string) (string, error) { return message(x.ID, "go on"), nil })
	if err := f.ConnectManager("t1", "", "", ""); err != nil {
		t.Fatal(err)
	}
	f.settled()
	if err := f.AnswerRelay(f.relays(store.RelayMessage, store.RelayProposed)[0].ID, "drop"); err != nil {
		t.Fatal(err)
	}
	if err := f.SetManagerAuto(true); err != nil {
		t.Fatal(err)
	}
	for i := range maxStreak {
		mail := f.listens(t.Context(), "s-one")
		f.listening(x.ID)
		f.ends(x.ID, fmt.Sprintf("step %d", i))
		if m := answered(t, mail); !strings.HasSuffix(m.Text, "go on") {
			t.Fatalf("%d: %+v", i, m)
		}
		f.settled()
	}
	f.ends(x.ID, "one too many")
	f.settled()
	open := f.relays(store.RelayMessage, store.RelayProposed)
	if len(open) != 1 {
		t.Fatalf("%+v", f.snap().Manager.Relays)
	}
	if err := f.AnswerRelay(open[0].ID, "send"); err != nil {
		t.Fatal(err)
	}
	if n, err := f.store.AutoStreak(x.ID); err != nil || n != 0 {
		t.Error(n, err)
	}
	// It was sent while nobody listened: the next turn's end picks it up.
	if m := answered(t, f.listens(t.Context(), "s-one")); !strings.HasSuffix(m.Text, "go on") {
		t.Errorf("%+v", m)
	}
}

func TestManagerFailureKeepsTheReports(t *testing.T) {
	fail := true
	questions := make(chan string, 9)
	f, x := managedBy(t, func(q string) (string, error) {
		questions <- q
		if fail {
			return "", errors.New("usage limit")
		}
		return `{"note":"","messages":[{"session":"s999","text":"hi"}]}`, nil
	})
	if err := f.ConnectManager("t1", "", "hello", ""); err != nil {
		t.Fatal(err)
	}
	<-questions
	eventually(t, "the error", func() bool { return strings.Contains(f.snap().Manager.Error, "usage limit") })
	fail = false
	f.ends(x.ID, "done here")
	if q := <-questions; !strings.Contains(q, "hello") || !strings.Contains(q, "done here") {
		t.Errorf("%s", q)
	}
	f.settled()
	if m := f.snap().Manager; m.Error != "" || len(f.relays(store.RelayMessage, store.RelayProposed)) != 0 || len(f.relays(store.RelayNote, store.RelayDone)) != 1 {
		t.Errorf("a message for nobody is shown to the user: %+v", m)
	}
	if err := f.DisconnectManager(); err != nil || f.snap().Manager != nil {
		t.Error(err)
	}
	if err := f.TellManager("x"); err == nil {
		t.Error("nobody is there")
	}
}

func TestListeningEnds(t *testing.T) {
	f, x := managedBy(t, func(string) (string, error) { return `{"note":"","messages":[]}`, nil })
	if m := answered(t, f.listens(t.Context(), "unknown")); !m.Over {
		t.Errorf("%+v", m)
	}
	first := f.listens(t.Context(), "s-one")
	f.listening(x.ID)
	ctx, leave := context.WithCancel(t.Context())
	second := f.listens(ctx, "s-one")
	if m := answered(t, first); !m.Over {
		t.Errorf("a newer one takes its place: %+v", m)
	}
	leave()
	answered(t, second)
	third := f.listens(t.Context(), "s-one")
	f.listening(x.ID)
	f.leaveListening("claude", state.Event{Kind: state.PromptSubmitted, AgentSession: "s-one"})
	if m := answered(t, third); !m.Over {
		t.Errorf("the user went on: %+v", m)
	}
	fourth := f.listens(t.Context(), "s-one")
	f.listening(x.ID)
	go f.Close()
	if m := answered(t, fourth); m.Over || m.Text != "" {
		t.Errorf("kule closed, the session asks again: %+v", m)
	}
}

func TestConversations(t *testing.T) {
	f, _ := managedBy(t, nil)
	f.run.set(func() {
		f.run.talks = `{"id":2,"result":{"data":[{"id":"a","name":"Game","cwd":"/g","updatedAt":1700000000}]}}`
	})
	if list, err := f.Conversations(); err != nil || len(list) != 1 || list[0].Name != "Game" {
		t.Errorf("%+v %v", list, err)
	}
	f.run.set(func() { f.run.prints = "" })
	f.managerPath = ""
	if _, err := f.Conversations(); err == nil {
		t.Error("codex is not there")
	}
}

func TestFollowingSessionsTakesNoPlan(t *testing.T) {
	f, _ := managedBy(t, func(string) (string, error) { return `{"note":"","messages":[]}`, nil })
	bare := repository(t, "")
	if err := os.Remove(filepath.Join(bare, "kule.yaml")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := f.AddProject(bare); err != nil {
		t.Fatal(err)
	}
	if p := f.snap().Problem; p == nil || p.Kind != snapshot.ProblemPlanMissing {
		t.Fatalf("%+v", p)
	}
	if err := f.ConnectManager("", "", "a game", ""); err != nil {
		t.Error(err)
	}
	if err := f.SetApproval("safe"); err != nil || f.snap().Approvals.Mode != "safe" {
		t.Error(err, f.snap().Approvals)
	}
}

func TestWebChatIsCarriedByTheUser(t *testing.T) {
	f, x := managedBy(t, func(string) (string, error) { t.Error("codex was asked"); return "", nil })
	opened := ""
	f.Engine.opts.OpenFile = func(link string) error { opened = link; return nil }
	for _, bad := range []string{"http://chatgpt.com/c/1", "https://example.com/c/1", "https://chatgpt.com.example.com/", "file:///etc/hosts", "chat"} {
		if err := f.ConnectManager("", "", "", bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
	const link = "https://chatgpt.com/c/1"
	if err := f.ConnectManager("", "", "", link); err != nil {
		t.Fatal(err)
	}
	if m := f.snap().Manager; !m.Web || m.Unasked != 1 || m.Copied || m.AskedAt != "" {
		t.Errorf("%+v", m)
	}
	if err := f.TakeManagerAnswer(message(x.ID, "early")); err == nil {
		t.Error("nothing was asked yet")
	}
	f.ends(x.ID, "the lobby works")
	q, err := f.ManagerQuestion()
	if err != nil || !strings.Contains(q, "the lobby works") || !strings.Contains(q, "```json") {
		t.Errorf("%s %v", q, err)
	}
	if err := f.OpenManagerChat(); err != nil || opened != link {
		t.Error(opened, err)
	}
	time.Sleep(2 * time.Millisecond)
	other := f.outside("s-two")
	f.ends(other.ID, "came later")
	for _, bad := range []string{"", "hello", q, `{"other":1}`} {
		if err := f.TakeManagerAnswer(bad); err == nil {
			t.Errorf("%.40q is no answer", bad)
		}
	}
	if err := f.TakeManagerAnswer("Sure {here}:\n```json\n" + message(x.ID, "build the menu") + "\n```\nGood luck"); err != nil {
		t.Fatal(err)
	}
	open := f.relays(store.RelayMessage, store.RelayProposed)
	if len(open) != 1 || open[0].Text != "build the menu" {
		t.Errorf("%+v", open)
	}
	if m := f.snap().Manager; m.Unasked != 1 || m.Copied {
		t.Errorf("what came after the question waits for the next one: %+v", m)
	}
	if q, err := f.ManagerQuestion(); err != nil || !strings.Contains(q, "came later") || strings.Contains(q, "the lobby works") {
		t.Errorf("%s %v", q, err)
	}
}

func TestChatOpenElsewhereGoesOnInACopy(t *testing.T) {
	f, x := managedBy(t, nil)
	f.run.set(func() {
		f.run.answers = func(string, string) (string, error) {
			args := f.run.lastArgs()
			id := args[len(args)-2]
			if slices.Contains(args, "resume") && id == "in-app" {
				return "", errors.New("codex exec: thread in-app already has an active writer (code -32600)")
			}
			return `{"type":"thread.started","thread_id":"copy"}` + "\n" + `{"type":"item.completed","item":{"type":"agent_message","text":"{\"note\":\"fine\",\"messages\":[]}"}}`, nil
		}
	})
	if err := f.ConnectManager("in-app", "game", "", ""); err != nil {
		t.Fatal(err)
	}
	thread := func() string {
		p, err := f.following()
		if err != nil {
			t.Fatal(err)
		}
		m, err := f.store.Manager(p.ID)
		if err != nil {
			t.Fatal(err)
		}
		return m.Thread
	}
	eventually(t, "the copy", func() bool { return thread() == "copy" })
	if m := f.snap().Manager; m.Name != "game" || m.Error != "" {
		t.Errorf("%+v", m)
	}
	f.ends(x.ID, "the lobby works")
	eventually(t, "the next question", func() bool { return f.snap().Manager.AskedAt == "" && len(f.run.argsOfAll()) == 3 })
	all := f.run.argsOfAll()
	for i, want := range [][2]string{{"resume", "in-app"}, {"fork", "in-app"}, {"resume", "copy"}} {
		if !slices.Contains(all[i], want[0]) || !slices.Contains(all[i], want[1]) {
			t.Errorf("%d: %q", i, all[i])
		}
	}
}

func TestUnansweredQuestionIsAskedAfterARestart(t *testing.T) {
	broken := true
	f, _ := managedBy(t, func(string) (string, error) {
		if broken {
			return "", errors.New("no network")
		}
		return `{"note":"fine","messages":[]}`, nil
	})
	if err := f.ConnectManager("t1", "game", "", ""); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the failure", func() bool { return f.snap().Manager.Error != "" })
	f.run.set(func() { broken = false })
	f.askAgain()
	eventually(t, "the answer", func() bool { m := f.snap().Manager; return m.Unasked == 0 && m.Error == "" })
	asked := len(f.run.argsOfAll())
	f.askAgain()
	if m := f.snap().Manager; m.AskedAt != "" || len(f.run.argsOfAll()) != asked {
		t.Errorf("nothing was left to ask: %+v", m)
	}
}

func TestSendOpensASessionThatDoesNotListen(t *testing.T) {
	var f *fixture
	var x store.Session
	f, x = managedBy(t, func(string) (string, error) { return message(x.ID, "build the menu"), nil })
	dir := filepath.Join(f.Engine.opts.Home, "Library/Application Support/Claude/claude-code-sessions/a/b")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "local_1.json"), `{"cliSessionId":"s-one"}`)
	opened := func() int {
		f.run.mu.Lock()
		defer f.run.mu.Unlock()
		return strings.Count(strings.Join(f.run.printed, ","), "/usr/bin/open claude://")
	}
	if err := f.ConnectManager("", "", "a shop", ""); err != nil {
		t.Fatal(err)
	}
	f.settled()
	first := f.relays(store.RelayMessage, store.RelayProposed)
	if len(first) != 1 {
		t.Fatalf("%+v", first)
	}
	// While the session works, the end of its turn takes the message.
	if err := f.AnswerRelay(first[0].ID, "send"); err != nil || opened() != 0 {
		t.Fatal(err, opened())
	}
	if m := answered(t, f.listensAt(t.Context(), "claude/session_start", "s-one")); !m.Over {
		t.Errorf("the user started it by writing: %+v", m)
	}
	f.ends(x.ID, "the lobby works")
	if m := answered(t, f.listensAt(t.Context(), "claude/session_start", "s-one")); !strings.Contains(m.Text, "build the menu") {
		t.Errorf("an opened session takes its message: %+v", m)
	}
	f.settled()
	next := f.relays(store.RelayMessage, store.RelayProposed)
	if len(next) != 1 {
		t.Fatalf("%+v", next)
	}
	if err := f.store.SeeSession(x.ID, "", state.Idle, "", f.now()); err != nil {
		t.Fatal(err)
	}
	if err := f.AnswerRelay(next[0].ID, "send"); err != nil || opened() != 1 {
		t.Errorf("%v, opened %d times", err, opened())
	}
}
