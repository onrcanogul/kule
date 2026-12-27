package worksheet

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"kule/internal/i18n"
)

// Statuses a row can get from kule, in the order of the overview.
const (
	Planned  = "planned"
	Progress = "in progress"
	Waits    = "waits"
	Blocked  = "blocked"
	Done     = "done"
	Dropped  = "dropped"
)

var Statuses = []string{Planned, Progress, Waits, Blocked, Done, Dropped}

const (
	headRow  = 4
	firstRow = headRow + 1
	lastRow  = 2000  // of the formulas and the lists to choose from
	cellMax  = 30000 // Excel allows 32767 characters
	idPrefix = "W-"
	fontName = "Calibri"
)

// ErrBusy means that the file cannot be written right now. Trying again later
// is enough.
var ErrBusy = i18n.Err("the work sheet is open in excel. what is new goes in when you close it")

// Update changes the row with this ID, or adds one when ID is empty. An empty
// field leaves what is there.
type Update struct {
	ID, Area, Title, Status, Priority, Depends, Note string
	At                                               time.Time
}

// Decision is a row of the second table, which is written anew every time.
type Decision struct {
	ID, Text, Why, ReplacedBy string
	ByUser, Holds             bool
	At                        time.Time
}

// own are the names of the sheets in a file kule has made.
type own struct{ language, overview, work, decisions string }

func names(language string) own {
	return own{language, i18n.In(language, "overview"), i18n.In(language, "work"), i18n.In(language, "decisions")}
}

func ownSheets(f *excelize.File) *own {
	for _, l := range i18n.Languages {
		n := names(l)
		all := true
		for _, sheet := range []string{n.overview, n.work, n.decisions} {
			i, err := f.GetSheetIndex(sheet)
			all = all && err == nil && i >= 0
		}
		if all {
			return &n
		}
	}
	return nil
}

// Own tells whether kule has made this file and may write into it.
func Own(path string) bool {
	f, err := open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	return ownSheets(f) != nil
}

func statusWord(language, status string) string {
	switch status {
	case Planned:
		return i18n.In(language, "planned")
	case Progress:
		return i18n.In(language, "in progress")
	case Waits:
		return i18n.In(language, "waits")
	case Blocked:
		return i18n.In(language, "blocked")
	case Done:
		return i18n.In(language, "done")
	case Dropped:
		return i18n.In(language, "dropped")
	}
	return status
}

func priorities(language string) []string {
	return []string{i18n.In(language, "critical"), i18n.In(language, "high"), i18n.In(language, "medium"), i18n.In(language, "low")}
}

func priorityWord(language, priority string) string {
	for i, p := range priorities(i18n.English) {
		if p == priority {
			return priorities(language)[i]
		}
	}
	return priority
}

// Create makes the file. It fails if there is one already.
func Create(path, project, language string) error {
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return i18n.Err("%s is there already", filepath.Base(path))
	}
	f := excelize.NewFile()
	defer f.Close()
	b := builder{f: f, own: names(language)}
	b.do(f.SetSheetName("Sheet1", b.overview))
	for _, sheet := range []string{b.work, b.decisions} {
		_, err := f.NewSheet(sheet)
		b.do(err)
	}
	b.styles()
	b.table(b.work, i18n.In(language, "work"), i18n.In(language, "kule finds a row by its id. everything else can be changed by hand."), []column{
		{"id", 9}, {i18n.In(language, "area"), 16}, {i18n.In(language, "task"), 52}, {i18n.In(language, "status"), 14}, {i18n.In(language, "priority"), 11},
		{i18n.In(language, "depends on"), 16}, {i18n.In(language, "source and note"), 70}, {i18n.In(language, "added"), 12}, {i18n.In(language, "changed"), 12},
	})
	b.table(b.decisions, i18n.In(language, "decisions"), i18n.In(language, "kule writes this page anew every time. change decisions in kule."), []column{
		{"id", 7}, {i18n.In(language, "date"), 12}, {i18n.In(language, "decided by"), 14}, {i18n.In(language, "decision"), 60}, {i18n.In(language, "why"), 60}, {i18n.In(language, "status"), 16}, {i18n.In(language, "changed by"), 12},
	})
	b.choices()
	b.summary(project)
	b.count()
	b.do(f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: ptr(true)}))
	if b.err != nil {
		return b.err
	}
	return save(f, path, nil)
}

// Write puts updates into the work table and the decisions into theirs. Rows
// and cells it is not told about stay as they are.
func Write(path string, updates []Update, decisions []Decision) error {
	if _, err := os.Lstat(filepath.Join(filepath.Dir(path), "~$"+filepath.Base(path))); err == nil {
		return ErrBusy
	}
	before, err := os.Stat(path)
	if err != nil {
		return i18n.Err("the work sheet could not be read: %w", err)
	}
	f, err := open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	n := ownSheets(f)
	if n == nil {
		return i18n.Err("kule did not make this file and does not write into it")
	}
	b := builder{f: f, own: *n}
	b.styles()
	b.update(updates)
	b.decide(decisions)
	b.count()
	if b.err != nil {
		return b.err
	}
	return save(f, path, before)
}

// save replaces the file in one step, unless somebody changed it meanwhile.
func save(f *excelize.File, path string, before fs.FileInfo) error {
	failed := func(err error) error { return i18n.Err("the work sheet could not be written: %w", err) }
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kule-*.xlsx")
	if err != nil {
		return failed(err)
	}
	defer os.Remove(tmp.Name())
	_, err = f.WriteTo(tmp)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return failed(err)
	}
	mode := fs.FileMode(0o644)
	if before != nil {
		mode = before.Mode().Perm()
		if now, err := os.Stat(path); err != nil || !now.ModTime().Equal(before.ModTime()) || now.Size() != before.Size() {
			return ErrBusy
		}
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return failed(err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return failed(err)
	}
	return nil
}

type column struct {
	name  string
	width float64
}

// builder keeps the first error, so that the steps read as a list.
type builder struct {
	f *excelize.File
	own
	err                        error
	title, dim, head, cell, no int
}

func (b *builder) do(err error) {
	if b.err == nil && err != nil {
		b.err = i18n.Err("the work sheet could not be written: %w", err)
	}
}

func (b *builder) set(sheet string, col, row int, text string) {
	if utf8.RuneCountInString(text) > cellMax {
		text = string([]rune(text)[:cellMax]) + " …"
	}
	b.do(b.f.SetCellStr(sheet, cellName(col, row), text))
}

func (b *builder) get(sheet string, col, row int) string {
	text, err := b.f.GetCellValue(sheet, cellName(col, row))
	b.do(err)
	return text
}

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row) // both are above zero
	return name
}

func ptr[T any](v T) *T { return &v }

func (b *builder) styles() {
	style := func(s excelize.Style) int {
		id, err := b.f.NewStyle(&s)
		b.do(err)
		return id
	}
	line := []excelize.Border{{Type: "bottom", Color: "D9D9DE", Style: 1}}
	b.title = style(excelize.Style{Font: &excelize.Font{Family: fontName, Bold: true, Size: 16}})
	b.dim = style(excelize.Style{Font: &excelize.Font{Family: fontName, Color: "6B6B76"}})
	b.head = style(excelize.Style{Font: &excelize.Font{Family: fontName, Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2B2A33"}}, Alignment: &excelize.Alignment{Vertical: "center"}})
	b.cell = style(excelize.Style{Font: &excelize.Font{Family: fontName}, Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}, Border: line})
	b.no = style(excelize.Style{Font: &excelize.Font{Family: fontName, Bold: true}, Alignment: &excelize.Alignment{Vertical: "top"}, Border: line})
}

func (b *builder) table(sheet, title, about string, cols []column) {
	b.set(sheet, 1, 1, title)
	b.do(b.f.SetCellStyle(sheet, "A1", "A1", b.title))
	b.set(sheet, 1, 2, about)
	b.do(b.f.SetCellStyle(sheet, "A2", "A2", b.dim))
	for i, c := range cols {
		name, err := excelize.ColumnNumberToName(i + 1)
		b.do(err)
		b.do(b.f.SetColWidth(sheet, name, name, c.width))
		b.set(sheet, i+1, headRow, c.name)
	}
	last := cellName(len(cols), headRow)
	b.do(b.f.SetCellStyle(sheet, cellName(1, headRow), last, b.head))
	b.do(b.f.SetRowHeight(sheet, headRow, 22))
	b.do(b.f.AutoFilter(sheet, cellName(1, headRow)+":"+last, nil))
	b.do(b.f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: headRow, TopLeftCell: cellName(1, firstRow), ActivePane: "bottomLeft"}))
}

// The columns of the work table, counted from 1.
const (
	colID = iota + 1
	colArea
	colTitle
	colStatus
	colPriority
	colDepends
	colNote
	colAdded
	colChanged
)

// choices adds the lists to choose from and the colors of the statuses.
func (b *builder) choices() {
	var words []string
	for _, s := range Statuses {
		words = append(words, statusWord(b.language, s))
	}
	for col, list := range map[int][]string{colStatus: words, colPriority: priorities(b.language)} {
		dv := excelize.NewDataValidation(true)
		dv.Sqref = cellName(col, firstRow) + ":" + cellName(col, lastRow)
		b.do(dv.SetDropList(list))
		b.do(b.f.AddDataValidation(b.work, dv))
	}
	colors := map[string][2]string{Done: {"1E6B3C", "DDF3E4"}, Progress: {"1F4E8C", "DFEAF8"}, Waits: {"7A5200", "FBEFD5"}, Blocked: {"9C1C1C", "FADEDE"}, Dropped: {"6B6B76", "EDEDF0"}}
	var rules []excelize.ConditionalFormatOptions
	for _, s := range Statuses {
		c, ok := colors[s]
		if !ok {
			continue
		}
		id, err := b.f.NewConditionalStyle(&excelize.Style{Font: &excelize.Font{Family: fontName, Color: c[0]}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{c[1]}}})
		b.do(err)
		rules = append(rules, excelize.ConditionalFormatOptions{Type: "cell", Criteria: "==", Value: strconv.Quote(statusWord(b.language, s)), Format: &id})
	}
	b.do(b.f.SetConditionalFormat(b.work, cellName(colStatus, firstRow)+":"+cellName(colStatus, lastRow), rules))
}

// summary fills the first page. Its numbers are formulas, so they also follow
// what the user changes.
func (b *builder) summary(project string) {
	s := b.overview
	b.set(s, 1, 1, project)
	b.do(b.f.SetCellStyle(s, "A1", "A1", b.title))
	b.set(s, 1, 2, i18n.In(b.language, "what is done and what is left"))
	b.do(b.f.SetCellStyle(s, "A2", "A2", b.dim))
	b.set(s, 1, headRow, i18n.In(b.language, "status"))
	b.set(s, 2, headRow, i18n.In(b.language, "count"))
	b.do(b.f.SetCellStyle(s, "A4", "B4", b.head))
	b.do(b.f.SetColWidth(s, "A", "A", 24))
	b.do(b.f.SetColWidth(s, "B", "B", 12))
	row := firstRow
	for _, status := range Statuses {
		b.set(s, 1, row, statusWord(b.language, status))
		b.do(b.f.SetCellFormula(s, cellName(2, row), fmt.Sprintf("COUNTIF('%s'!D%d:D%d,A%d)", b.work, firstRow, lastRow, row)))
		row++
	}
	b.set(s, 1, row, i18n.In(b.language, "total"))
	b.do(b.f.SetCellFormula(s, cellName(2, row), fmt.Sprintf("SUM(B%d:B%d)", firstRow, row-1)))
	b.do(b.f.SetCellStyle(s, cellName(1, firstRow), cellName(2, row-1), b.cell))
	b.do(b.f.SetCellStyle(s, cellName(1, row), cellName(2, row), b.no))
}

// count stores the results of the formulas on the first page. Excel works them
// out itself, but a preview and most programs only show what is stored.
func (b *builder) count() {
	for row := firstRow; row <= firstRow+len(Statuses); row++ {
		cell := cellName(2, row)
		formula, err := b.f.GetCellFormula(b.overview, cell)
		b.do(err)
		if formula == "" {
			continue // the user has changed the page
		}
		text, err := b.f.CalcCellValue(b.overview, cell)
		if n, bad := strconv.Atoi(text); err == nil && bad == nil {
			b.do(b.f.SetCellInt(b.overview, cell, int64(n)))
			b.do(b.f.SetCellFormula(b.overview, cell, formula))
		}
	}
}

// update writes into the rows with a known id and adds the others below.
func (b *builder) update(updates []Update) {
	rows, err := b.f.GetRows(b.work)
	b.do(err)
	at, titles, last, top := map[string]int{}, map[string]int{}, headRow, 0
	for i := firstRow; i <= len(rows); i++ {
		row := rows[i-1]
		if strings.Join(row, "") == "" {
			continue
		}
		last = i
		id := strings.TrimSpace(row[0])
		at[fold(id)] = i
		if len(row) >= colTitle {
			titles[fold(row[colTitle-1])] = i
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(id, idPrefix)); err == nil {
			top = max(top, n)
		}
	}
	for _, u := range updates {
		row := at[fold(u.ID)]
		if u.ID == "" || row == 0 {
			// The same work twice is the same row: an update that is repeated
			// after an interruption must not add another one.
			row = titles[fold(u.Title)]
		}
		if row == 0 && strings.TrimSpace(u.Title) == "" {
			continue // an id that does not exist, and nothing to call it
		}
		day := u.At.Local().Format("2006-01-02")
		if row == 0 {
			last, top = last+1, top+1
			row = last
			id := fmt.Sprintf("%s%03d", idPrefix, top)
			at[fold(id)], titles[fold(u.Title)] = row, row
			b.set(b.work, colID, row, id)
			b.set(b.work, colAdded, row, day)
			b.do(b.f.SetCellStyle(b.work, cellName(1, row), cellName(colChanged, row), b.cell))
			b.do(b.f.SetCellStyle(b.work, cellName(1, row), cellName(1, row), b.no))
			if u.Status == "" {
				u.Status = Planned
			}
		}
		for col, text := range map[int]string{colArea: u.Area, colTitle: u.Title, colStatus: statusWord(b.language, u.Status), colPriority: priorityWord(b.language, u.Priority), colDepends: u.Depends} {
			if text = strings.TrimSpace(text); text != "" {
				b.set(b.work, col, row, text)
			}
		}
		if note := strings.TrimSpace(u.Note); note != "" {
			old := b.get(b.work, colNote, row)
			if note = day + ": " + note; !strings.Contains(old, note) { // the newest first
				b.set(b.work, colNote, row, strings.TrimSpace(note+"\n"+old))
			}
		}
		b.set(b.work, colChanged, row, day)
	}
}

func (b *builder) decide(decisions []Decision) {
	rows, err := b.f.GetRows(b.decisions)
	b.do(err)
	const cols = 7
	for i, d := range decisions {
		row := firstRow + i
		by, status := i18n.In(b.language, "manager"), i18n.In(b.language, "holds")
		if d.ByUser {
			by = i18n.In(b.language, "you")
		}
		switch {
		case d.ReplacedBy != "":
			status = i18n.In(b.language, "changed")
		case !d.Holds:
			status = i18n.In(b.language, "taken back")
		}
		for col, text := range []string{d.ID, d.At.Local().Format("2006-01-02"), by, d.Text, d.Why, status, d.ReplacedBy} {
			b.set(b.decisions, col+1, row, text)
		}
		b.do(b.f.SetCellStyle(b.decisions, cellName(1, row), cellName(cols, row), b.cell))
	}
	for row := firstRow + len(decisions); row <= len(rows); row++ {
		for col := 1; col <= cols; col++ {
			b.set(b.decisions, col, row, "")
		}
	}
}
