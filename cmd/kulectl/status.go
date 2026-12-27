package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"kule/internal/config"
	"kule/internal/i18n"
	"kule/internal/plan"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

const statusUsage = `usage: kulectl status

Prints the plan of the project in the current folder, or of the project that
was opened last.
`

var statusText = map[state.Status]string{
	state.Blocked: "up next", state.Ready: "ready", state.Queued: "waiting for a slot", state.Running: "working",
	state.Waiting: "needs an answer", state.Verifying: "checking", state.Review: "your review",
	state.Failed: "check failed", state.Done: "done",
}

func label(t snapshot.TaskView) string {
	if t.Status == state.Waiting && strings.HasPrefix(t.StatusReason, state.ReasonPermission) {
		return i18n.T("needs permission")
	}
	return i18n.T(statusText[t.Status])
}

func status(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprint(stdout, i18n.T(statusUsage))
		return 0
	}
	paths, err := config.Locate()
	if err == nil {
		_, err = os.Stat(paths.DB())
	}
	if err != nil {
		fmt.Fprintln(stderr, i18n.T("kule has never run: there is no database"))
		return 1
	}
	st, err := store.Open(paths.DB())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer st.Close()
	_, planRow, err := currentPlan(st)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	cfg, err := config.Load(paths)
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	snap, err := snapshot.Build(st, planRow.ID, time.Now(), cfg.StaleAfter)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	printStatus(stdout, snap)
	return 0
}

// currentPlan finds the plan for the working directory, then the last one opened.
func currentPlan(st *store.Store) (store.Project, store.Plan, error) {
	project, err := st.LastProject()
	if path, findErr := plan.Find("."); findErr == nil {
		dir := filepath.Dir(path)
		if real, evalErr := filepath.EvalSymlinks(dir); evalErr == nil {
			dir = real
		}
		projects, listErr := st.Projects()
		if listErr != nil {
			return project, store.Plan{}, listErr
		}
		for _, p := range projects {
			if p.Path == dir {
				project, err = p, nil
			}
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return project, store.Plan{}, i18n.Err("no project has been added to kule")
	}
	if err != nil {
		return project, store.Plan{}, err
	}
	row, err := st.PlanByProject(project.ID)
	if errors.Is(err, store.ErrNotFound) {
		err = i18n.Err("no plan is loaded for %s", project.Name)
	}
	return project, row, err
}

func printStatus(w io.Writer, snap snapshot.PlanSnapshot) {
	fmt.Fprintf(w, i18n.T("%s: %d/%d tasks done, %d/%d agents working\n\n"), snap.Plan.Name,
		snap.Plan.DoneCount, snap.Plan.TotalCount, snap.Plan.ActiveSessions, snap.Plan.MaxParallel)
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, phase := range snap.Phases {
		for _, t := range phase.Tasks {
			note := ""
			switch {
			case t.WaitingFor != "":
				note = i18n.T("starts after %s", t.WaitingFor)
			case t.Attention != nil && t.Attention.Detail != "":
				note = t.Attention.Detail
			case t.LastVerify != nil:
				note = t.LastVerify.Summary
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", t.Key, label(t), t.Agent, t.Title, note)
		}
	}
	tw.Flush()
}
