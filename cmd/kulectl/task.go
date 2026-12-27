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
	"kule/internal/spool"
)

var errUnmatched = errors.New("bu dizin hiçbir göreve ait değil. görev dizininde ya da KULE_TASK_ID ile çalıştır")

// taskDone implements `kulectl task done`.
func taskDone(stdout, stderr io.Writer) int {
	delivered, err := reportDone()
	switch {
	case err != nil:
		fmt.Fprintln(stderr, err)
		return 1
	case delivered:
		fmt.Fprintln(stdout, "bildirildi")
	default:
		// Inside an agent's sandbox neither the port nor the spool may be
		// reachable. The agent's own hook reports this command as well.
		fmt.Fprintln(stdout, "kule'ye şu an ulaşılamıyor, bildirim sonra işlenecek")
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
		return false, fmt.Errorf("kule'ye ulaşılamadı: %w", errors.Join(err, spoolErr))
	}
	return false, nil
}
