package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"kule/internal/i18n"
	"kule/internal/snapshot"
	"kule/internal/state"
	"kule/internal/store"
	"kule/internal/worksheet"
)

const (
	workDetail = 24000 // characters a question spends on new and changed rows
	workRow    = 400   // characters of one of them
	workCells  = 2000  // characters of a field the manager may write
)

// sheetState is what is known of a project's work sheet. It is read again when
// the file changes, because the user and the sessions write into it too.
type sheetState struct {
	path  string
	time  time.Time
	size  int64
	items []worksheet.Item
	err   error
	dirty bool  // something of kule's may not be in the file yet
	must  bool  // something is not
	late  error // why
}

// managerWork is a row in the manager's answer.
type managerWork struct {
	ID       string `json:"id"`
	Area     string `json:"area"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Depends  string `json:"depends"`
	Note     string `json:"note"`
}

// sheet reads the work sheet of a project if it has changed. ok is false when
// the project has none.
func (e *Engine) sheet(projectID int64) (w store.WorkSheet, s sheetState, ok bool, err error) {
	w, err = e.store.WorkSheet(projectID)
	if errors.Is(err, store.ErrNotFound) {
		return w, s, false, nil
	}
	if err != nil {
		return w, s, false, err
	}
	e.sheeting.Lock()
	defer e.sheeting.Unlock()
	return w, *e.readSheet(w), true, nil
}

// readSheet needs e.sheeting.
func (e *Engine) readSheet(w store.WorkSheet) *sheetState {
	s := e.sheets[w.ProjectID]
	if s == nil || s.path != w.Path {
		s = &sheetState{path: w.Path, dirty: w.Own}
		e.sheets[w.ProjectID] = s
	}
	info, err := os.Stat(w.Path)
	if err != nil {
		s.items, s.time, s.err = nil, time.Time{}, i18n.Err("the work sheet is not there any more: %s", filepath.Base(w.Path))
		return s
	}
	if s.time.Equal(info.ModTime()) && s.size == info.Size() {
		return s
	}
	s.time, s.size = info.ModTime(), info.Size()
	items, err := worksheet.Read(w.Path)
	if s.err = err; err == nil { // while it is being saved, the last good rows stay
		s.items = items
	}
	return s
}

// keepSheets looks after the files that were used since kule started.
func (e *Engine) keepSheets() {
	e.sheeting.Lock()
	var late []int64
	for id, s := range e.sheets {
		if s.dirty {
			late = append(late, id)
		}
	}
	e.sheeting.Unlock()
	for _, id := range late {
		e.keepSheet(id)
	}
}

// keepSheet writes what is new into kule's own file. What cannot be written now
// is tried again with the next round.
func (e *Engine) keepSheet(projectID int64) {
	w, err := e.store.WorkSheet(projectID)
	if err != nil || !w.Own {
		return
	}
	e.sheeting.Lock()
	s := e.readSheet(w)
	before := s.late
	if s.dirty {
		if s.late = e.writeSheet(w, s); s.late == nil {
			s.dirty, s.must = false, false
			e.readSheet(w)
		}
	}
	after := s.late
	e.sheeting.Unlock()
	if after != nil && (before == nil || before.Error() != after.Error()) {
		e.log.Warn("work sheet", "path", w.Path, "error", after)
	}
	if fmt.Sprint(before) != fmt.Sprint(after) {
		e.touch()
	}
}

func (e *Engine) writeSheet(w store.WorkSheet, s *sheetState) error {
	all, err := e.store.WorkUpdates(w.ProjectID)
	if err != nil {
		return err
	}
	var updates []worksheet.Update
	var last int64
	for _, u := range all {
		if !u.WrittenAt.IsZero() {
			continue
		}
		updates = append(updates, sheetUpdate(u))
		last = u.ID
	}
	decided, err := e.sheetDecisions(w.ProjectID)
	if err != nil {
		return err
	}
	// A start of kule alone must not change the file.
	if !s.must && len(updates) == 0 && !slices.ContainsFunc(decided, func(d worksheet.Decision) bool { return d.At.After(s.time) }) {
		return nil
	}
	if err := worksheet.Write(w.Path, updates, decided); err != nil {
		return err
	}
	return e.store.WorkWritten(w.ProjectID, last, e.now())
}

func sheetUpdate(u store.WorkUpdate) worksheet.Update {
	return worksheet.Update{ID: u.Item, Area: u.Area, Title: u.Title, Status: u.Status, Priority: u.Priority, Depends: u.Depends, Note: u.Note, At: u.CreatedAt}
}

func (e *Engine) sheetDecisions(projectID int64) ([]worksheet.Decision, error) {
	list, err := e.store.Decisions(projectID)
	var out []worksheet.Decision
	for _, d := range list {
		x := worksheet.Decision{ID: decisionMark(d.ID), ByUser: d.ByUser, Holds: d.Holds(), Text: d.Text, Why: d.Why, At: d.CreatedAt}
		if d.ReplacedBy != 0 {
			x.ReplacedBy = decisionMark(d.ReplacedBy)
		}
		out = append(out, x)
	}
	return out, err
}

// sheetChanged has kule's own file written again.
func (e *Engine) sheetChanged(projectID int64) {
	e.sheeting.Lock()
	if s := e.sheets[projectID]; s != nil {
		s.dirty, s.must = true, true
	}
	e.sheeting.Unlock()
	e.keepSheet(projectID)
}

// UseWorkSheet connects a file of the open project, given by its path in it.
// Without one kule makes a new file.
func (e *Engine) UseWorkSheet(name string) error {
	p, err := e.following()
	if err != nil {
		return err
	}
	w := store.WorkSheet{ProjectID: p.ID}
	if name == "" {
		w.Path, w.Own = filepath.Join(p.Path, i18n.T("%s_work_sheet.xlsx", fileName(p.Name))), true
		if err := e.makeSheet(p, w.Path); err != nil {
			return err
		}
	} else {
		if !filepath.IsLocal(name) {
			return i18n.Err("the file has to be in the project")
		}
		w.Path = filepath.Join(p.Path, name)
		if _, err := worksheet.Read(w.Path); err != nil {
			return err
		}
		w.Own = worksheet.Own(w.Path)
	}
	if err := e.store.SetWorkSheet(w); err != nil {
		return err
	}
	e.keepSheet(p.ID)
	e.touch()
	return nil
}

// makeSheet makes a new file and puts in what the manager has said before, if
// there was one that is lost.
func (e *Engine) makeSheet(p store.Project, path string) error {
	all, err := e.store.WorkUpdates(p.ID)
	if err != nil {
		return err
	}
	if err := worksheet.Create(path, p.Name, i18n.Current()); err != nil {
		return err
	}
	var updates []worksheet.Update
	for _, u := range all {
		if !u.WrittenAt.IsZero() { // the others follow with the next round
			updates = append(updates, sheetUpdate(u))
		}
	}
	if len(updates) == 0 {
		return nil
	}
	return worksheet.Write(path, updates, nil)
}

// fileName keeps what is safe in the name of a file.
func fileName(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|~$`, r) || r < ' ' {
			return -1
		}
		if r == ' ' {
			return '_'
		}
		return r
	}, s)
	return strings.TrimLeft(s, ".")
}

// DropWorkSheet disconnects the file. It stays where it is.
func (e *Engine) DropWorkSheet() error {
	p, err := e.following()
	if err != nil {
		return err
	}
	if err := e.store.RemoveWorkSheet(p.ID); err != nil {
		return err
	}
	e.touch()
	return nil
}

func (e *Engine) OpenWorkSheet() error {
	p, err := e.following()
	if err != nil {
		return err
	}
	w, err := e.store.WorkSheet(p.ID)
	if err != nil {
		return i18n.Err("no work sheet is connected")
	}
	return e.opts.OpenFile(w.Path)
}

// logWork stores what the manager wants in kule's own file.
func (e *Engine) logWork(projectID int64, list []managerWork) error {
	if len(list) == 0 {
		return nil
	}
	w, err := e.store.WorkSheet(projectID)
	if errors.Is(err, store.ErrNotFound) || err == nil && !w.Own {
		e.log.Warn("manager: rows for a work sheet kule does not keep", "count", len(list))
		return nil
	}
	if err != nil {
		return err
	}
	cut := func(s string) string {
		if r := []rune(strings.TrimSpace(s)); len(r) > workCells {
			return string(r[:workCells]) + " …"
		}
		return strings.TrimSpace(s)
	}
	for _, x := range list {
		u := store.WorkUpdate{ProjectID: projectID, Item: line(x.ID), Area: line(cut(x.Area)), Title: line(cut(x.Title)), Status: x.Status, Priority: x.Priority, Depends: line(cut(x.Depends)), Note: cut(x.Note), CreatedAt: e.now()}
		if u.Item == "" && u.Title == "" {
			continue
		}
		// A chat on chatgpt.com does not have to keep to the words.
		if !slices.Contains(worksheet.Statuses, u.Status) {
			u.Status = ""
		}
		if !slices.Contains(workPriorities, u.Priority) {
			u.Priority = ""
		}
		if err := e.store.AddWorkUpdate(u); err != nil {
			return err
		}
	}
	e.sheetChanged(projectID)
	return nil
}

var workPriorities = []string{"critical", "high", "medium", "low"}

// workRules follows the list of the work in a question. Not translated.
const (
	workRulesOwn = `This file is the memory of the project: later sessions read it to understand what was done. You keep it, through "work" in your answer; kule writes it into the file.
- For everything that was finished, started, found or planned since your last answer, give the row: its "id" from the list, or an empty id for a new row. One row is one deliverable, not one message.
- "status" is planned, in progress, waits, blocked, done or dropped. A row is done only if a report says that it was finished and how it was checked; else it is in progress or waits.
- "note" says what came of it so that somebody can understand it months later: the result, the check and its numbers, files or commits. Only what the reports or the project's files say. "area" is the part of the project, "depends" the ids it needs, "priority" critical, high, medium or low. Leave a field empty to keep what the row has.
`
	workRulesNew = `The file is new and empty. Fill it with this answer: what is finished and what is left, as far as you know it from this conversation, the reports and the documents of the project.
`
	workRulesTheirs = `This file is the memory of the project, and the sessions keep it, not you: leave "work" empty. When a report says something is finished, or a decision changes the plan, and the file does not show it, tell a session that works on it to enter it, with the id of the row.
`
	workRulesAll = `Decide by this list: what comes next is an open row whose dependencies are done, the most important first. It is newer than what you remember.
`
)

// workPart tells the manager what the file says: the numbers, every open row in
// short, and in full the rows that are new or have changed since its last
// answer. seen is what to keep once it has answered.
func workPart(w store.WorkSheet, s sheetState, told string) (text, seen string) {
	var b strings.Builder
	fmt.Fprintf(&b, "\nThe work sheet of the project, %s:\n", filepath.Base(w.Path))
	if s.err != nil && len(s.items) == 0 {
		b.WriteString("(it cannot be read right now: decide without it and say so in \"note\")\n")
		return b.String(), told
	}
	known := map[string]string{}
	_ = json.Unmarshal([]byte(told), &known) // empty before the first answer
	now := map[string]string{}
	var open, news []worksheet.Item
	for _, x := range s.items {
		sum := fnv.New64a()
		fmt.Fprint(sum, x.Title, "\x00", x.Status, "\x00", x.Priority, "\x00", x.Rest)
		now[x.Key()] = fmt.Sprintf("%x", sum.Sum64())
		if !x.Closed {
			open = append(open, x)
		}
		if known[x.Key()] != now[x.Key()] {
			news = append(news, x)
		}
	}
	if w.Own && s.late != nil {
		b.WriteString("(what you wrote last is not in the file yet, it follows. Do not write it again)\n")
	}
	fmt.Fprintf(&b, "%d rows, %d of them closed.\n", len(s.items), len(s.items)-len(open))
	short := func(x worksheet.Item) string {
		out := x.ID + " | " + x.Status
		if x.Priority != "" {
			out += " | " + x.Priority
		}
		return out + " | " + x.Title
	}
	if len(open) > 0 {
		b.WriteString("Open:\n")
		for _, x := range open {
			b.WriteString("- " + state.OneLine(short(x), workRow) + "\n")
		}
	}
	if len(news) > 0 {
		if len(known) == 0 {
			b.WriteString("In full, the newest first:\n")
		} else {
			b.WriteString("New or changed since your last answer, in full:\n")
		}
		slices.Reverse(news)
		slices.SortStableFunc(news, func(a, b worksheet.Item) int { // what is open matters more
			switch {
			case len(known) > 0 || a.Closed == b.Closed:
				return 0
			case a.Closed:
				return 1
			}
			return -1
		})
		room := workDetail
		for i, x := range news {
			row := "- " + short(x)
			if x.Rest != "" {
				row += " | " + x.Rest
			}
			row = state.OneLine(row, workRow)
			if room -= len(row); room < 0 {
				fmt.Fprintf(&b, "(%d more are left out here, they are in the file)\n", len(news)-i)
				break
			}
			b.WriteString(row + "\n")
		}
	}
	switch {
	case !w.Own:
		b.WriteString(workRulesTheirs)
	case len(s.items) == 0:
		b.WriteString(workRulesOwn + workRulesNew)
	default:
		b.WriteString(workRulesOwn)
	}
	b.WriteString(workRulesAll)
	all, _ := json.Marshal(now) // a map of strings
	return b.String(), string(all)
}

// workFor is workPart for a project; both are empty when it has no file.
func (e *Engine) workFor(m store.Manager) (text, seen string, err error) {
	w, s, ok, err := e.sheet(m.ProjectID)
	if err != nil || !ok {
		return "", m.Told, err
	}
	text, seen = workPart(w, s, m.Told)
	return text, seen, nil
}

func (e *Engine) sheetView(p store.Project) (snapshot.WorkSheet, error) {
	view := snapshot.WorkSheet{Found: []string{}}
	w, s, ok, err := e.sheet(p.ID)
	if err != nil {
		return view, err
	}
	if !ok {
		view.Found = findSheets(p.Path)
		return view, nil
	}
	view.Name, view.Own, view.Total = filepath.Base(w.Path), w.Own, len(s.items)
	for _, x := range s.items {
		if !x.Closed {
			view.Open++
		}
	}
	if !s.time.IsZero() {
		view.At = store.FormatTime(s.time)
	}
	if s.err != nil {
		view.Error = s.err.Error()
	} else if s.late != nil {
		view.Error = s.late.Error()
	}
	return view, nil
}

// findSheets lists the Excel files in the project's folder and in its docs.
func findSheets(dir string) []string {
	out := []string{}
	for _, sub := range []string{"", "docs"} {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			continue // most projects have no docs
		}
		for _, f := range entries {
			if n := f.Name(); f.Type().IsRegular() && strings.EqualFold(filepath.Ext(n), ".xlsx") && !strings.HasPrefix(n, "~$") && !strings.HasPrefix(n, ".") {
				out = append(out, filepath.Join(sub, n))
			}
		}
	}
	return out
}
