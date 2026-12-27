package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"kule/internal/agents"
	"kule/internal/config"
	"kule/internal/plan"
	"kule/internal/runner"
	"kule/internal/store"
)

const runUsage = `kullanım: kulectl run <görev> [-- komut...]

Görevin agent'ını bulunduğun dizinde, görevin prompt'uyla açar. "--" sonrasında
bir komut verirsen onu olduğu gibi çalıştırır.
`

// launchSpec is the process that `kulectl run` turns into.
type launchSpec struct {
	argv []string
	env  []string
}

func runTask(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(stdout, runUsage)
		return 0
	}
	spec, err := prepare(args)
	if err == nil {
		var path string
		if path, err = exec.LookPath(spec.argv[0]); err == nil {
			err = syscall.Exec(path, spec.argv, spec.env)
		}
	}
	fmt.Fprintln(stderr, err)
	return 1
}

func prepare(args []string) (launchSpec, error) {
	var spec launchSpec
	key, rest := args[0], args[1:]
	if len(rest) > 0 {
		if rest[0] != "--" || len(rest) == 1 {
			return spec, errors.New(`komut "--" ile ayrılmalı: kulectl run ` + key + ` -- codex`)
		}
		spec.argv = rest[1:]
	}
	file, err := plan.Find(".")
	if err != nil {
		return spec, err
	}
	p, err := plan.Load(file)
	if err != nil {
		return spec, err
	}
	var task *plan.Task
	for _, t := range p.Tasks() {
		if t.Key == key {
			task = &t
			break
		}
	}
	if task == nil {
		return spec, fmt.Errorf("planda %s görevi yok (%s)", key, file)
	}
	paths, err := config.Locate()
	if err != nil {
		return spec, err
	}
	if spec.argv == nil {
		cfg, err := config.Load(paths)
		if err != nil {
			return spec, err
		}
		spec.argv = agents.Command(agents.All[task.Agent], cfg.Agents[task.Agent].Command, runner.Prompt(task.Key, task.Prompt, task.Verify, ""))
	}
	planID, err := planID(paths, filepath.Dir(file))
	if err != nil {
		return spec, err
	}
	spec.env = runner.WithEnv(os.Environ(), "KULE_TASK_ID="+key, "KULE_PLAN_ID="+planID,
		"PATH="+paths.Bin()+string(os.PathListSeparator)+os.Getenv("PATH"))
	return spec, nil
}

// planID finds the plan of the project at dir, or "" when the app does not
// know the project yet.
func planID(paths config.Paths, dir string) (string, error) {
	if _, err := os.Stat(paths.DB()); err != nil {
		return "", nil
	}
	st, err := store.Open(paths.DB())
	if err != nil {
		return "", err
	}
	defer st.Close()
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return "", err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", err
	}
	projects, err := st.Projects()
	if err != nil {
		return "", err
	}
	for _, p := range projects {
		if p.Path != dir {
			continue
		}
		row, err := st.PlanByProject(p.ID)
		if errors.Is(err, store.ErrNotFound) {
			return "", nil
		}
		return strconv.FormatInt(row.ID, 10), err
	}
	return "", nil
}
