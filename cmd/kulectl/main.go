// Command kulectl is the small CLI called by agent hooks and by the user.
package main

import (
	"fmt"
	"io"
	"os"

	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/version"
)

const usage = `usage: kulectl <command>

  hook <agent>       pass a hook event of an agent on to kule
  run <task>         open the agent of a task in the current folder
  status             print the state of the plan
  plan validate      check kule.yaml
  install-hooks      install the hooks of the agents
  uninstall-hooks    remove the hooks kule added
  replay             replay the recorded events and compare the result
  task done          report that the task is done
  --version          print the version
`

func main() {
	i18n.UseLater(func() string {
		if paths, err := config.Locate(); err == nil {
			if cfg, _ := config.Load(paths); cfg.Language != "" {
				return cfg.Language
			}
		}
		return i18n.System()
	})
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, i18n.T(usage))
		return 0
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintln(stdout, version.Version)
	case "--help", "-h", "help":
		fmt.Fprint(stdout, i18n.T(usage))
	case "plan":
		if len(args) < 2 || args[1] != "validate" {
			fmt.Fprintln(stderr, i18n.T("usage: kulectl plan validate [path]"))
			return 2
		}
		return planValidate(args[2:], stdout, stderr)
	case "status":
		return status(args[1:], stdout, stderr)
	case "hook":
		return hook(args[1:], stdin, stdout, stderr)
	case "run":
		return runTask(args[1:], stdout, stderr)
	case "install-hooks", "uninstall-hooks":
		return installHooks(args[0] == "install-hooks", args[1:], stdout, stderr)
	case "replay":
		return replay(args[1:], stdout, stderr)
	case "task":
		if len(args) != 2 || args[1] != "done" {
			fmt.Fprintln(stderr, i18n.T("usage: kulectl task done"))
			return 2
		}
		return taskDone(stdout, stderr)
	default:
		fmt.Fprintf(stderr, i18n.T("unknown command: %s\n\n%s"), args[0], i18n.T(usage))
		return 2
	}
	return 0
}
