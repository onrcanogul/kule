package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kule/internal/i18n"
)

// Bin is the directory with kule's own copy of kulectl. Hook commands and agent
// sessions use it, so moving, updating or deleting the app breaks neither.
func (p Paths) Bin() string { return filepath.Join(p.Dir, "bin") }

func (p Paths) Kulectl() string { return filepath.Join(p.Bin(), "kulectl") }

// InstallKulectl copies the program at source to its stable place. A hook that
// runs meanwhile sees either the old or the new one, never half of it.
func InstallKulectl(p Paths, source string) error {
	want, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if info, err := os.Lstat(p.Kulectl()); err == nil && info.Mode().IsRegular() {
		if have, err := os.ReadFile(p.Kulectl()); err == nil && bytes.Equal(have, want) {
			return nil
		}
	}
	if err := os.MkdirAll(p.Bin(), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(p.Bin(), "kulectl-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // gone already when all went well
	_, err = tmp.Write(want)
	if err := errors.Join(err, tmp.Chmod(0o755), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p.Kulectl())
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
		return "", i18n.Err("%s already exists and was left alone", link)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return link, os.Symlink(p.Kulectl(), link)
}
