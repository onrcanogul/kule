package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"kule/internal/collector"
	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/spool"
)

var errUnmatched = i18n.Err("this folder belongs to no task. run it in the folder of a task or with KULE_TASK_ID")

// taskDone implements `kulectl task done`.
func taskDone(stdout, stderr io.Writer) int {
	delivered, err := reportDone()
	switch {
	case err != nil:
		fmt.Fprintln(stderr, err)
		return 1
	case delivered:
		fmt.Fprintln(stdout, i18n.T("reported"))
	default:
		// Inside an agent's sandbox neither the port nor the spool may be
		// reachable. The agent's own hook reports this command as well.
		fmt.Fprintln(stdout, i18n.T("kule cannot be reached right now, the report will be read later"))
	}
	return 0
}

func reportDone() (delivered bool, err error) {
	paths, err := config.Locate()
	if err != nil {
		return false, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return false, err
	}
	body, err := json.Marshal(map[string]string{"cwd": cwd})
	if err != nil {
		return false, err
	}
	e := spool.Entry{UID: rand.Text(), At: time.Now(), Agent: collector.Self,
		Plan: os.Getenv("KULE_PLAN_ID"), Task: os.Getenv("KULE_TASK_ID"), Payload: body}
	err = post(paths, e)
	if err == nil || errors.Is(err, errUnmatched) {
		return err == nil, err
	}
	if spoolErr := spool.Append(paths.Spool(), e); spoolErr != nil && e.Task == "" {
		return false, i18n.Err("kule could not be reached: %w", errors.Join(err, spoolErr))
	}
	return false, nil
}
