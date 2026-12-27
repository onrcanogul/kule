package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"kule/internal/plan"
	"kule/internal/state"
)

// SyncPlan writes a validated plan file into the database. Tasks are matched
// by key: known tasks keep their state, new ones are added, missing ones are
// marked removed.
func (s *Store) SyncPlan(projectID int64, p *plan.Plan, now time.Time) (Plan, error) {
	var out Plan
	err := s.write(func(tx *sql.Tx) error {
		settings := fmt.Sprintf("%d|%t|%t", p.MaxParallel, p.AutoAdvance, p.AutoVerify)
		var known, name string
		err := tx.QueryRow(`SELECT file_settings, name FROM plans WHERE project_id = ?`, projectID).Scan(&known, &name)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO plans (project_id, name, file_hash, file_settings, max_parallel, auto_advance, auto_verify, base, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (project_id) DO UPDATE SET name = excluded.name, file_hash = excluded.file_hash, base = excluded.base`,
			projectID, p.Name, p.Hash, settings, p.MaxParallel, p.AutoAdvance, p.AutoVerify, p.Base, FormatTime(now)); err != nil {
			return err
		}
		// Settings changed in the UI survive until the file's own settings change.
		if known != settings {
			if _, err := tx.Exec(`UPDATE plans SET file_settings = ?, max_parallel = ?, auto_advance = ?, auto_verify = ? WHERE project_id = ?`,
				settings, p.MaxParallel, p.AutoAdvance, p.AutoVerify, projectID); err != nil {
				return err
			}
		}
		if err := scanPlan(tx.QueryRow(`SELECT `+planColumns+` FROM plans WHERE project_id = ?`, projectID), &out); err != nil {
			return err
		}
		other, err := describesOtherWork(tx, out.ID, name != "" && name != p.Name, p)
		if err != nil {
			return err
		}
		if other {
			out.Changed = true
			if _, err := tx.Exec(`UPDATE plans SET changed = 1 WHERE id = ?`, out.ID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE tasks SET removed = 1 WHERE plan_id = ?`, out.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM task_deps WHERE task_id IN (SELECT id FROM tasks WHERE plan_id = ?)`, out.ID); err != nil {
			return err
		}
		for i, phase := range p.Phases {
			for j, t := range phase.Tasks {
				if _, err := tx.Exec(`INSERT INTO tasks (plan_id, key, phase_key, phase_name, phase_position, position, title, prompt, agent, verify_cmd, since)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
					ON CONFLICT (plan_id, key) DO UPDATE SET phase_key = excluded.phase_key, phase_name = excluded.phase_name,
						phase_position = excluded.phase_position, position = excluded.position, title = excluded.title,
						prompt = excluded.prompt, agent = excluded.agent, verify_cmd = excluded.verify_cmd, removed = 0`,
					out.ID, t.Key, phase.Key, phase.Name, i, j, t.Title, t.Prompt, t.Agent, t.Verify, FormatTime(now)); err != nil {
					return err
				}
			}
		}
		for _, t := range p.Tasks() {
			for i, need := range t.Needs {
				if _, err := tx.Exec(`INSERT INTO task_deps (task_id, needs_id, position)
					SELECT a.id, b.id, ? FROM tasks a, tasks b WHERE a.plan_id = ? AND a.key = ? AND b.plan_id = ? AND b.key = ?`,
					i, out.ID, t.Key, out.ID, need); err != nil {
					return err
				}
			}
		}
		return settleDeps(tx, out.ID, now)
	})
	return out, err
}

// describesOtherWork reports whether a finished task may have been finished for
// another plan: keys like 1a come back in every plan, so a new plan name or a
// new prompt under a finished key is worth a question.
func describesOtherWork(tx *sql.Tx, planID int64, renamed bool, p *plan.Plan) (bool, error) {
	prompts := map[string]string{}
	for _, t := range p.Tasks() {
		prompts[t.Key] = t.Prompt
	}
	done, err := query(tx, func(r *sql.Rows, t *Task) error { return r.Scan(&t.Key, &t.Prompt) },
		`SELECT key, prompt FROM tasks WHERE plan_id = ? AND status = 'done'`, planID)
	return slices.ContainsFunc(done, func(t Task) bool {
		prompt, listed := prompts[t.Key]
		return listed && (renamed || prompt != t.Prompt)
	}), err
}

// SettleDeps moves tasks between blocked and ready according to whether their
// dependencies are done. Every move goes through the state machine.
func (s *Store) SettleDeps(planID int64, now time.Time) error {
	return s.write(func(tx *sql.Tx) error { return settleDeps(tx, planID, now) })
}

func settleDeps(tx *sql.Tx, planID int64, now time.Time) error {
	list, err := tasks(tx, planID)
	if err != nil {
		return err
	}
	done := map[string]bool{}
	for _, t := range list {
		done[t.Key] = t.State.Status == state.Done
	}
	for _, t := range list {
		open := slices.ContainsFunc(t.Needs, func(key string) bool { return !done[key] })
		var kind state.Kind
		switch {
		case t.State.Status == state.Blocked && !open:
			kind = state.DepsSatisfied
		case (t.State.Status == state.Ready || t.State.Status == state.Queued) && open && t.State.Reason != state.ReasonLaunching:
			kind = state.DepsChanged
		default:
			continue
		}
		if _, err := apply(tx, t.ID, state.Event{Kind: kind}, EventRow{ReceivedAt: now, Agent: "kule"}); err != nil {
			return err
		}
	}
	return nil
}
