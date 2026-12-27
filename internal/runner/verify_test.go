package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func check(t *testing.T, command string) Check {
	t.Helper()
	dir := t.TempDir()
	return Check{TaskID: 1, Dir: dir, Command: command, Log: CheckLog(dir, "1a", time.Now()), Timeout: 20 * time.Second}
}

func TestVerifierRun(t *testing.T) {
	for name, c := range map[string]struct {
		command string
		code    int
		summary string
		log     string
	}{
		"passes":        {"echo tamam; pwd >/dev/null", 0, "geçti", "tamam\n"},
		"fails":         {"echo hata >&2; exit 3", 3, "çıkış kodu 3", "hata\n"},
		"counts":        {"echo '--- FAIL: TestA (0.00s)'; echo '--- FAIL: TestB (0.00s)'; exit 1", 1, "2 test kırık", ""},
		"unknown":       {"no-such-command-kule 2>/dev/null", 127, "çıkış kodu 127", ""},
		"reads nothing": {"cat; echo bitti", 0, "geçti", "bitti\n"},
	} {
		t.Run(name, func(t *testing.T) {
			v, k := Verifier{Path: os.Getenv("PATH")}, check(t, c.command)
			got, err := v.Run(t.Context(), k)
			if err != nil || got.ExitCode != c.code || got.Summary != c.summary {
				t.Errorf("%+v %v", got, err)
			}
			if raw, _ := os.ReadFile(k.Log); c.log != "" && string(raw) != c.log {
				t.Errorf("log %q", raw)
			}
		})
	}
}

func TestVerifierTimeoutKillsChildren(t *testing.T) {
	v, k := Verifier{Path: os.Getenv("PATH")}, check(t, "sleep 60 & echo $! > pid; wait")
	k.Timeout = 300 * time.Millisecond
	start := time.Now()
	got, err := v.Run(t.Context(), k)
	if err != nil || got.ExitCode == 0 || !strings.HasPrefix(got.Summary, "zaman aşımı") || time.Since(start) > 5*time.Second {
		t.Fatalf("%+v %v", got, err)
	}
	gone(t, k.Dir)
}

func TestVerifierLeavesNothingBehind(t *testing.T) {
	v, k := Verifier{Path: os.Getenv("PATH")}, check(t, "sleep 60 & echo $! > pid")
	if got, err := v.Run(t.Context(), k); err != nil || got.ExitCode != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	gone(t, k.Dir)
}

// gone waits until the process named in dir/pid has ended.
func gone(t *testing.T, dir string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
	}
	t.Errorf("process %d is still alive", pid)
}

func TestVerifierOnePerTask(t *testing.T) {
	v, k := &Verifier{Path: os.Getenv("PATH")}, check(t, "touch started; sleep 60")
	done := make(chan error, 1)
	go func() { _, err := v.Run(context.Background(), k); done <- err }()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(k.Dir, "started")); err == nil {
			break
		}
	}
	if _, err := v.Run(t.Context(), k); !errors.Is(err, ErrCheckRunning) {
		t.Errorf("got %v", err)
	}
	other := check(t, "true")
	other.TaskID = 2
	if _, err := v.Run(t.Context(), other); err != nil {
		t.Errorf("another task must not wait: %v", err)
	}
	v.Cancel(1)
	if err := <-done; !errors.Is(err, ErrCheckCancelled) {
		t.Errorf("got %v", err)
	}
	if _, err := v.Run(t.Context(), other); err != nil {
		t.Error(err)
	}
}

func TestVerifierLargeOutput(t *testing.T) {
	v, k := Verifier{Path: os.Getenv("PATH")}, check(t, "head -c 10485760 /dev/zero | tr '\\0' 'x'; echo; echo '--- FAIL: TestA'; exit 1")
	got, err := v.Run(t.Context(), k)
	if err != nil || got.Summary != "1 test kırık" {
		t.Fatalf("%+v %v", got, err)
	}
	if info, err := os.Stat(k.Log); err != nil || info.Size() < 10<<20 {
		t.Error(info, err)
	}
	if tail, err := Tail(k.Log, 1, 4096); err != nil || tail != "--- FAIL: TestA" {
		t.Errorf("%.80q %v", tail, err)
	}
}

func TestSummary(t *testing.T) {
	for name, c := range map[string]struct{ out, want string }{
		"go":          {"=== RUN\n--- FAIL: TestA (0.0s)\n    --- FAIL: TestA/x (0.0s)\n    a_test.go:1: x\nFAIL\nFAIL\tx\t0.1s\nok  \ty\t0.1s\n", "1 test kırık"},
		"go build":    {"# x\n./a.go:1:1: syntax error\nFAIL\tx [build failed]\nFAIL\n", "derlenmedi"},
		"vitest":      {"\x1b[2m Test Files \x1b[22m 1 failed | 3 passed (4)\n\x1b[2m      Tests \x1b[22m \x1b[31m2 failed\x1b[39m | 10 passed (12)\n", "2 test kırık"},
		"jest":        {"Test Suites: 1 failed, 1 total\nTests:       3 failed, 2 passed, 5 total\n", "3 test kırık"},
		"node":        {"# tests 4\n# pass 3\n# fail 1\n", "1 test kırık"},
		"mocha":       {"  5 passing (4ms)\n  2 failing\n", "2 test kırık"},
		"pytest":      {"==== 4 failed, 3 passed in 0.12s ====\n", "4 test kırık"},
		"cargo":       {"test result: FAILED. 1 passed; 2 failed; 0 ignored\n", "2 test kırık"},
		"npm":         {"npm error Missing script: \"tset\"\n", "çıkış kodu 1"},
		"unknown":     {"bir şeyler oldu\n", "çıkış kodu 1"},
		"empty":       {"", "çıkış kodu 1"},
		"binary junk": {"\x00\xff\xfe", "çıkış kodu 1"},
	} {
		if got, err := Summary(strings.NewReader(c.out), 1); err != nil || got != c.want {
			t.Errorf("%s: got %q, want %q (%v)", name, got, c.want, err)
		}
	}
}
