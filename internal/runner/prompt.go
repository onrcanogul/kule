// Package runner opens agent sessions, runs verify commands and decides which
// task starts next.
package runner

import (
	"strings"

	"kule/internal/i18n"
)

// Prompt appends kule's standing instructions to a task prompt. branch is set
// when the agent has a worktree of its own; the next tasks start from what is
// committed there.
func Prompt(key, prompt, verify, branch string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(prompt, "\n"))
	b.WriteString("\n\n---\n" + i18n.T("This task is managed by kule (task: %s).", key) + "\n")
	if branch != "" {
		b.WriteString(i18n.T("This folder is a git worktree of its own for the task, on the branch %s. Commit your work to this branch before you finish.", branch) + "\n")
	}
	if verify == "" {
		b.WriteString(i18n.T("When the work is completely done, run this on its own: kulectl task done") + "\n")
	} else {
		b.WriteString(i18n.T("When the work is completely done and the check command passes for you, run this on its own: kulectl task done") + "\n")
	}
	b.WriteString(i18n.T(`If you get stuck, stop and write down your question; do not run "kulectl task done".`) + "\n")
	if verify != "" {
		b.WriteString(i18n.T("Check command: %s", verify) + "\n")
	}
	return b.String()
}
