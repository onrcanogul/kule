package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"kule/internal/i18n"
	"kule/internal/store"
)

var errNotTrusted = i18n.Err("approve the check commands of the plan first")

// verifyCommands lists the distinct check commands of a plan in plan order.
func verifyCommands(tasks []store.Task) []string {
	var out []string
	for _, t := range tasks {
		if t.VerifyCmd != "" && !slices.Contains(out, t.VerifyCmd) {
			out = append(out, t.VerifyCmd)
		}
	}
	return out
}

func commandsHash(commands []string) string {
	sorted := slices.Sorted(slices.Values(commands))
	sum := sha256.Sum256([]byte(strings.Join(sorted, "\x00")))
	return hex.EncodeToString(sum[:])
}

// pendingCommands are the commands the user has to approve before kule runs
// anything of this plan. They come from a file that others may have written,
// so any change to them asks again.
func (e *Engine) pendingCommands(planID int64) ([]string, error) {
	plan, err := e.store.Plan(planID)
	if err != nil {
		return nil, err
	}
	tasks, err := e.store.Tasks(planID)
	if err != nil {
		return nil, err
	}
	commands := verifyCommands(tasks)
	if len(commands) == 0 || plan.TrustedHash == commandsHash(commands) {
		return nil, nil
	}
	return commands, nil
}

func (e *Engine) mustBeTrusted(planID int64) error {
	pending, err := e.pendingCommands(planID)
	if err == nil && len(pending) > 0 {
		return errNotTrusted
	}
	return err
}

// TrustCommands approves the check commands of the open plan. shown is what
// the user saw; a file that changed meanwhile has to be looked at again.
func (e *Engine) TrustCommands(shown []string) error {
	_, row, err := e.current()
	if err != nil {
		return err
	}
	pending, err := e.pendingCommands(row.ID)
	if err != nil || len(pending) == 0 {
		return err
	}
	if !slices.Equal(pending, shown) {
		return i18n.Err("the commands have just changed, look at them again")
	}
	if err := e.store.Trust(row.ID, commandsHash(pending)); err != nil {
		return err
	}
	e.schedule(row.ID)
	return nil
}
