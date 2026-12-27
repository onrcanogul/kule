// Package collector receives hook events over loopback HTTP. It stores every
// event untouched before anyone interprets it.
package collector

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"kule/internal/i18n"
	"kule/internal/spool"
	"kule/internal/store"
)

// Request headers set by kulectl.
const (
	HeaderPlan  = "X-Kule-Plan"
	HeaderTask  = "X-Kule-Task"
	HeaderEvent = "X-Kule-Event" // unique id, so a retried event counts once
)

// MaxBody is the largest accepted payload.
const MaxBody = 1 << 20

var readTimeout = 10 * time.Second // shorter in tests

// RawKind marks events that have not been interpreted.
const RawKind = "raw"

// Self is the agent name on events that come from kule's own commands.
const Self = "kule"

// ErrNoTask is returned by a handler when an event belongs to no task.
var ErrNoTask = errors.New("event matches no task")

// ErrPortBusy means another process listens on the configured port.
var ErrPortBusy = i18n.Err("is in use")

// Incoming is one stored raw event.
type Incoming struct {
	RawID int64
	Agent string
	Plan  string // KULE_PLAN_ID of the sender, may be empty
	Task  string // KULE_TASK_ID of the sender, may be empty
	Body  []byte
	At    time.Time
}

// Decision answers a permission request.
type Decision string

const (
	Allow Decision = "allow"
	Deny  Decision = "deny"
	Ask   Decision = "ask" // no answer from kule: the agent asks in its terminal
)

// Answer is the body of a permission response.
type Answer struct {
	Decision Decision `json:"decision"`
}

// Mail is the answer to a session that waits for a message.
type Mail struct {
	Text string `json:"text,omitempty"`
	// Over ends the wait without a message. With neither, kule went away and
	// the session asks again.
	Over bool `json:"over,omitempty"`
}

// Handler interprets events after they are stored.
type Handler interface {
	HandleEvent(Incoming) error
	// HandlePermission blocks until the user decides, the request expires or
	// ctx ends because the agent went away.
	HandlePermission(context.Context, Incoming) Decision
	// HandleListen blocks until there is a message for the session that sent
	// the hook payload, or ctx ends because the session went away. The payload
	// is not an event: the session reports the end of its turn on its own.
	HandleListen(ctx context.Context, agent string, body []byte) Mail
}

type Options struct {
	Token   string
	Agents  []string // accepted agent names
	Store   *store.Store
	Handler Handler
	Log     *slog.Logger
	Now     func() time.Time
}

type Server struct {
	opts Options
	http *http.Server
	ln   net.Listener
}

// Listen binds the loopback port and starts serving.
func Listen(port int, opts Options) (*Server, error) {
	ln, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if errors.Is(err, syscall.EADDRINUSE) {
		return nil, i18n.Err("port %d %w", port, ErrPortBusy)
	}
	if err != nil {
		return nil, err
	}
	s := &Server{opts: opts, ln: ln}
	s.http = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: readTimeout}
	go func() {
		if err := s.http.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			opts.Log.Error("collector stopped", "error", err)
		}
	}()
	return s, nil
}

// Addr is the bound address.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Close stops accepting events and waits briefly for running ones.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.http.Shutdown(ctx); err != nil {
		return s.http.Close()
	}
	return nil
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	mux.HandleFunc("POST /v1/events/{agent}", s.event)
	mux.HandleFunc("POST /v1/permission/{agent}", s.permission)
	mux.HandleFunc("POST /v1/listen/{agent}", s.listen)
	mux.HandleFunc("POST /v1/tasks/done", s.done)
	return s.authorized(mux)
}

func (s *Server) authorized(next http.Handler) http.Handler {
	want := []byte("Bearer " + s.opts.Token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.opts.Token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// receive reads, checks and stores the body of a request. It reports false
// after writing an error response.
func (s *Server) receive(w http.ResponseWriter, r *http.Request, agent string) (Incoming, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
		return Incoming{}, false
	case err != nil:
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return Incoming{}, false
	case !json.Valid(body):
		http.Error(w, "not JSON", http.StatusBadRequest)
		return Incoming{}, false
	}
	in := Incoming{
		Agent: agent, Plan: r.Header.Get(HeaderPlan), Task: r.Header.Get(HeaderTask), Body: body, At: s.opts.Now(),
	}
	if in.RawID, err = s.save(r.Header.Get(HeaderEvent), in); err != nil {
		s.opts.Log.Error("event not stored", "agent", agent, "error", err)
		http.Error(w, "not stored", http.StatusInternalServerError)
		return in, false
	}
	return in, true
}

func (s *Server) event(w http.ResponseWriter, r *http.Request) {
	in, ok := s.agentEvent(w, r)
	if !ok {
		return
	}
	s.handle(in)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) agentEvent(w http.ResponseWriter, r *http.Request) (Incoming, bool) {
	agent := r.PathValue("agent")
	if !slices.Contains(s.opts.Agents, agent) {
		http.Error(w, "unknown agent", http.StatusNotFound)
		return Incoming{}, false
	}
	return s.receive(w, r, agent)
}

// permission holds the request open until there is an answer.
func (s *Server) permission(w http.ResponseWriter, r *http.Request) {
	in, ok := s.agentEvent(w, r)
	if !ok {
		return
	}
	// The read timeout would otherwise end the wait: the server keeps reading
	// to notice when the agent hangs up.
	if err := http.NewResponseController(w).SetReadDeadline(time.Time{}); err != nil {
		s.opts.Log.Error("permission wait", "error", err)
	}
	answer := Answer{Decision: Ask}
	if in.RawID != 0 {
		answer.Decision = s.opts.Handler.HandlePermission(r.Context(), in)
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(answer); err != nil && r.Context().Err() == nil {
		s.opts.Log.Error("permission answer", "error", err)
	}
}

// listen holds the request of an idle session open until there is a message.
func (s *Server) listen(w http.ResponseWriter, r *http.Request) {
	agent := r.PathValue("agent")
	if !slices.Contains(s.opts.Agents, agent) {
		http.Error(w, "unknown agent", http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	if err != nil || !json.Valid(body) {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	if err := http.NewResponseController(w).SetReadDeadline(time.Time{}); err != nil { // as for a permission
		s.opts.Log.Error("listening session", "error", err)
	}
	mail := s.opts.Handler.HandleListen(r.Context(), agent, body)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(mail); err != nil && r.Context().Err() == nil {
		s.opts.Log.Error("message not delivered", "error", err)
	}
}

// done takes `kulectl task done`. Its caller wants to know whether the report
// reached a task.
func (s *Server) done(w http.ResponseWriter, r *http.Request) {
	in, ok := s.receive(w, r, Self)
	if !ok {
		return
	}
	if err := s.handle(in); errors.Is(err, ErrNoTask) {
		http.Error(w, "no such task", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// save appends the raw event. A zero id means it was stored before.
func (s *Server) save(uid string, in Incoming) (int64, error) {
	return s.opts.Store.AppendEvent(store.EventRow{
		UID: uid, ReceivedAt: in.At, Agent: in.Agent, Kind: RawKind, Summary: in.Plan + "/" + in.Task, Raw: string(in.Body),
	})
}

// handle passes a stored event on. The event is safe on disk by now, so a
// failure here is logged and picked up again by Recover.
func (s *Server) handle(in Incoming) error {
	if in.RawID == 0 {
		return nil
	}
	err := s.opts.Handler.HandleEvent(in)
	if err != nil {
		s.opts.Log.Error("event not interpreted", "raw", in.RawID, "agent", in.Agent, "error", err)
	}
	return err
}

// Recover brings the database up to date before live events arrive: first the
// events stored but not interpreted, then those spooled while the app was closed.
func Recover(spoolPath string, opts Options) error {
	s := &Server{opts: opts}
	rows, err := opts.Store.UnprocessedRaw()
	if err != nil {
		return err
	}
	for _, r := range rows {
		plan, task, _ := strings.Cut(r.Summary, "/")
		s.handle(Incoming{RawID: r.ID, Agent: r.Agent, Plan: plan, Task: task, Body: []byte(r.Raw), At: r.ReceivedAt})
	}
	return DrainSpool(spoolPath, opts)
}

// DrainSpool takes in events that hooks could not deliver.
func DrainSpool(spoolPath string, opts Options) error {
	s := &Server{opts: opts}
	return spool.Drain(spoolPath, func(e spool.Entry) error {
		if e.Agent != Self && !slices.Contains(opts.Agents, e.Agent) || len(e.Payload) == 0 {
			opts.Log.Warn("spool entry skipped", "agent", e.Agent)
			return nil
		}
		if e.At.IsZero() {
			e.At = opts.Now()
		}
		in := Incoming{Agent: e.Agent, Plan: e.Plan, Task: e.Task, Body: e.Payload, At: e.At}
		var err error
		if in.RawID, err = s.save(e.UID, in); err != nil {
			return err
		}
		s.handle(in)
		return nil
	}, func(line []byte, err error) {
		opts.Log.Warn("broken spool line skipped", "bytes", len(line), "error", err)
	})
}
