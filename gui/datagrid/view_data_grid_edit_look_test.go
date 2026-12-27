package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// editLookCfg is a grid with one editable column of each editor kind,
// each narrower than the theme's 160 px field floor.
func editLookCfg() DataGridCfg {
	return DataGridCfg{
		ID: "g",
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(100), Editable: true},
			{ID: "role", Title: "Role", Width: gg.SomeF(90), Editable: true,
				Editor: GridCellEditorSelect, EditorOptions: []string{"QA", "Dev"}},
			{ID: "start", Title: "Start", Width: gg.SomeF(110), Editable: true, Editor: GridCellEditorDate},
			{ID: "on", Title: "On", Width: gg.SomeF(60), Editable: true, Editor: GridCellEditorCheckbox},
		},
		Rows: []GridRow{
			{ID: "a", Cells: map[string]string{"name": "Alex", "role": "QA", "start": "1/2/2024", "on": "true"}},
			{ID: "b", Cells: map[string]string{"name": "Mina", "role": "Dev", "start": "3/4/2023", "on": "false"}},
		},
		Sizing:     gg.FillFixed,
		Height:     240,
		OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
	}
}

// editLookInsetCfg is editLookCfg with 44 px rows and a cell inset on
// the left that differs from the one on the right.
func editLookInsetCfg() DataGridCfg {
	cfg := editLookCfg()
	cfg.RowHeight = 44
	cfg.PaddingCell = gg.NewPadding(2, 9, 2, 7)
	return cfg
}

// editLookRender renders cfg with row b in edit mode, the focus in its
// first editor as F2 leaves it, and returns the frame's root.
func editLookRender(t *testing.T, w *gg.Window, cfg DataGridCfg) *gg.Layout {
	t.Helper()
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	dataGridSetEditingRow("g", "b", w)
	w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 0))
	w.TestRender(nil)
	return w.TestRender(nil)
}

// editLookFind returns the layout with effective ID id.
func editLookFind(t *testing.T, root *gg.Layout, id string) *gg.Layout {
	t.Helper()
	l, ok := root.FindByID(id)
	if !ok {
		t.Fatalf("%s not found", id)
	}
	return l
}

// editLookLeaf is the first descendant of l with no children of its
// own: the text of an Input.
func editLookLeaf(l *gg.Layout) *gg.Layout {
	for len(l.Children) > 0 {
		l = &l.Children[0]
	}
	return l
}

// The editors of an edited row look like the cells they replace
// (#1493): an Input, a Select and a date editor keep the text inset by
// PaddingCell, take no border, and stay inside a column narrower than
// the theme's field floor. A date editor shows its date in the middle
// of the row.
func TestDataGridEditorsLookLikeTheirCells(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	cfg := editLookInsetCfg()
	root := editLookRender(t, w, cfg)
	border := gg.CurrentDataGridStyle().SizeBorder
	for i, col := range cfg.Columns[:3] {
		t.Run(col.ID, func(t *testing.T) {
			cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", col.ID)).Shape
			editor := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, i)).Shape
			if p := editor.Padding; p.Left != 7 || p.Right != 9 {
				t.Errorf("editor padding left %v right %v, want 7 and 9", p.Left, p.Right)
			}
			if editor.SizeBorder != 0 {
				t.Errorf("editor border %v, want 0", editor.SizeBorder)
			}
			if editor.X < cell.X || editor.X+editor.Width > cell.X+cell.Width+0.01 {
				t.Errorf("editor x %v..%v, outside the cell's %v..%v",
					editor.X, editor.X+editor.Width, cell.X, cell.X+cell.Width)
			}
			if got, want := editor.Width, col.Width.Get(0)-2*border; !near(got, want, 0.01) {
				t.Errorf("editor width %v, want the cell's inner %v", got, want)
			}
		})
	}
	t.Run("date in the middle", func(t *testing.T) {
		cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", "start")).Shape
		date := editLookFind(t, root, gg.ScopeID(gg.ScopeIDN("g", dataGridEditFocusScope, 2), "input")).Shape
		if got, want := date.Y+date.Height/2, cell.Y+cell.Height/2; !near(got, want, 0.5) {
			t.Errorf("date field center %v, want the cell's %v", got, want)
		}
	})
}

// A checkbox editor sits where the cell's text started, in the middle
// of the row, and is one line of the cell's text high (#1493).
func TestDataGridCheckboxEditorSitsLikeTheText(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := editLookInsetCfg()
	dataGridLargeText(&cfg, 20)
	root := editLookRender(t, w, cfg)
	cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", "on")).Shape
	checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	if len(checkbox.Children) == 0 {
		t.Fatal("checkbox has no box")
	}
	box := checkbox.Children[0].Shape
	border := gg.CurrentDataGridStyle().SizeBorder
	if got, want := box.X, cell.X+border+7; !near(got, want, 0.01) {
		t.Errorf("box x %v, want %v", got, want)
	}
	if got, want := box.Y+box.Height/2, cell.Y+cell.Height/2; !near(got, want, 0.5) {
		t.Errorf("box center %v, want the cell's %v", got, want)
	}
	if got := box.Height; !near(got, 23, 0.01) { // 20 px text: a 23 px line
		t.Errorf("box %v, want 23", got)
	}
}

// The editors draw in the cell's text: a column's own TextStyle, or
// the grid's (#1493). With 12 px grid text, the Input, Select and date
// editors hold a 13.8 px line, not the theme's 16.1 px. An empty Input
// in a column with a 20 px style holds a 23 px line: empty, it draws
// its placeholder style.
func TestDataGridEditorsTakeTheCellText(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := editLookInsetCfg()
	dataGridLargeText(&cfg, 12)
	big := cfg.TextStyle
	big.Size = 20
	cfg.Columns = append(cfg.Columns, GridColumnCfg{ID: "note", Title: "Note", Width: gg.SomeF(100), Editable: true, TextStyle: &big})
	root := editLookRender(t, w, cfg)
	for _, c := range []struct {
		idx  int
		want float32
	}{{0, 13.8}, {1, 13.8}, {2, 13.8}, {4, 23}} {
		editor := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, c.idx))
		if got := editLookLeaf(editor).Shape.Height; !near(got, c.want, 0.01) {
			t.Errorf("editor %d line %v, want %v", c.idx, got, c.want)
		}
	}
}

// An editor in a column with an empty TextStyle draws the theme's text,
// as the cell does: with 28 px theme text, an empty Input there holds a
// 32.2 px line (#1493).
func TestDataGridEditorTakesTheThemeTextForAnEmptyStyle(t *testing.T) {
	// SetTheme also installs the theme's styles package-wide; restore
	// the app default, a nil window's Theme.
	saved := (*gg.Window)(nil).Theme()
	t.Cleanup(func() { gg.SetTheme(saved) })
	big := gg.ThemeLight.Cfg
	big.TextStyleDef.Size = 28
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTheme(gg.ThemeMaker(big))
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := editLookInsetCfg()
	cfg.Columns[0].TextStyle = &gg.TextStyle{}
	cfg.Rows[1].Cells["name"] = ""
	root := editLookRender(t, w, cfg)
	editor := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 0))
	if got := editLookLeaf(editor).Shape.Height; !near(got, 32.2, 0.01) {
		t.Errorf("editor line %v, want 32.2", got)
	}
}

// editLookTextColor is the color the frame draws text in, and false
// when it draws no such text.
func editLookTextColor(w *gg.Window, text string) (gg.Color, bool) {
	for _, c := range w.Renderers() {
		if c.Kind == gg.RenderText && c.Text == text {
			return c.Color, true
		}
	}
	return gg.Color{}, false
}

// An editor keeps the theme's field background, so it draws in the
// theme's field text color, not the grid's: white grid text in a light
// theme would be white on a white field (#1493). The cell that is not
// edited keeps the grid's color.
func TestDataGridEditorTextKeepsTheFieldColor(t *testing.T) {
	saved := (*gg.Window)(nil).Theme()
	t.Cleanup(func() { gg.SetTheme(saved) })
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTheme(gg.ThemeLight)
	cfg := editLookCfg()
	white := gg.RGB(255, 255, 255)
	cfg.TextStyle = gg.CurrentDataGridStyle().TextStyle
	cfg.TextStyle.Color = white
	editLookRender(t, w, cfg)
	field := w.Theme().TextStyleDef.Color
	for _, c := range []struct {
		text string
		want gg.Color
	}{{"Alex", white}, {"Mina", field}, {"Dev", field}, {"03/04/2023", field}} {
		got, ok := editLookTextColor(w, c.text)
		if !ok {
			t.Errorf("%q not drawn", c.text)
			continue
		}
		if got != c.want {
			t.Errorf("%q color %v, want %v", c.text, got, c.want)
		}
	}
}

// A checkbox editor stays inside its cell: with a 46 px line, 8 px
// insets and a 60 px column, the box is the 42 px left after the
// insets and the cell's borders, not 46 (#1493).
func TestDataGridCheckboxEditorFitsItsColumn(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := editLookCfg()
	dataGridLargeText(&cfg, 40)
	cfg.PaddingCell = gg.NewPadding(2, 8, 2, 8)
	root := editLookRender(t, w, cfg)
	cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", "on")).Shape
	checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	if len(checkbox.Children) == 0 {
		t.Fatal("checkbox has no box")
	}
	box := checkbox.Children[0].Shape
	border := gg.CurrentDataGridStyle().SizeBorder
	if right, limit := box.X+box.Width, cell.X+cell.Width-border-8; right > limit+0.01 {
		t.Errorf("box ends at %v, past the cell's inner edge %v", right, limit)
	}
	if !near(box.Width, 42, 0.01) || !near(box.Height, 42, 0.01) {
		t.Errorf("box %vx%v, want 42x42", box.Width, box.Height)
	}
}

// In the first column of a grid with detail rows, the detail toggle
// shares the cell with the editor, so a checkbox editor there is
// capped at the width left after the toggle (#1493).
func TestDataGridCheckboxEditorFitsBesideTheDetailToggle(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := editLookCfg()
	dataGridLargeText(&cfg, 40)
	cfg.PaddingCell = gg.NewPadding(2, 8, 2, 8)
	on := cfg.Columns[3]
	on.Width = gg.SomeF(70)
	cfg.Columns = []GridColumnCfg{on, cfg.Columns[0]}
	cfg.DetailRowView = func(GridRow, *gg.Window) gg.View { return gg.Text(gg.TextCfg{Text: "detail"}) }
	root := editLookRender(t, w, cfg)
	cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", "on")).Shape
	checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 0))
	if len(checkbox.Children) == 0 {
		t.Fatal("checkbox has no box")
	}
	box := checkbox.Children[0].Shape
	border := gg.CurrentDataGridStyle().SizeBorder
	if right, limit := box.X+box.Width, cell.X+cell.Width-border-8; right > limit+0.01 {
		t.Errorf("box ends at %v, past the cell's inner edge %v", right, limit)
	}
}

// editLookCheckFontSize is the font size of the text the frame draws
// inside box, and false when it draws none there.
func editLookCheckFontSize(w *gg.Window, box *gg.Shape) (float32, bool) {
	for _, c := range w.Renderers() {
		if c.Kind == gg.RenderText && c.Text != "" && c.Text != " " &&
			c.X >= box.X && c.X <= box.X+box.Width && c.Y >= box.Y && c.Y <= box.Y+box.Height {
			return c.FontSize, true
		}
	}
	return 0, false
}

// The check mark scales with a capped checkbox editor, keeping the
// theme's 4 px between glyph and box: in a 40 px column with 8 px
// insets the box is 22 px, so the check is 18 px, not the theme's 14 px
// in a box too small for it at 11 px (#1493).
func TestDataGridCheckboxEditorCheckFitsTheBox(t *testing.T) {
	for _, c := range []struct {
		name  string
		width float32
		text  float32
	}{{"capped", 40, 40}, {"small text", 100, 10}} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := editLookCfg()
			dataGridLargeText(&cfg, c.text)
			cfg.PaddingCell = gg.NewPadding(2, 8, 2, 8)
			cfg.Columns[3].Width = gg.SomeF(c.width)
			cfg.Columns[3].MinWidth = gg.SomeF(c.width)
			cfg.Rows[1].Cells["on"] = "true"
			root := editLookRender(t, w, cfg)
			checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
			box := checkbox.Children[0].Shape
			size, ok := editLookCheckFontSize(w, box)
			if !ok {
				t.Fatal("no check drawn in the box")
			}
			if want := box.Height - 4; !near(size, want, 0.01) {
				t.Errorf("check %v px in a %v px box, want %v", size, box.Height, want)
			}
		})
	}
}

// With no width left after the insets, a checkbox editor drops the
// insets rather than take a zero size, which a Fixed box reads as "fit
// the content": in a 30 px column with a 28 px left inset it is the 28
// px inside the borders, and stays inside the cell (#1493).
func TestDataGridCheckboxEditorWithNoWidthLeft(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	cfg := editLookCfg()
	cfg.PaddingCell = gg.NewPadding(2, 0, 2, 28)
	cfg.Columns[3].Width = gg.SomeF(30)
	cfg.Columns[3].MinWidth = gg.SomeF(30)
	root := editLookRender(t, w, cfg)
	cell := editLookFind(t, root, gg.ScopeID("g", "cell", "b", "on")).Shape
	checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	box := checkbox.Children[0].Shape
	border := gg.CurrentDataGridStyle().SizeBorder
	if box.X < cell.X+border-0.01 || box.X+box.Width > cell.X+cell.Width-border+0.01 {
		t.Errorf("box x %v..%v, outside the cell's inner %v..%v",
			box.X, box.X+box.Width, cell.X+border, cell.X+cell.Width-border)
	}
	if box.Width <= 0 {
		t.Errorf("box width %v, want a box", box.Width)
	}
}

// A column with no width inside its borders still gets a 1 px box, not
// a 0 px one that a Fixed box reads as "fit the content" (#1493).
func TestDataGridCheckboxEditorInAColumnWithNoInnerWidth(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	cfg := editLookCfg()
	cfg.Columns[3].Width = gg.SomeF(2)
	cfg.Columns[3].MinWidth = gg.SomeF(2)
	root := editLookRender(t, w, cfg)
	checkbox := editLookFind(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	if box := checkbox.Children[0].Shape; !near(box.Width, 1, 0.01) {
		t.Errorf("box width %v, want 1", box.Width)
	}
}

func TestGoldenDataGridEditedRow(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 200})
	// The focused editor's caret blinks on the wall clock. The manual
	// clock holds it still, so the golden does not depend on how long
	// the frames took.
	w.TestStep(0)
	cfg := editLookCfg()
	editLookRender(t, w, cfg)
	w.TestGolden(t, gg.GoldenCfg{Name: "data_grid_edited_row", Dir: "testdata/goldens"})
}
