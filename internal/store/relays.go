package store

import (
	"database/sql"
	"slices"
	"time"
)

// Manager is the conversation that directs the sessions of a project.
type Manager struct {
	ProjectID int64
	Thread    string // the agent's own id, empty before its first answer
	Name      string
	Auto      bool // its messages go out without the user's approval
	AskedAt   time.Time
	Link      string    // of a chat the user carries the messages to; else empty
	CopiedAt  time.Time // when that chat's question was last handed out
	Told      string    // what it has seen of the work sheet, see ManagerTold
}

// Kinds of a relay.
const (
	RelayReport  = "report"  // a session to the manager
	RelayUser    = "user"    // the user to the manager
	RelayMessage = "message" // the manager to a session
	RelayNote    = "note"    // the manager to the user
)

// Statuses of a relay.
const (
	RelayProposed = "proposed" // the user has to agree
	RelayQueued   = "queued"   // on its way
	RelayDone     = "done"
	RelayDropped  = "dropped"  // the user said no
	RelayReplaced = "replaced" // something newer took its place
)

// Relay is one thing said between the manager, a session and the user.
type Relay struct {
	ID        int64
	ProjectID int64
	SessionID int64 // zero when no session is involved
	Kind      string
	Text      string
	Status    string
	Auto      bool // sent without asking the user
	CreatedAt time.Time
	SettledAt time.Time
}

// Manager returns ErrNotFound for a project that has none.
func (s *Store) Manager(projectID int64) (Manager, error) {
	var m Manager
	return m, one(s.db.QueryRow(`SELECT project_id, thread, name, auto, asked_at, link, copied_at, told FROM managers WHERE project_id = ?`, projectID).
		Scan(&m.ProjectID, &m.Thread, &m.Name, &m.Auto, stamp{&m.AskedAt}, &m.Link, stamp{&m.CopiedAt}, &m.Told))
}

// SetManager connects a manager. What was said with an earlier one is settled.
func (s *Store) SetManager(m Manager, now time.Time) error {
	return s.write(func(tx *sql.Tx) error {
		if err := closeRelays(tx, m.ProjectID, now); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO managers (project_id, thread, name, link) VALUES (?, ?, ?, ?)
			ON CONFLICT (project_id) DO UPDATE SET thread = excluded.thread, name = excluded.name, link = excluded.link, auto = 0, asked_at = NULL, copied_at = NULL, told = ''`, m.ProjectID, m.Thread, m.Name, m.Link)
		return err
	})
}

func (s *Store) RemoveManager(projectID int64, now time.Time) error {
	return s.write(func(tx *sql.Tx) error {
		if err := closeRelays(tx, projectID, now); err != nil {
			return err
		}
		_, err := tx.Exec(`DELETE FROM managers WHERE project_id = ?`, projectID)
		return err
	})
}

func closeRelays(tx *sql.Tx, projectID int64, now time.Time) error {
	_, err := tx.Exec(`UPDATE relays SET status = ?, settled_at = ? WHERE project_id = ? AND status IN (?, ?)`,
		RelayReplaced, FormatTime(now), projectID, RelayProposed, RelayQueued)
	return err
}

func (s *Store) SetManagerAuto(projectID int64, on bool) error {
	return s.exec(`UPDATE managers SET auto = ? WHERE project_id = ?`, on, projectID)
}

// ManagerCopied notes that the question was handed out.
func (s *Store) ManagerCopied(projectID int64, now time.Time) error {
	return s.exec(`UPDATE managers SET copied_at = ? WHERE project_id = ?`, FormatTime(now), projectID)
}

// ManagerAnswered keeps the conversation's id and when it was asked, unless
// the user has connected another one meanwhile.
func (s *Store) ManagerAnswered(projectID int64, before, thread string, asked time.Time) (bool, error) {
	var n int64
	err := s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE managers SET thread = ?, asked_at = ?, copied_at = NULL WHERE project_id = ? AND thread = ?`, thread, FormatTime(asked), projectID, before)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n > 0, err
}

// AddRelay stores r. A newer report or proposal takes the place of an open one
// of the same kind for the same session.
func (s *Store) AddRelay(r Relay) (int64, error) {
	var id int64
	err := s.write(func(tx *sql.Tx) error {
		if r.SessionID != 0 && (r.Kind == RelayReport || r.Kind == RelayMessage) {
			open := RelayProposed
			if r.Kind == RelayReport {
				open = RelayQueued
			}
			if _, err := tx.Exec(`UPDATE relays SET status = ?, settled_at = ? WHERE project_id = ? AND session_id = ? AND kind = ? AND status = ?`,
				RelayReplaced, FormatTime(r.CreatedAt), r.ProjectID, r.SessionID, r.Kind, open); err != nil {
				return err
			}
		}
		res, err := tx.Exec(`INSERT INTO relays (project_id, session_id, kind, text, status, auto, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.ProjectID, nullID(r.SessionID), r.Kind, r.Text, r.Status, r.Auto, FormatTime(r.CreatedAt))
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

const relayColumns = `id, project_id, COALESCE(session_id, 0), kind, text, status, auto, created_at, settled_at`

func (s *Store) relays(where string, args ...any) ([]Relay, error) {
	return query(s.db, func(r *sql.Rows, x *Relay) error {
		return r.Scan(&x.ID, &x.ProjectID, &x.SessionID, &x.Kind, &x.Text, &x.Status, &x.Auto, stamp{&x.CreatedAt}, stamp{&x.SettledAt})
	}, `SELECT `+relayColumns+` FROM relays WHERE `+where, args...)
}

// Relays lists a project's last relays, oldest first. Open ones are always in it.
func (s *Store) Relays(projectID int64, limit int) ([]Relay, error) {
	list, err := s.relays(`project_id = ? AND (status IN (?, ?) OR id IN (SELECT id FROM relays WHERE project_id = ? ORDER BY id DESC LIMIT ?)) ORDER BY id`,
		projectID, RelayProposed, RelayQueued, projectID, limit)
	return slices.Clip(list), err
}

// ForManager lists what the manager has not been told yet.
func (s *Store) ForManager(projectID int64) ([]Relay, error) {
	return s.relays(`project_id = ? AND kind IN (?, ?) AND status = ? ORDER BY id`, projectID, RelayReport, RelayUser, RelayQueued)
}

// Refused lists the manager's messages that the user held back since then.
func (s *Store) Refused(projectID int64, since time.Time) ([]Relay, error) {
	list, err := s.relays(`project_id = ? AND kind = ? AND status = ? ORDER BY id`, projectID, RelayMessage, RelayDropped)
	return slices.DeleteFunc(list, func(r Relay) bool { return r.SettledAt.Before(since) }), err
}

// ForSession lists the messages on their way to a session.
func (s *Store) ForSession(sessionID int64) ([]Relay, error) {
	return s.relays(`session_id = ? AND kind = ? AND status = ? ORDER BY id`, sessionID, RelayMessage, RelayQueued)
}

func (s *Store) Relay(id int64) (Relay, error) {
	list, err := s.relays(`id = ?`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return Relay{}, err
	}
	return list[0], nil
}

// MoveRelay changes the status of a relay if it still has the one given.
func (s *Store) MoveRelay(id int64, from, to string, now time.Time) (bool, error) {
	var n int64
	err := s.write(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE relays SET status = ?, settled_at = ? WHERE id = ? AND status = ?`, to, FormatTime(now), id, from)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n > 0, err
}

// AutoStreak counts the messages a session got without the user since the last
// one they approved.
func (s *Store) AutoStreak(sessionID int64) (n int, err error) {
	return n, s.db.QueryRow(`SELECT COUNT(*) FROM relays WHERE session_id = ?1 AND kind = ?2 AND auto = 1 AND status IN (?3, ?4) AND id > COALESCE(
		(SELECT MAX(id) FROM relays WHERE session_id = ?1 AND kind = ?2 AND auto = 0 AND status IN (?3, ?4)), 0)`,
		sessionID, RelayMessage, RelayQueued, RelayDone).Scan(&n)
}
