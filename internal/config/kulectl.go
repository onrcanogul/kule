package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// OfferKulectl puts kulectl where the user's terminal finds it: a directory
// of their PATH, or else ~/.local/bin, which they then have to add. onPath
// tells which of the two happened.
func OfferKulectl(p Paths, home, path string) (link string, onPath bool, err error) {
	dirs := filepath.SplitList(path)
	local := filepath.Join(home, ".local", "bin")
	for _, dir := range []string{local, "/usr/local/bin"} {
		if !slices.Contains(dirs, dir) {
			continue
		}
		link, err = linkInto(p, dir)
		if err == nil {
			return link, true, nil
		}
		if !errors.Is(err, os.ErrPermission) { // /usr/local/bin may belong to root
			return "", false, err
		}
	}
	link, err = linkInto(p, local)
	return link, false, err
}

func linkInto(p Paths, dir string) (string, error) {
	link := filepath.Join(dir, "kulectl")
	if to, err := os.Readlink(link); err == nil && to == p.Kulectl() {
		return link, nil
	}
	if _, err := os.Lstat(link); err == nil {
		return "", fmt.Errorf("%s zaten var, dokunulmadı", link)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return link, os.Symlink(p.Kulectl(), link)
}
