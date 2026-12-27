package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Bin is the directory with a stable link to kulectl. Hook commands and agent
// sessions use it, so moving or updating the app breaks neither.
func (p Paths) Bin() string { return filepath.Join(p.Dir, "bin") }

func (p Paths) Kulectl() string { return filepath.Join(p.Bin(), "kulectl") }

// LinkKulectl points the stable link at target.
func LinkKulectl(p Paths, target string) error {
	if now, err := os.Readlink(p.Kulectl()); err == nil && now == target {
		return nil
	}
	if _, err := os.Stat(target); err != nil {
		return err
	}
	if err := os.MkdirAll(p.Bin(), 0o700); err != nil {
		return err
	}
	tmp := p.Kulectl() + ".new"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Symlink(target, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, p.Kulectl())
}

// HookCommand is the shell command agents run for their hook events.
func HookCommand(p Paths, agent string) string {
	path := p.Kulectl()
	if strings.ContainsAny(path, " \t'\"$`\\&;|<>()*?[]#~!{}") {
		path = "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
	}
	return path + " hook " + agent
}
