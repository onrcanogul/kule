package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/spool"
)

// postTimeout bounds how long an agent waits when kule is slow or gone.
const postTimeout = 300 * time.Millisecond

// hook implements `kulectl hook <agent> [--decide]`. The agent runs it on
// every step, so whatever goes wrong it stays silent and succeeds.
func hook(args []string, stdin io.Reader, stdout io.Writer) int {
	paths, err := config.Locate()
	if err != nil {
		return 0
	}
	defer func() {
		if r := recover(); r != nil {
			logHook(paths, fmt.Errorf("panic: %v", r))
		}
	}()
	if err := forward(paths, args, stdin, stdout); err != nil {
		logHook(paths, err)
	}
	return 0
}

func forward(paths config.Paths, args []string, stdin io.Reader, stdout io.Writer) error {
	body, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("agent adı yok")
	}
	if !json.Valid(body) {
		return fmt.Errorf("%s: geçersiz JSON (%d bayt)", args[0], len(body))
	}
	e := spool.Entry{
		UID: rand.Text(), At: time.Now(), Agent: args[0],
		Plan: os.Getenv("KULE_PLAN_ID"), Task: os.Getenv("KULE_TASK_ID"), Payload: slim(body),
	}
	if err := post(paths, e); err != nil {
		if err := spool.Append(paths.Spool(), e); err != nil {
			return fmt.Errorf("olay kayboldu: %w", err)
		}
	}
	return nil
}

func post(paths config.Paths, e spool.Entry) error {
	ctx, cancel := context.WithTimeout(context.Background(), postTimeout)
	defer cancel()
	path := "/v1/events/" + e.Agent
	if e.Agent == collector.Self {
		path = "/v1/tasks/done"
	}
	res, err := request(ctx, paths, path, e)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return errUnmatched
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("collector: %s", res.Status)
	}
	return nil
}

func request(ctx context.Context, paths config.Paths, path string, e spool.Entry) (*http.Response, error) {
	token, err := os.ReadFile(paths.Token())
	if err != nil {
		return nil, err // the app has never run
	}
	cfg, _ := config.Load(paths) // a broken file still yields usable defaults
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d%s", cfg.Port, path), bytes.NewReader(e.Payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+string(bytes.TrimSpace(token)))
	req.Header.Set(collector.HeaderEvent, e.UID)
	req.Header.Set(collector.HeaderPlan, e.Plan)
	req.Header.Set(collector.HeaderTask, e.Task)
	client := http.Client{Transport: &http.Transport{Proxy: nil}} // never through a proxy
	return client.Do(req)
}

// slim drops tool output, then tool input, from payloads over the collector's
// limit. kule reads neither from finished tool calls.
func slim(body []byte) []byte {
	if len(body) <= collector.MaxBody {
		return body
	}
	var doc map[string]json.RawMessage
	if json.Unmarshal(body, &doc) != nil {
		return body
	}
	for _, key := range []string{"tool_response", "tool_input", "prompt"} {
		if _, ok := doc[key]; !ok {
			continue
		}
		doc[key] = json.RawMessage(`"(kule: çok büyük, atlandı)"`)
		if out, err := json.Marshal(doc); err == nil && len(out) <= collector.MaxBody {
			return out
		}
	}
	return body
}

func logHook(paths config.Paths, err error) {
	if os.MkdirAll(paths.Logs(), 0o700) != nil {
		return
	}
	f, openErr := os.OpenFile(filepath.Join(paths.Logs(), "hook.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if openErr != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %v\n", time.Now().Format(time.RFC3339), err)
}
