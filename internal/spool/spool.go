// Package spool is the file where hook events wait while the app is closed.
package spool

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Entry is one line of events.jsonl.
type Entry struct {
	UID     string          `json:"uid"`
	At      time.Time       `json:"at"`
	Agent   string          `json:"agent"`
	Plan    string          `json:"plan,omitempty"`
	Task    string          `json:"task,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

// Append adds one entry. The file lock keeps parallel hooks from mixing lines
// and from writing into a file that is being drained.
func Append(path string, e Entry) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return err
}

func open(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil // closing the file drops the lock
}

// Drain hands every entry to accept in order, then empties the file. When
// accept fails the file is left as it was; entries carry a UID, so accepting
// one twice must be harmless. Broken lines go to skipped.
func Drain(path string, accept func(Entry) error, skipped func(line []byte, err error)) error {
	if info, err := os.Stat(path); errors.Is(err, os.ErrNotExist) || (err == nil && info.Size() == 0) {
		return nil
	}
	f, err := open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for {
		line, readErr := r.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			var e Entry
			if err := json.Unmarshal(line, &e); err != nil {
				skipped(line, err)
			} else if err := accept(e); err != nil {
				return err
			}
		}
		if errors.Is(readErr, io.EOF) {
			return f.Truncate(0)
		}
		if readErr != nil {
			return readErr
		}
	}
}
