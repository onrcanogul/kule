package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"kule/internal/agents"
	"kule/internal/agents/claude"
	"kule/internal/agents/hookjson"
	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/spool"
)

// postTimeout bounds how long an agent waits when kule is slow or gone.
const postTimeout = 300 * time.Millisecond

// hook implements `kulectl hook <agent> [--decide]`. The agent runs it on
// every step, so whatever goes wrong it stays silent and succeeds.
func hook(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	paths, err := config.Locate()
	if err != nil {
		return 0
	}
	defer func() {
		if r := recover(); r != nil {
			logHook(paths, fmt.Errorf("panic: %v", r))
		}
	}()
	if len(args) == 2 && args[1] == claude.ListenArg {
		text, err := listen(paths, args[0], stdin)
		if err != nil {
			logHook(paths, err)
		}
		if text == "" {
			return 0
		}
		fmt.Fprintln(stderr, text)
		return wakeCode
	}
	if err := forward(paths, args, stdin, stdout); err != nil {
		logHook(paths, err)
	}
	return 0
}

// wakeCode is the exit code of a background hook that has Claude Code go on
// with what the hook wrote to standard error.
// Reference: https://code.claude.com/docs/en/hooks
const wakeCode = 2

var listenStep = 5 * time.Second // between two looks for kule, and for the agent

// listen waits next to an idle session until kule has a message for it. It
// runs in the background, so it holds nobody up, and it survives a restart of
// kule. It ends with the agent that started it.
func listen(paths config.Paths, agent string, stdin io.Reader) (string, error) {
	body, err := io.ReadAll(stdin)
	if err != nil || !json.Valid(body) {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), claude.ListenFor)
	defer cancel()
	parent := os.Getppid()
	go func() {
		for ctx.Err() == nil {
			time.Sleep(listenStep)
			if os.Getppid() != parent { // orphaned
				cancel()
			}
		}
	}()
	for ctx.Err() == nil {
		var mail collector.Mail
		res, err := request(ctx, paths, "/v1/listen/"+agent, spool.Entry{Payload: slim(body)})
		if err == nil {
			err = json.NewDecoder(res.Body).Decode(&mail)
			res.Body.Close()
			if res.StatusCode >= 400 { // an older kule, or not ours to answer
				return "", nil
			}
		}
		if err == nil && (mail.Text != "" || mail.Over) {
			return mail.Text, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(listenStep):
		}
	}
	return "", nil
}

func forward(paths config.Paths, args []string, stdin io.Reader, stdout io.Writer) error {
	body, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return i18n.Err("agent name missing")
	}
	if !json.Valid(body) {
		return i18n.Err("%s: invalid JSON (%d bytes)", args[0], len(body))
	}
	e := spool.Entry{
		UID: rand.Text(), At: time.Now(), Agent: args[0],
		Plan: os.Getenv("KULE_PLAN_ID"), Task: os.Getenv("KULE_TASK_ID"), Payload: slim(body),
	}
	deliver := func() error { return post(paths, e) }
	if len(args) > 1 && args[1] == "--decide" {
		deliver = func() error { return decide(paths, e, stdout) }
	}
	if err := deliver(); err != nil {
		if err := spool.Append(paths.Spool(), e); err != nil {
			return i18n.Err("event lost: %w", err)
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

// decide waits for the user's answer to a permission request and prints it in
// the agent's own format. No output means the agent asks in its terminal.
func decide(paths config.Paths, e spool.Entry, stdout io.Writer) error {
	adapter, ok := agents.All[e.Agent]
	if !ok {
		return i18n.Err("unknown agent: %s", e.Agent)
	}
	cfg, _ := config.Load(paths)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.PermissionWait+10*time.Second)
	defer cancel()
	res, err := request(ctx, paths, "/v1/permission/"+e.Agent, e)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("collector: %s", res.Status)
	}
	var answer collector.Answer
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		return err
	}
	switch answer.Decision {
	case collector.Allow, collector.Deny:
		_, err = stdout.Write(adapter.PermissionResponse(answer.Decision == collector.Allow, i18n.T("denied in kule")))
		return err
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
	client := http.Client{Transport: &http.Transport{ // never through a proxy
		DialContext: (&net.Dialer{Timeout: postTimeout}).DialContext,
	}}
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
		doc[key] = json.RawMessage(`"` + hookjson.Dropped + `"`)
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
