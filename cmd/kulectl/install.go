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
	only := fs.String("agent", "", "yalnızca bu agent (claude, codex)")
	scope := fs.String("scope", "", "project ya da user (varsayılan: claude için project, codex için user)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *only != "" && agents.All[*only] == nil {
		fmt.Fprintf(stderr, "bilinmeyen agent: %s (%s)\n", *only, strings.Join(agents.Names(), ", "))
		return 2
	}
	if *scope != "" && *scope != "project" && *scope != "user" {
		fmt.Fprintf(stderr, "geçersiz kapsam: %s (project, user)\n", *scope)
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
			err = config.LinkKulectl(paths, self)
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
		user := scope == "user" || (scope == "" && hooks.UserScope(a))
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
		fmt.Fprintf(w, "%s: hook'lar zaten kurulu (%s)\n", agent, res.Path)
	case !res.Changed:
		fmt.Fprintf(w, "%s: kule hook'u yok (%s)\n", agent, res.Path)
	case install:
		fmt.Fprintf(w, "%s: hook'lar kuruldu (%s)\n", agent, res.Path)
	default:
		fmt.Fprintf(w, "%s: hook'lar kaldırıldı (%s)\n", agent, res.Path)
	}
	if res.Backup != "" {
		fmt.Fprintf(w, "  yedek: %s\n", res.Backup)
	}
	if install && agent == "codex" && res.Changed {
		fmt.Fprintln(w, "  şimdi codex'i aç, /hooks yaz ve kule hook'larına güven; yoksa çalışmazlar")
	}
}

// projectDir is the directory of the nearest kule.yaml, or the current one.
func projectDir() (string, error) {
	if path, err := plan.Find("."); err == nil {
		return filepath.Abs(filepath.Dir(path))
	}
	return os.Getwd()
}
