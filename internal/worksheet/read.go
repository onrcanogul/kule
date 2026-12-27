// Package worksheet reads and writes the Excel file that says what is done in a
// project and what is left. It reads any file that has a table with an id and a
// status column; it only writes into files it has made itself.
package worksheet

import (
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"

	"kule/internal/i18n"
)

const (
	headerWithin = 12     // the header row is one of the first rows
	sizeLimit    = 100e6  // of the unpacked file, in bytes
	nothing      = "—–- " // what people write into a cell that has no value
)

// Item is one row of a table.
type Item struct {
	Sheet    string
	ID       string
	Title    string
	Status   string // as written in the file
	Priority string
	Closed   bool   // finished or given up
	Rest     string // the other columns, as "name: value" on one line
}

// Key tells the rows of all tables apart.
func (i Item) Key() string { return i.Sheet + "/" + i.ID }

var (
	idNames       = []string{"id", "no", "nr", "#"}
	statusNames   = []string{"status", "state", "durum"}
	priorityNames = []string{"priority", "oncelik"}
	titleNames    = []string{"work", "task", "title", "item", "topic", "subject", "is", "gorev", "baslik", "konu", "teslimat"}
	closedWords   = []string{"done", "completed", "closed", "resolved", "dropped", "cancelled", "canceled", "tamamlandi", "bitti", "kapandi", "kapatildi", "cozuldu", "iptal", "vazgecildi"}
)

// fold makes names comparable: lowercase, without Turkish letters.
func fold(s string) string {
	s = strings.NewReplacer("İ", "i", "I", "i", "ı", "i", "Ö", "o", "ö", "o", "Ü", "u", "ü", "u", "Ş", "s", "ş", "s", "Ç", "c", "ç", "c", "Ğ", "g", "ğ", "g").Replace(s)
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// Closed tells whether a status means that nothing is left to do.
func Closed(status string) bool {
	status = fold(status)
	return slices.ContainsFunc(closedWords, func(w string) bool { return strings.HasPrefix(status, w) })
}

func open(path string) (*excelize.File, error) {
	f, err := excelize.OpenFile(path, excelize.Options{UnzipSizeLimit: sizeLimit, UnzipXMLSizeLimit: sizeLimit})
	if err != nil {
		return nil, i18n.Err("the work sheet could not be read: %w", err)
	}
	return f, nil
}

// Read lists the rows of every table with an id and a status.
func Read(path string) ([]Item, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	own := ownSheets(f)
	items, found := []Item{}, false
	for _, name := range f.GetSheetList() {
		if own != nil && name != own.work {
			continue
		}
		rows, err := f.GetRows(name)
		if err != nil {
			return nil, i18n.Err("the work sheet could not be read: %w", err)
		}
		at, c := header(rows)
		if at < 0 {
			continue
		}
		found = true
		items = append(items, c.items(name, rows[at+1:])...)
	}
	if !found {
		return nil, i18n.Err("this file has no table with an id and a status column")
	}
	return items, nil
}

// columns says where a table keeps what. A column that is missing is -1.
type columns struct {
	names                       []string
	id, title, status, priority int
}

// header finds the first row that names an id and a status column.
func header(rows [][]string) (int, columns) {
	for at, row := range rows[:min(len(rows), headerWithin)] {
		c := columns{names: row, id: -1, title: -1, status: -1, priority: -1}
		for i, name := range row {
			name = fold(name)
			first := strings.TrimSpace(strings.FieldsFunc(name+" ", func(r rune) bool { return strings.ContainsRune("/(,:", r) })[0])
			switch {
			case c.id < 0 && slices.Contains(idNames, name):
				c.id = i
			case c.status < 0 && slices.Contains(statusNames, first):
				c.status = i
			case c.priority < 0 && slices.Contains(priorityNames, first):
				c.priority = i
			case c.title < 0 && slices.Contains(titleNames, first):
				c.title = i
			}
		}
		if c.id >= 0 && c.status >= 0 {
			return at, c
		}
	}
	return -1, columns{}
}

func (c columns) items(sheet string, rows [][]string) []Item {
	var out []Item
	for _, row := range rows {
		cell := func(i int) string {
			if i < 0 || i >= len(row) {
				return ""
			}
			return strings.Join(strings.Fields(row[i]), " ")
		}
		x := Item{Sheet: sheet, ID: cell(c.id), Title: cell(c.title), Status: cell(c.status), Priority: cell(c.priority)}
		if x.ID == "" {
			continue
		}
		x.Closed = Closed(x.Status)
		var rest []string
		for i, name := range c.names {
			if v := cell(i); i != c.id && i != c.title && i != c.status && i != c.priority && strings.Trim(v, nothing) != "" {
				rest = append(rest, strings.Join(strings.Fields(name), " ")+": "+v)
			}
		}
		x.Rest = strings.Join(rest, "; ")
		out = append(out, x)
	}
	return out
}
