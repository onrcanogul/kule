package store

import (
	"database/sql"
	"time"
)

// WorkSheet is the Excel file with the work of a project.
type WorkSheet struct {
	ProjectID int64
	Path      string
	Own       bool // made by kule, which keeps it up to date
}

// WorkUpdate is a change the manager wants in kule's own file.
type WorkUpdate struct {
	ID        int64
	ProjectID int64
	Item      string // the id of a row, empty for a new one
	Area      string
	Title     string
	Status    string
	Priority  string
	Depends   string
	Note      string
	CreatedAt time.Time
	WrittenAt time.Time // zero until it is in the file
}

// WorkSheet returns ErrNotFound for a project that has none.
func (s *Store) WorkSheet(projectID int64) (WorkSheet, error) {
	var w WorkSheet
	return w, one(s.db.QueryRow(`SELECT project_id, path, own FROM worksheets WHERE project_id = ?`, projectID).Scan(&w.ProjectID, &w.Path, &w.Own))
}

// SetWorkSheet connects a file. The manager has not seen anything of it yet.
func (s *Store) SetWorkSheet(w WorkSheet) error {
	return s.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO worksheets (project_id, path, own) VALUES (?, ?, ?)
			ON CONFLICT (project_id) DO UPDATE SET path = excluded.path, own = excluded.own`, w.ProjectID, w.Path, w.Own); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE managers SET told = '' WHERE project_id = ?`, w.ProjectID)
		return err
	})
}

func (s *Store) RemoveWorkSheet(projectID int64) error {
	return s.exec(`DELETE FROM worksheets WHERE project_id = ?`, projectID)
}

func (s *Store) AddWorkUpdate(u WorkUpdate) error {
	return s.exec(`INSERT INTO work_updates (project_id, item, area, title, status, priority, depends, note, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ProjectID, u.Item, u.Area, u.Title, u.Status, u.Priority, u.Depends, u.Note, FormatTime(u.CreatedAt))
}

// WorkUpdates lists all updates of a project, oldest first.
func (s *Store) WorkUpdates(projectID int64) ([]WorkUpdate, error) {
	return query(s.db, func(r *sql.Rows, u *WorkUpdate) error {
		return r.Scan(&u.ID, &u.ProjectID, &u.Item, &u.Area, &u.Title, &u.Status, &u.Priority, &u.Depends, &u.Note, stamp{&u.CreatedAt}, stamp{&u.WrittenAt})
	}, `SELECT id, project_id, item, area, title, status, priority, depends, note, created_at, written_at FROM work_updates WHERE project_id = ? ORDER BY id`, projectID)
}

// WorkWritten notes that the updates up to this one are in the file.
func (s *Store) WorkWritten(projectID, upTo int64, now time.Time) error {
	return s.exec(`UPDATE work_updates SET written_at = ? WHERE project_id = ? AND id <= ? AND written_at IS NULL`, FormatTime(now), projectID, upTo)
}

// ManagerTold keeps what the manager has seen of the file.
func (s *Store) ManagerTold(projectID int64, told string) error {
	return s.exec(`UPDATE managers SET told = ? WHERE project_id = ?`, told, projectID)
}
