package engine

import (
	"fmt"
	"strconv"
	"strings"

	"kule/internal/i18n"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
)

// decisionsTold is how many decisions a question holds at most. The newest are
// kept, and the question says how many it leaves out.
const decisionsTold = 100

// managerDecision is a decision in the manager's answer.
type managerDecision struct {
	Text     string `json:"text"`
	Why      string `json:"why"`
	Replaces string `json:"replaces"`
}

func decisionMark(id int64) string { return fmt.Sprintf("d%d", id) }

// decisionsPart is the log as the manager gets it. all has the ones that no
// longer hold too. Like managerRules it is not translated.
func decisionsPart(all []store.Decision) string {
	var b strings.Builder
	b.WriteString("\nThe decisions that hold now:\n")
	if len(all) == 0 {
		b.WriteString("(none: the log is new. If something was decided in this conversation before and still holds, write it into \"decisions\" of this answer)\n")
		return b.String()
	}
	var hold []store.Decision
	for _, d := range all {
		if d.Holds() {
			hold = append(hold, d)
		}
	}
	if len(hold) == 0 {
		b.WriteString("(none)\n")
	}
	if n := len(hold) - decisionsTold; n > 0 {
		fmt.Fprintf(&b, "(%d older ones are not listed, they hold as well)\n", n)
		hold = hold[n:]
	}
	for _, d := range hold {
		by := "you"
		if d.ByUser {
			by = "the user"
		}
		fmt.Fprintf(&b, "- %s | %s | by %s | %s", decisionMark(d.ID), d.CreatedAt.Local().Format("2006-01-02"), by, line(d.Text))
		if d.Why != "" {
			fmt.Fprintf(&b, " | because: %s", line(d.Why))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// line puts a text on one line without cutting it.
func line(s string) string { return strings.Join(strings.Fields(s), " ") }

// logDecisions stores what the manager decided. What holds already is skipped,
// because a model tends to repeat itself.
func (e *Engine) logDecisions(projectID int64, list []managerDecision) error {
	all, err := e.store.Decisions(projectID)
	if err != nil || len(list) == 0 {
		return err
	}
	open := map[int64]bool{}
	known := map[string]bool{}
	for _, d := range all {
		if d.Holds() {
			open[d.ID], known[line(d.Text)] = true, true
		}
	}
	defer e.sheetChanged(projectID)
	for _, x := range list {
		text := line(x.Text)
		if text == "" || known[text] {
			continue
		}
		known[text] = true
		old, _ := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(x.Replaces), "d"), 10, 64)
		if x.Replaces != "" && !open[old] {
			e.log.Warn("manager: unknown decision", "decision", state.OneLine(x.Replaces, 40))
		}
		if _, err := e.store.AddDecision(store.Decision{ProjectID: projectID, Text: text, Why: line(x.Why), CreatedAt: e.now()}, old); err != nil {
			return err
		}
	}
	return nil
}

// AddDecision writes a decision of the user into the log of the open project.
func (e *Engine) AddDecision(text string) error {
	p, err := e.following()
	if err != nil {
		return err
	}
	if text = line(text); text == "" {
		return nil
	}
	if _, err := e.store.AddDecision(store.Decision{ProjectID: p.ID, Text: text, ByUser: true, CreatedAt: e.now()}, 0); err != nil {
		return err
	}
	e.sheetChanged(p.ID)
	e.touch()
	return nil
}

// TakeBackDecision ends a decision, or lets it hold again when back is false.
func (e *Engine) TakeBackDecision(id int64, back bool) error {
	p, err := e.following()
	if err != nil {
		return err
	}
	if err := e.store.TakeBackDecision(p.ID, id, back, e.now()); err != nil {
		return err
	}
	e.sheetChanged(p.ID)
	e.touch()
	return nil
}

// DecisionsFile is the whole log as Markdown, for a copy outside kule.
func (e *Engine) DecisionsFile() (string, error) {
	p, err := e.following()
	if err != nil {
		return "", err
	}
	all, err := e.store.Decisions(p.ID)
	if err != nil {
		return "", err
	}
	var hold, old strings.Builder
	for _, d := range all {
		b, by := &hold, i18n.T("manager")
		if d.ByUser {
			by = i18n.T("you")
		}
		if !d.Holds() {
			b = &old
		}
		fmt.Fprintf(b, "- **%s** · %s · %s: %s", decisionMark(d.ID), d.CreatedAt.Local().Format("2006-01-02 15:04"), by, line(d.Text))
		if d.Why != "" {
			fmt.Fprintf(b, " (%s)", line(d.Why))
		}
		if d.ReplacedBy != 0 {
			fmt.Fprintf(b, " → %s", decisionMark(d.ReplacedBy))
		}
		b.WriteString("\n")
	}
	out := "# " + i18n.T("decisions of %s", p.Name) + "\n\n" + hold.String()
	if old.Len() > 0 {
		out += "\n## " + i18n.T("no longer hold") + "\n\n" + old.String()
	}
	return out, nil
}

func (e *Engine) decisionsView(projectID int64) ([]snapshot.Decision, error) {
	list, err := e.store.Decisions(projectID)
	out := []snapshot.Decision{}
	for _, d := range list {
		x := snapshot.Decision{ID: d.ID, Text: d.Text, Why: d.Why, By: snapshot.ByManager, Status: snapshot.DecisionHolds, At: store.FormatTime(d.CreatedAt), ReplacedBy: d.ReplacedBy}
		if d.ByUser {
			x.By = snapshot.ByUser
		}
		switch {
		case d.ReplacedBy != 0:
			x.Status = snapshot.DecisionChanged
		case !d.Holds():
			x.Status = snapshot.DecisionTakenBack
		}
		out = append(out, x)
	}
	return out, err
}
