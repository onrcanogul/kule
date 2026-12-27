package state

import "strings"

// OneLine folds whitespace and cuts text longer than limit characters. It is
// how summaries are made to fit a card, a list row or a notification.
func OneLine(s string, limit int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > limit {
		return strings.TrimRight(string(r[:limit-1]), " ") + "…"
	}
	return s
}
