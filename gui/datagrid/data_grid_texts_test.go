package datagrid

import (
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// A total without a Label is named in the app's language, with the
// column's title. The names are cached with the totals, so a language
// switch and a new title must both reach a grid that is already open.
func TestDataGridTotalNamesFollowLocale(t *testing.T) {
	useLocale(t, "en-US")
	title := "Price"
	grid := func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID:      "g",
			Columns: []GridColumnCfg{{ID: "g", Title: "G"}, {ID: "v", Title: title}},
			Rows:    numberedRows(2, "1.5"),
			GroupBy: []string{"g"},
			Aggregates: []GridAggregateCfg{
				{Op: GridAggregateCount},
				{Op: GridAggregateSum, ColID: "v"},
				{Op: GridAggregateAvg, ColID: "v"},
				{Op: GridAggregateMin, ColID: "v"},
				{Op: GridAggregateMax, ColID: "v"},
			},
			MaxHeight: 200,
		})
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 900, Height: 300})
	w.TestRender(grid)
	for _, c := range []struct{ locale, title, want string }{
		{"en-US", "Price", "G: a (2)  count: 2  sum Price: 3  avg Price: 1.5  min Price: 1.5  max Price: 1.5"},
		{"de-DE", "Price", "G: a (2)  Anzahl: 2  Summe Price: 3  Mittelwert Price: 1,5  Min. Price: 1,5  Max. Price: 1,5"},
		{"de-DE", "Preis", "G: a (2)  Anzahl: 2  Summe Preis: 3  Mittelwert Preis: 1,5  Min. Preis: 1,5  Max. Preis: 1,5"},
	} {
		title = c.title
		if err := gg.SetLocaleID(c.locale); err != nil {
			t.Fatal(err)
		}
		layout := w.TestRender(nil)
		if !layoutHasText(layout, c.want, false) {
			t.Errorf("%s: no group header %q, texts %q", c.locale, c.want, layoutTexts(layout, "G: ", nil))
		}
	}
}

// Two locales can share the number format and differ only in a name.
func TestDataGridTotalNamesAreInCacheKey(t *testing.T) {
	useLocale(t, "en-US")
	w := &gg.Window{}
	cfg := &DataGridCfg{
		ID: "g", Rows: numberedRows(2, "1"), GroupBy: []string{"g"},
		Columns:    []GridColumnCfg{{ID: "g"}, {ID: "v"}},
		Aggregates: []GridAggregateCfg{{Op: GridAggregateSum, ColID: "v"}},
	}
	total := func() string {
		return dataGridCachedPresentation(cfg, cfg.Columns, nil, w).Rows[0].AggregateText
	}
	if got := total(); got != "sum v: 2" {
		t.Fatalf("en-US total = %q, want the column's ID where it has no title", got)
	}
	l := gg.CurrentLocale()
	l.StrSum = "total"
	gg.SetLocale(l)
	if got := total(); got != "total v: 2" {
		t.Errorf("total = %q, want the new name", got)
	}
}

// The pager shows the load state beside its arrows, and nothing once
// the rows are there: how the source loads its pages is not for the user.
func TestSourcePagerStatus(t *testing.T) {
	useLocale(t, "de-DE")
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	cfg := &DataGridCfg{ID: "g1"}
	applyDataGridDefaults(cfg)
	for _, kind := range []GridPaginationKind{GridPaginationCursor, GridPaginationOffset} {
		caps := GridDataCapabilities{
			SupportsCursorPagination: kind == GridPaginationCursor,
			SupportsOffsetPagination: kind == GridPaginationOffset,
		}
		for _, c := range []struct {
			name  string
			state dataGridSourceState
			want  []string
		}{
			{"ready", dataGridSourceState{}, nil},
			{"loading", dataGridSourceState{Loading: true}, []string{"Laden..."}},
			{"error", dataGridSourceState{LoadError: "db gone"}, []string{"Fehler", "Erneut versuchen"}},
		} {
			c.state.PaginationKind = kind
			layout := gg.GenerateViewLayout(dataGridSourcePagerRow(cfg, "", c.state, caps, ""), w)
			for _, want := range c.want {
				if !layoutHasText(&layout, want, false) {
					t.Errorf("%s: %q is missing", c.name, want)
				}
			}
			for _, text := range layoutTexts(&layout, "", nil) {
				if text == "" || strings.Contains(text, "Cursor") || strings.Contains(text, "Offset") {
					t.Errorf("%s: the pager shows %q", c.name, text)
				}
			}
		}
	}
}

// A page arrow must not move away under the pointer while the next page
// loads: the load state goes beside the arrows and leaves them in place.
func TestSourcePagerArrowsStayInPlace(t *testing.T) {
	for _, locale := range []string{"en-US", "ar-SA"} {
		useLocale(t, locale)
		cfg := &DataGridCfg{ID: "g1"}
		applyDataGridDefaults(cfg)
		var state dataGridSourceState
		w := gg.NewTestWindow(t, gg.WindowCfg{Width: 900, Height: 300})
		view := func(*gg.Window) gg.View {
			return dataGridSourcePagerRow(cfg, "", state, GridDataCapabilities{SupportsOffsetPagination: true}, "")
		}
		place := func(s dataGridSourceState) [2]float32 {
			s.PaginationKind = GridPaginationOffset
			state = s
			layout := w.TestRender(view)
			prev, okPrev := layout.FindByID("g1:src_prev")
			next, okNext := layout.FindByID("g1:src_next")
			if !okPrev || !okNext {
				t.Fatalf("%s: a page arrow is missing", locale)
			}
			return [2]float32{prev.Shape.X, next.Shape.X}
		}
		ready := place(dataGridSourceState{})
		if got := place(dataGridSourceState{Loading: true}); got != ready {
			t.Errorf("%s: loading moves the arrows from %v to %v", locale, ready, got)
		}
		if got := place(dataGridSourceState{LoadError: "db gone"}); got != ready {
			t.Errorf("%s: an error moves the arrows from %v to %v", locale, ready, got)
		}
	}
}
