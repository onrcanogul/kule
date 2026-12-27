package worksheet

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"kule/internal/i18n"
)

var day = time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local)

func TestReadAFileMadeElsewhere(t *testing.T) {
	items, err := Read("../../testdata/worksheet.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{
		{Sheet: "İş Takibi", ID: "T-1", Title: "Ana menü", Status: "Tamamlandı", Priority: "Orta", Closed: true, Rest: "Faz: 1; Kaynak / not: rapor 1"},
		{Sheet: "İş Takibi", ID: "T-2", Title: "Ödeme sayfası", Status: "Bekliyor", Priority: "Yüksek", Rest: "Faz: 2"},
		{Sheet: "Risk ve Kararlar", ID: "R1", Title: "Mağaza", Status: "Planlandı", Rest: "Sonraki adım: bahar"},
	}
	if len(items) != len(want) {
		t.Fatalf("%+v", items)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("got  %+v\nwant %+v", items[i], want[i])
		}
	}
}

func TestClosed(t *testing.T) {
	for status, want := range map[string]bool{
		"Tamamlandı": true, "TAMAMLANDI": true, "done": true, "İptal edildi": true, "Bitti": true, "Closed": true,
		"Koşullu onay": false, "Tamamlanmadı": false, "Bekliyor": false, "in progress": false, "": false,
	} {
		if Closed(status) != want {
			t.Errorf("%q: %v", status, !want)
		}
	}
}

func TestWriteKeepsWhatTheUserChanged(t *testing.T) {
	for _, language := range i18n.Languages {
		t.Run(language, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.xlsx")
			if err := Create(path, "shop", language); err != nil {
				t.Fatal(err)
			}
			if Create(path, "shop", language) == nil {
				t.Error("an existing file was replaced")
			}
			if items, err := Read(path); err != nil || len(items) != 0 || !Own(path) {
				t.Fatal(items, err)
			}
			write := func(d []Decision, u ...Update) {
				t.Helper()
				for i := range u {
					u[i].At = day
				}
				if err := Write(path, u, d); err != nil {
					t.Fatal(err)
				}
			}
			two := []Decision{{ID: "d1", Text: "one", ReplacedBy: "d2", At: day}, {ID: "d2", Text: "two", ByUser: true, Holds: true, At: day}}
			write(two, Update{Title: "Menu", Status: Progress, Priority: "high", Note: "=1+1"}, Update{Title: "Sync"})

			// The user writes a row and a cell of their own.
			f, err := excelize.OpenFile(path)
			if err != nil {
				t.Fatal(err)
			}
			n := names(language)
			for cell, v := range map[string]string{"A7": "W-010", "C7": "by hand", "B5": "ui"} {
				if err := f.SetCellStr(n.work, cell, v); err != nil {
					t.Fatal(err)
				}
			}
			if err := f.Save(); err != nil {
				t.Fatal(err)
			}
			f.Close()

			write(two[1:], Update{ID: "w-001", Status: Done, Note: "tests pass"}, Update{Title: "menu", Note: "tests pass"}, Update{Title: "Search"}, Update{ID: "W-777"})
			items, err := Read(path)
			if err != nil || len(items) != 4 {
				t.Fatal(items, err)
			}
			if x := items[0]; !x.Closed || x.Status != statusWord(language, Done) || x.Priority != priorityWord(language, "high") || !strings.Contains(x.Rest, ": ui") || strings.Count(x.Rest, "tests pass") != 1 || !strings.Contains(x.Rest, "=1+1") {
				t.Errorf("%+v", x)
			}
			if items[1].Status != statusWord(language, Planned) || items[2].Title != "by hand" || items[3].ID != "W-011" {
				t.Errorf("%+v", items)
			}
			f, err = excelize.OpenFile(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if a, _ := f.GetCellValue(n.decisions, "A5"); a != "d2" {
				t.Errorf("%q", a)
			}
			if a, _ := f.GetCellValue(n.decisions, "A6"); a != "" {
				t.Errorf("an old decision is left: %q", a)
			}
			for cell, want := range map[string]string{"B9": "1", "B11": "3"} { // done and total, without the row that has no status
				if stored, _ := f.GetCellValue(n.overview, cell); stored != want {
					t.Errorf("%s: %q", cell, stored)
				}
				if form, _ := f.GetCellFormula(n.overview, cell); form == "" {
					t.Errorf("%s has lost its formula", cell)
				}
			}
			if form, _ := f.GetCellFormula(n.work, "G5"); form != "" {
				t.Errorf("a note became a formula: %q", form)
			}
		})
	}
}

func TestWriteRefuses(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/worksheet.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	theirs, own := filepath.Join(dir, "theirs.xlsx"), filepath.Join(dir, "own.xlsx")
	if err := errors.Join(os.WriteFile(theirs, raw, 0o600), Create(own, "shop", "en"), os.WriteFile(filepath.Join(dir, "~$own.xlsx"), nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	if Write(theirs, []Update{{Title: "x", At: day}}, nil) == nil || Own(theirs) {
		t.Error("wrote into a file kule did not make")
	}
	if err := Write(own, nil, nil); !errors.Is(err, ErrBusy) {
		t.Errorf("open in excel: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".kule-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
