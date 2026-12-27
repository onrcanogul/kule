package store

import (
	"errors"
	"testing"
	"time"
)

func TestManagerAndRelays(t *testing.T) {
	s := open(t)
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	project, err := s.db.Exec(`INSERT INTO projects (path, name, created_at) VALUES ('/p', 'p', '2026-12-27T14:00:00Z')`)
	must(err)
	p, _ := project.LastInsertId()
	x, err := s.SaveSession(Session{Agent: "claude", AgentSession: "a", Cwd: "/p", StartedAt: now})
	must(err)
	add := func(r Relay) int64 {
		t.Helper()
		r.ProjectID, r.CreatedAt = p, now
		id, err := s.AddRelay(r)
		must(err)
		return id
	}
	if _, err := s.Manager(p); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	must(s.SetManager(Manager{ProjectID: p, Name: "gm"}, now))
	must(s.SetManagerAuto(p, true))
	if ok, err := s.ManagerAnswered(p, "", "t1", now); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, _ := s.ManagerAnswered(p, "", "t2", now); ok {
		t.Error("an answer of an earlier conversation must not count")
	}
	if m, err := s.Manager(p); err != nil || m.Thread != "t1" || !m.Auto || !m.AskedAt.Equal(now) {
		t.Errorf("%+v %v", m, err)
	}

	add(Relay{SessionID: x.ID, Kind: RelayReport, Text: "old", Status: RelayQueued})
	add(Relay{Kind: RelayUser, Text: "hello", Status: RelayQueued})
	add(Relay{SessionID: x.ID, Kind: RelayReport, Text: "new", Status: RelayQueued})
	if news, err := s.ForManager(p); err != nil || len(news) != 2 || news[1].Text != "new" {
		t.Errorf("a newer report replaces the open one: %+v %v", news, err)
	}

	for range 2 {
		add(Relay{SessionID: x.ID, Kind: RelayMessage, Text: "auto", Status: RelayQueued, Auto: true})
	}
	if n, err := s.AutoStreak(x.ID); err != nil || n != 2 {
		t.Error(n, err)
	}
	id := add(Relay{SessionID: x.ID, Kind: RelayMessage, Text: "asked", Status: RelayProposed})
	if n, _ := s.AutoStreak(x.ID); n != 2 {
		t.Error("a proposal ends no streak", n)
	}
	if ok, err := s.MoveRelay(id, RelayProposed, RelayQueued, now); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, _ := s.MoveRelay(id, RelayProposed, RelayDropped, now); ok {
		t.Error("answered twice")
	}
	if n, _ := s.AutoStreak(x.ID); n != 0 {
		t.Error("the user's approval starts the count again", n)
	}
	if list, err := s.ForSession(x.ID); err != nil || len(list) != 3 {
		t.Error(list, err)
	}

	must(s.RemoveManager(p, now))
	if list, err := s.ForSession(x.ID); err != nil || len(list) != 0 {
		t.Error("nothing goes out after the manager is gone", list, err)
	}
}
