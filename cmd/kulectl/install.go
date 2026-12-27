package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/hooks"
	"kule/internal/i18n"
	"kule/internal/plan"
)

// installHooks implements install-hooks and uninstall-hooks.
func installHooks(install bool, args []string, stdout, stderr io.Writer) int {
	name := "uninstall-hooks"
	if install {
		name = "install-hooks"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	only := fs.String("agent", "", i18n.T("only this agent (claude, codex)"))
	scope := fs.String("scope", "", i18n.T("project or user (default: project for claude, user for codex)"))
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *only != "" && agents.All[*only] == nil {
		fmt.Fprintf(stderr, i18n.T("unknown agent: %s (%s)\n"), *only, strings.Join(agents.Names(), ", "))
		return 2
	}
	if *scope != "" && *scope != "project" && *scope != "user" {
		fmt.Fprintf(stderr, i18n.T("invalid scope: %s (project, user)\n"), *scope)
		return 2
	}
	if err := changeHooks(install, *only, *scope, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func changeHooks(install bool, only, scope string, stdout io.Writer) error {
	paths, err := config.Locate()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfg, err := config.Load(paths)
	if err != nil {
		return err
	}
	if install {
		self, err := os.Executable()
		if err == nil {
			self, err = filepath.EvalSymlinks(self)
		}
		if err == nil {
			err = config.InstallKulectl(paths, self)
		}
		if err != nil {
			return err
		}
	}
	for _, name := range agents.Names() {
		if only != "" && only != name {
			continue
		}
		a := agents.All[name]
		user := scope == "user" || (scope == "" && a.UserHooks())
		project := ""
		if !user {
			if project, err = projectDir(); err != nil {
				return err
			}
		}
		path := a.SettingsPath(home, project, user)
		var res hooks.Result
		if install {
			res, err = hooks.Install(a, path, config.HookCommand(paths, name), hooks.PermissionTimeout(cfg.PermissionWait), time.Now())
		} else {
			res, err = hooks.Uninstall(a, path, time.Now())
		}
		if err != nil {
			return err
		}
		report(stdout, name, install, res)
	}
	return nil
}

func report(w io.Writer, agent string, install bool, res hooks.Result) {
	switch {
	case !res.Changed && install:
		fmt.Fprintf(w, i18n.T("%s: hooks already installed (%s)\n"), agent, res.Path)
	case !res.Changed:
		fmt.Fprintf(w, i18n.T("%s: no kule hooks there (%s)\n"), agent, res.Path)
	case install:
		fmt.Fprintf(w, i18n.T("%s: hooks installed (%s)\n"), agent, res.Path)
	default:
		fmt.Fprintf(w, i18n.T("%s: hooks removed (%s)\n"), agent, res.Path)
	}
	if res.Backup != "" {
		fmt.Fprintf(w, i18n.T("  backup: %s\n"), res.Backup)
	}
	if install && agent == "codex" && res.Changed {
		fmt.Fprintln(w, i18n.T("  now open codex, type /hooks and trust the hooks of kule; they do not run otherwise"))
	}
}

// projectDir is the directory of the nearest kule.yaml, or the current one.
func projectDir() (string, error) {
	if path, err := plan.Find("."); err == nil {
		return filepath.Abs(filepath.Dir(path))
	}
	return os.Getwd()
}
