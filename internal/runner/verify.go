package runner

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"kule/internal/i18n"
)

// Verifier runs verify commands, at most one per task.
type Verifier struct {
	Env []string // what commands get to see; kule's own environment when empty

	mu      sync.Mutex
	running map[int64]context.CancelFunc
}

// Check is one verify run.
type Check struct {
	TaskID  int64
	Dir     string
	Command string
	Log     string // file that receives the output
	Timeout time.Duration
}

type CheckResult struct {
	ExitCode int
	Summary  string
}

var (
	ErrCheckRunning   = i18n.Err("the check of this task is already running")
	ErrCheckCancelled = i18n.Err("the check was stopped")
)

// CheckLog is where the output of a verify run goes.
func CheckLog(project, key string, now time.Time) string {
	return filepath.Join(project, ".kule", "verify", key+"-"+now.Format("20060102-150405.000")+".log")
}

// Cancel stops a task's check, if one runs.
func (v *Verifier) Cancel(taskID int64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if cancel := v.running[taskID]; cancel != nil {
		cancel()
	}
}

// Run executes the command with sh and waits for it. A command that fails is a
// result; an error means there is no result.
func (v *Verifier) Run(ctx context.Context, c Check) (CheckResult, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	v.mu.Lock()
	if v.running[c.TaskID] != nil {
		v.mu.Unlock()
		return CheckResult{}, ErrCheckRunning
	}
	if v.running == nil {
		v.running = map[int64]context.CancelFunc{}
	}
	v.running[c.TaskID] = cancel
	v.mu.Unlock()
	defer func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		delete(v.running, c.TaskID)
	}()
	return v.run(ctx, c)
}

func (v *Verifier) run(ctx context.Context, c Check) (res CheckResult, err error) {
	if err := os.MkdirAll(filepath.Dir(c.Log), 0o755); err != nil {
		return res, err
	}
	log, err := os.OpenFile(c.Log, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return res, err
	}
	defer func() { err = errors.Join(err, log.Close()) }()

	limited, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	cmd := exec.CommandContext(limited, "/bin/sh", "-c", c.Command)
	cmd.Dir = c.Dir
	cmd.Env = v.Env
	cmd.Stdout, cmd.Stderr = log, log // the command writes to the file itself
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	killGroup := func() error {
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); !errors.Is(err, syscall.ESRCH) {
			return err
		}
		return os.ErrProcessDone
	}
	cmd.Cancel = killGroup
	err = cmd.Run()
	if cmd.Process != nil {
		_ = killGroup() // whatever the command left in the background
	}
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return res, ErrCheckCancelled
	case limited.Err() != nil:
		return CheckResult{ExitCode: -1, Summary: i18n.T("timed out (%s)", shortDuration(c.Timeout))}, nil
	case errors.As(err, &exit):
		res.ExitCode = exit.ExitCode()
	case err != nil:
		return res, err
	}
	res.Summary, err = summarize(c.Log, res.ExitCode)
	return res, err
}

func shortDuration(d time.Duration) string {
	if d >= time.Minute && d%time.Minute == 0 {
		return i18n.T("%d min", d/time.Minute)
	}
	return i18n.T("%d s", max(1, int(d.Round(time.Second).Seconds())))
}

func summarize(path string, exitCode int) (string, error) {
	if exitCode == 0 {
		return i18n.T("passed"), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return Summary(f, exitCode)
}

var (
	ansi = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")
	// The closing lines of vitest, jest, node --test, mocha, pytest and cargo.
	failLines = []*regexp.Regexp{
		regexp.MustCompile(`^\s*Tests:?\s.*?(\d+) failed`),
		regexp.MustCompile(`^(?:#|ℹ) fail (\d+)$`),
		regexp.MustCompile(`^\s*(\d+) failing$`),
		regexp.MustCompile(`^=+ .*?(\d+) failed`),
		regexp.MustCompile(`^test result: FAILED\..*?(\d+) failed`),
	}
)

// Summary describes the output of a failed command in a few words.
func Summary(output io.Reader, exitCode int) (string, error) {
	r := bufio.NewReaderSize(output, 4096)
	goFailed, counted, build := 0, 0, false
	for {
		raw, more, err := r.ReadLine()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		line := strings.TrimRight(ansi.ReplaceAllString(string(raw), ""), " \r")
		for more && err == nil { // only the start of a very long line matters
			_, more, err = r.ReadLine()
		}
		if strings.HasPrefix(line, "--- FAIL: ") {
			goFailed++
		}
		build = build || strings.HasPrefix(line, "FAIL\t") && strings.HasSuffix(line, "[build failed]")
		for _, p := range failLines {
			if m := p.FindStringSubmatch(line); m != nil {
				counted, _ = strconv.Atoi(m[1])
			}
		}
	}
	switch {
	case goFailed+counted == 1:
		return i18n.T("1 test failed"), nil
	case goFailed+counted > 1:
		return i18n.T("%d tests failed", goFailed+counted), nil
	case build:
		return i18n.T("the build failed"), nil
	}
	return i18n.T("exit code %d", exitCode), nil
}

// Tail returns the last lines of a file, at most limit bytes, without terminal
// colors.
func Tail(path string, lines int, limit int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil {
		return "", err
	} else if info.Size() > limit {
		if _, err := f.Seek(-limit, io.SeekEnd); err != nil {
			return "", err
		}
	}
	raw, err := io.ReadAll(f)
	text := strings.TrimRight(ansi.ReplaceAllString(strings.ToValidUTF8(string(raw), ""), ""), "\n")
	all := strings.Split(text, "\n")
	return strings.Join(all[max(0, len(all)-lines):], "\n"), err
}
