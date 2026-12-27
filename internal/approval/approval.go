// Package approval decides which permission requests kule answers by itself.
// It is pure: the mode is the user's, the request is the agent's.
package approval

import (
	"regexp"
	"strings"
)

// Mode is what the user lets run without being asked.
type Mode string

const (
	Ask  Mode = "ask"  // nothing
	Safe Mode = "safe" // whatever does not look risky
	All  Mode = "all"  // everything
)

func (m Mode) Valid() bool { return m == Ask || m == Safe || m == All }

// Allows reports whether a request is granted without asking. question is the
// whole request as the user would read it; complete is false when part of it
// is missing.
func Allows(m Mode, tool, question string, complete bool) bool {
	switch m {
	case All:
		return true
	case Safe:
		return complete && !Risky(tool, question)
	}
	return false
}

// risky finds what deletes, overwrites history, reaches others, gains rights
// or loosens the agent's own rules. It reads text, not intent: a command can
// hide from it, so it errs on the side of asking.
var risky = regexp.MustCompile(`(?i)` + strings.Join([]string{
	`\b(rm|rmdir|unlink|shred|srm|trash|mkfs\w*|dd|truncate|diskutil|sudo|doas|su|kill|killall|pkill|shutdown|reboot|launchctl|crontab|chown|chmod|osascript|eval)\b`,
	`\s-delete\b`, `--(force|hard|delete|prune|mirror|no-verify)`, `\brmtree\b`, `\bos\.remove`, `\bshutil\.move\b`,
	`\bgit\b[^\n;&|]*\b(push|reset|clean|restore|checkout|switch|rebase|stash|filter-\w+|update-ref|gc)\b`,
	`\bgit\b[^\n;&|]*\b(branch|tag|worktree|remote)\b[^\n;&|]*(\s-[dDfm]|\bremove\b)`,
	`\b(npm|pnpm|yarn|cargo|gem|twine)\s+publish\b`, `\bgh\b[^\n;&|]*\b(merge|delete|close|create|release|api)\b`,
	`\b(ssh|scp|sftp|rsync|nc)\b`, `\bcurl\b[^\n]*\s(-X|-d|-F|-T|--data|--form|--request|--upload)`,
	`\|\s*(ba|z|fi)?sh\b`, `\bbase64\b`, `\b(drop|truncate|delete)\s+(table|database|from|schema)\b`,
	`\b(docker|podman|kubectl|terraform)\b[^\n;&|]*\b(rm|rmi|prune|delete|destroy|down|apply)\b`,
	`\.claude/|\.codex/|\.ssh|\.aws|\.zshrc|\.zprofile|\.bashrc|\.gnupg|\.env\b|\.git/|\.kule/(config|kule\.db|token|spool)`,
}, `|`))

var riskyTool = regexp.MustCompile(`(?i)delete|remove|trash|send|publish|merge|execute|purchase|pay|deploy|destroy`)

// Risky reports whether a request looks like it cannot be undone or reaches
// beyond the project.
func Risky(tool, question string) bool {
	return strings.TrimSpace(question) == "" || riskyTool.MatchString(tool) || risky.MatchString(question)
}
