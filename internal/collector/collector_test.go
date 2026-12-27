package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"kule/internal/spool"
	"kule/internal/store"
)

type recorder struct {
	decide func(context.Context, Incoming) Decision
	mu     sync.Mutex
	got    []Incoming
	fail   bool
}

func (r *recorder) HandleEvent(in Incoming) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.got = append(r.got, in)
	if r.fail {
		return errors.New("boom")
	}
	return nil
}

func (r *recorder) HandlePermission(ctx context.Context, in Incoming) Decision {
	return r.decide(ctx, in)
}

func (r *recorder) HandleListen(_ context.Context, agent string, body []byte) Mail {
	return Mail{Text: agent + " " + string(body)}
}

func setup(t *testing.T) (Options, *recorder) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "kule.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	rec := &recorder{}
	return Options{
		Token: "secret", Agents: []string{"claude", "codex"}, Store: st, Handler: rec, Now: time.Now,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}, rec
}

func listen(t *testing.T, opts Options) *Server {
	t.Helper()
	s, err := Listen(0, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func send(t *testing.T, s *Server, method, path, token, body string, headers ...string) int {
	t.Helper()
	req, err := http.NewRequest(method, "http://"+s.Addr()+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func rawCount(t *testing.T, st *store.Store) int {
	t.Helper()
	rows, err := st.UnprocessedRaw()
	if err != nil {
		t.Fatal(err)
	}
	return len(rows)
}

func TestRequests(t *testing.T) {
	opts, rec := setup(t)
	s := listen(t, opts)
	huge := `{"a":"` + strings.Repeat("x", MaxBody) + `"}`
	for _, c := range []struct {
		name, method, path, token, body string
		status, stored                  int
	}{
		{"health", "GET", "/v1/health", "secret", "", 200, 0},
		{"health without token", "GET", "/v1/health", "", "", 401, 0},
		{"no token", "POST", "/v1/events/claude", "", `{}`, 401, 0},
		{"wrong token", "POST", "/v1/events/claude", "secreT", `{}`, 401, 0},
		{"wrong method", "GET", "/v1/events/claude", "secret", "", 405, 0},
		{"unknown agent", "POST", "/v1/events/gemini", "secret", `{}`, 404, 0},
		{"unknown path", "POST", "/v1/nope", "secret", `{}`, 404, 0},
		{"not json", "POST", "/v1/events/claude", "secret", `{`, 400, 0},
		{"too large", "POST", "/v1/events/claude", "secret", huge, 413, 0},
		{"claude", "POST", "/v1/events/claude", "secret", `{"x":1}`, 204, 1},
		{"codex", "POST", "/v1/events/codex", "secret", `{"x":2}`, 204, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := send(t, s, c.method, c.path, c.token, c.body, HeaderTask, "2b", HeaderPlan, "7"); got != c.status {
				t.Errorf("status %d, want %d", got, c.status)
			}
			if got := rawCount(t, opts.Store); got != c.stored || len(rec.got) != c.stored {
				t.Errorf("stored %d, handled %d, want %d", got, len(rec.got), c.stored)
			}
		})
	}
	if in := rec.got[0]; in.Task != "2b" || in.Plan != "7" || in.Agent != "claude" || string(in.Body) != `{"x":1}` {
		t.Errorf("%+v", in)
	}
}

func TestSameEventCountsOnce(t *testing.T) {
	opts, rec := setup(t)
	s := listen(t, opts)
	for range 2 {
		if got := send(t, s, "POST", "/v1/events/claude", "secret", `{}`, HeaderEvent, "u1"); got != 204 {
			t.Fatal(got)
		}
	}
	if len(rec.got) != 1 {
		t.Fatalf("handled %d times", len(rec.got))
	}
}

func TestOnlyLoopback(t *testing.T) {
	opts, _ := setup(t)
	s := listen(t, opts)
	host, port, _ := net.SplitHostPort(s.Addr())
	if host != "127.0.0.1" {
		t.Fatalf("bound to %s", host)
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		ip := a.(*net.IPNet).IP
		if ip.IsLoopback() || ip.To4() == nil {
			continue
		}
		if c, err := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), port), 300*time.Millisecond); err == nil {
			c.Close()
			t.Fatalf("reachable through %s", ip)
		}
	}
}

func TestPortBusy(t *testing.T) {
	opts, _ := setup(t)
	s := listen(t, opts)
	_, text, _ := net.SplitHostPort(s.Addr())
	port, _ := strconv.Atoi(text)
	if _, err := Listen(port, opts); !errors.Is(err, ErrPortBusy) {
		t.Fatalf("got %v", err)
	}
}

func TestRecoverSpool(t *testing.T) {
	opts, rec := setup(t)
	path := filepath.Join(t.TempDir(), "spool", "events.jsonl")
	at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	for i := range 1000 {
		err := spool.Append(path, spool.Entry{UID: fmt.Sprint(i), At: at.Add(time.Duration(i) * time.Second), Agent: "claude", Task: "1a", Payload: []byte(fmt.Sprintf(`{"n":%d}`, i))})
		if err != nil {
			t.Fatal(err)
		}
		if i == 500 {
			f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
			f.WriteString("{broken\n\n")
			f.Close()
		}
	}
	if err := Recover(path, opts); err != nil {
		t.Fatal(err)
	}
	if len(rec.got) != 1000 {
		t.Fatalf("got %d", len(rec.got))
	}
	for i, in := range rec.got {
		if string(in.Body) != fmt.Sprintf(`{"n":%d}`, i) || !in.At.Equal(at.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("entry %d: %s at %s", i, in.Body, in.At)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatalf("spool not emptied: %v", err)
	}
}

func TestRecoverUninterpreted(t *testing.T) {
	opts, rec := setup(t)
	s := listen(t, opts)
	rec.fail = true
	if got := send(t, s, "POST", "/v1/events/codex", "secret", `{"x":1}`, HeaderTask, "2a", HeaderPlan, "3"); got != 204 {
		t.Fatalf("a stored event is accepted even when it cannot be interpreted: %d", got)
	}
	rec.fail = false
	if err := Recover(filepath.Join(t.TempDir(), "none"), opts); err != nil {
		t.Fatal(err)
	}
	if len(rec.got) != 2 || rec.got[1].Task != "2a" || rec.got[1].Plan != "3" || rec.got[1].RawID != rec.got[0].RawID {
		t.Fatalf("%+v", rec.got)
	}
}

func TestPermissionWaitsForTheAnswer(t *testing.T) {
	defer func(d time.Duration) { readTimeout = d }(readTimeout)
	readTimeout = 100 * time.Millisecond
	opts, rec := setup(t)
	rec.decide = func(ctx context.Context, in Incoming) Decision {
		if in.RawID == 0 || in.Task != "2b" {
			t.Errorf("%+v", in)
		}
		select {
		case <-ctx.Done():
			return Ask
		case <-time.After(400 * time.Millisecond): // longer than the read timeout
			return Deny
		}
	}
	s := listen(t, opts)
	ask := func(ctx context.Context, uid string) (Answer, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+s.Addr()+"/v1/permission/claude", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set(HeaderTask, "2b")
		req.Header.Set(HeaderEvent, uid)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return Answer{}, err
		}
		defer res.Body.Close()
		var a Answer
		return a, json.NewDecoder(res.Body).Decode(&a)
	}
	if a, err := ask(t.Context(), "u1"); err != nil || a.Decision != Deny {
		t.Errorf("%+v %v", a, err)
	}
	if a, err := ask(t.Context(), "u1"); err != nil || a.Decision != Ask {
		t.Errorf("a repeated request has no one to ask: %+v %v", a, err)
	}

	// An agent that hangs up ends the wait.
	left := make(chan struct{})
	rec.decide = func(ctx context.Context, _ Incoming) Decision { <-ctx.Done(); close(left); return Ask }
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := ask(ctx, "u2"); err == nil {
		t.Error("the client gave up, there must be an error")
	}
	select {
	case <-left:
	case <-time.After(3 * time.Second):
		t.Error("the handler still waits")
	}
	if code := send(t, s, "POST", "/v1/permission/other", "secret", "{}"); code != http.StatusNotFound {
		t.Error(code)
	}
}

func TestListen(t *testing.T) {
	opts, _ := setup(t)
	s := listen(t, opts)
	for name, c := range map[string]struct {
		path, token, body string
		want              int
	}{
		"message":       {"/v1/listen/claude", "secret", `{"session_id":"s"}`, http.StatusOK},
		"no token":      {"/v1/listen/claude", "", `{}`, http.StatusUnauthorized},
		"unknown agent": {"/v1/listen/other", "secret", `{}`, http.StatusNotFound},
		"not json":      {"/v1/listen/claude", "secret", `x`, http.StatusBadRequest},
	} {
		if got := send(t, s, http.MethodPost, c.path, c.token, c.body); got != c.want {
			t.Errorf("%s: %d", name, got)
		}
	}
}
