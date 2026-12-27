package store

import (
	"database/sql"
	"time"
)

// Decision is something that was decided for a project and holds until it is
// changed or taken back. It is never deleted.
type Decision struct {
	ID         int64
	ProjectID  int64
	Text       string
	Why        string
	ByUser     bool // else by the manager
	CreatedAt  time.Time
	SettledAt  time.Time // zero while it holds
	ReplacedBy int64     // zero unless another one took its place
}

func (d Decision) Holds() bool { return d.SettledAt.IsZero() }

// AddDecision stores d. The decision it replaces no longer holds; replaces is
// ignored if it is not one of the project that still holds.
func (s *Store) AddDecision(d Decision, replaces int64) (int64, error) {
	var id int64
	err := s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO decisions (project_id, text, why, by_user, created_at) VALUES (?, ?, ?, ?, ?)`,
			d.ProjectID, d.Text, d.Why, d.ByUser, FormatTime(d.CreatedAt))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE decisions SET settled_at = ?, replaced_by = ? WHERE id = ? AND id != ? AND project_id = ? AND settled_at IS NULL`,
			FormatTime(d.CreatedAt), id, replaces, id, d.ProjectID)
		return err
	})
	return id, err
}

// Decisions lists all decisions of a project, oldest first.
func (s *Store) Decisions(projectID int64) ([]Decision, error) {
	return query(s.db, func(r *sql.Rows, d *Decision) error {
		return r.Scan(&d.ID, &d.ProjectID, &d.Text, &d.Why, &d.ByUser, stamp{&d.CreatedAt}, stamp{&d.SettledAt}, &d.ReplacedBy)
	}, `SELECT id, project_id, text, why, by_user, created_at, settled_at, COALESCE(replaced_by, 0) FROM decisions WHERE project_id = ? ORDER BY id`, projectID)
}

// TakeBackDecision ends a decision, or lets one that was taken back hold again.
// One that was replaced stays replaced.
func (s *Store) TakeBackDecision(projectID, id int64, back bool, now time.Time) error {
	if back {
		return s.exec(`UPDATE decisions SET settled_at = ? WHERE id = ? AND project_id = ? AND settled_at IS NULL`, FormatTime(now), id, projectID)
	}
	return s.exec(`UPDATE decisions SET settled_at = NULL WHERE id = ? AND project_id = ? AND replaced_by IS NULL`, id, projectID)
}
