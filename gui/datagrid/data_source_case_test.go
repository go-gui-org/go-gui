package datagrid

import (
	"slices"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The quick filter and every op of the filter row ignore case for all
// letters, not only for A–Z (#1542).
func TestInMemoryFilterIgnoresCase(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource([]GridRow{
		{ID: "Ä", Cells: map[string]string{"name": "Äpfel"}},
		{ID: "ä", Cells: map[string]string{"name": "äpfel"}},
		{ID: "A", Cells: map[string]string{"name": "Apfel"}},
		{ID: "R", Cells: map[string]string{"name": "Rote ÄPFEL, reif"}},
		{ID: "М", Cells: map[string]string{"name": "МОСКВА"}},
		{ID: "Ο", Cells: map[string]string{"name": "ΟΔΟΣ"}},
	})
	both := []string{"Ä", "ä"}
	all := []string{"Ä", "ä", "R"}
	for _, c := range []struct {
		op, text string
		want     []string
	}{
		{"quick", "äp", all},
		{"quick", "Äp", all},
		{"quick", "AP", []string{"A"}},
		{"quick", "москва", []string{"М"}},
		{"quick", "οδος", []string{"Ο"}},
		{"contains", "ÄPF", all},
		{"equals", "äPFEL", both},
		{"equals", "äpfe", nil},
		{"starts_with", "äp", both},
		{"starts_with", "ap", []string{"A"}},
		{"ends_with", "äPFEL", both},
		{"ends_with", "ОСКВА", []string{"М"}},
		{"ends_with", "оскв", nil},
	} {
		q := GridQueryState{Filters: []GridFilter{{ColID: "name", Op: c.op, Value: c.text}}}
		if c.op == "quick" {
			q = GridQueryState{QuickFilter: c.text}
		}
		res, err := src.FetchData(GridDataRequest{Query: q, Page: GridOffsetPageReq{EndIndex: 10}})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range res.Rows {
			got = append(got, r.ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s %q finds %q, want %q", c.op, c.text, got, c.want)
		}
	}
}

// An equals filter reads a date as a day when the short date holds a
// word, in either case. None of these texts is the shown 4.3.2023 letter
// for letter, so only reading the day finds the row (#1542).
func TestDataGridDateEqualsFilterIgnoresCaseOfFormatWord(t *testing.T) {
	useLocale(t, "en-US")
	rows := []GridRow{{ID: "1", Cells: map[string]string{"day": "2023-03-04"}}}
	for _, c := range []struct {
		format, text string
		want         int
	}{
		{"D/M/YYYY έτος", " 4/3/2023 έτος ", 1},
		{"D/M/YYYY έτος", "04/3/2023 ΈΤΟΣ", 1},
		{"D/M/YYYY έτος", "05/3/2023 έτος", 0},
		{"D.M.YYYY г.", "04.3.2023 г.", 1},
		{"D.M.YYYY г.", "04.3.2023 Г.", 1},
		{"D.M.YYYY Г.", "04.3.2023 г.", 1},
		{"D.M.YYYY yılı", "04.3.2023 yılı", 1},
		// The words SS and Pm do not become the tokens ss and pm.
		{"D/M/YYYY SS", "04/3/2023 00", 0},
		{"D/M/YYYY Pm", "04/3/2023 am", 0},
	} {
		l := gg.CurrentLocale()
		l.Date.ShortDate = c.format
		gg.SetLocale(l)
		q := newDataGridDateQuery([]GridColumnCfg{{ID: "day", Editor: GridCellEditorDate}}, c.format)
		got := dataGridSourceApplyQueryDates(rows, GridQueryState{
			Filters: []GridFilter{{ColID: "day", Op: "equals", Value: c.text}},
		}, &q)
		if len(got) != c.want {
			t.Errorf("format %q: equals %q finds %d rows, want %d", c.format, c.text, len(got), c.want)
		}
	}
}
