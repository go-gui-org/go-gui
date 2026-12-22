package datagrid

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	gg "github.com/go-gui-org/go-gui/gui"
)

// a11yCapture keeps the last node tree that the window sent to the platform.
// Shape keeps its accessibility data private, so this is how another package
// reads a name. A method that is not overridden here panics if it is called.
type a11yCapture struct {
	gg.NativePlatform
	nodes []gg.A11yNode
}

func (*a11yCapture) A11yInit(func(action, index int)) {}
func (*a11yCapture) A11yDestroy()                     {}

func (*a11yCapture) SetSystemAppearanceCallback(func(gg.Appearance)) {}

func (c *a11yCapture) A11ySync(nodes []gg.A11yNode, count, _ int) {
	c.nodes = append(c.nodes[:0], nodes[:count]...)
}

// renderNames renders views and returns the frame and its node tree.
func renderNames(t *testing.T, views func(w *gg.Window) []gg.View) (*gg.Layout, []gg.A11yNode) {
	t.Helper()
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 900, Height: 600})
	capture := &a11yCapture{}
	w.SetNativePlatform(capture)
	w.TestRender(func(w *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{Sizing: gg.FillFill, Content: views(w)})
	})
	w.TestStep(time.Second)
	return w.TestRender(nil), capture.nodes
}

func hasWord(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	})
}

func layoutHasWord(l *gg.Layout) bool {
	if l.Shape != nil && l.Shape.TC != nil && hasWord(l.Shape.TC.Text) {
		return true
	}
	for i := range l.Children {
		if layoutHasWord(&l.Children[i]) {
			return true
		}
	}
	return false
}

// glyphButtons lists the buttons below l that have no text to take a name from.
func glyphButtons(l *gg.Layout, out *[]*gg.Shape) {
	if s := l.Shape; s != nil && s.A11YRole == gg.AccessRoleButton && !layoutHasWord(l) {
		*out = append(*out, s)
	}
	for i := range l.Children {
		glyphButtons(&l.Children[i], out)
	}
}

func namesCfg(dir gg.TextDirection) *DataGridCfg {
	cfg := &DataGridCfg{
		ID:                     "g",
		OnColumnOrderChange:    func([]string, gg.EventCtx) {},
		OnColumnPinChange:      func(string, GridColumnPin, gg.EventCtx) {},
		OnPageChange:           func(int, gg.EventCtx) {},
		OnDetailExpandedChange: func(map[string]bool, gg.EventCtx) {},
	}
	applyDataGridDefaults(cfg)
	cfg.textDir = dir
	return cfg
}

// Each glyph button of the grid says what a press does (#1657). Left and
// right follow the screen, so they swap with the arrows under RTL.
func TestDataGridButtonNames(t *testing.T) {
	l := gg.CurrentLocale()
	for _, c := range []struct {
		dir         gg.TextDirection
		left, right string
		pinL, pinR  string
	}{
		{gg.TextDirLTR, l.StrMoveColumnLeft, l.StrMoveColumnRight, l.StrPinColumnLeft, l.StrPinColumnRight},
		{gg.TextDirRTL, l.StrMoveColumnRight, l.StrMoveColumnLeft, l.StrPinColumnRight, l.StrPinColumnLeft},
	} {
		cfg := namesCfg(c.dir)
		_, nodes := renderNames(t, func(*gg.Window) []gg.View {
			col := func(id string, pin GridColumnPin) GridColumnCfg {
				return GridColumnCfg{ID: id, Reorderable: true, Pin: pin}
			}
			views := []gg.View{
				dataGridReorderControls(cfg, col("a", GridColumnPinNone)),
				dataGridPinControl(cfg, col("a", GridColumnPinNone)),
				dataGridPinControl(cfg, col("b", GridColumnPinLeft)),
				dataGridPinControl(cfg, col("c", GridColumnPinRight)),
				dataGridPagerPrevButton(cfg, cfg.OnPageChange, 1, "", false, "◀"),
				dataGridPagerNextButton(cfg, cfg.OnPageChange, 1, 3, "", false, "▶"),
				dataGridRowDeleteButton(dataGridCtx{cfg: cfg}, "r1"),
				dataGridDetailToggleControl(cfg, "r1", false, true, ""),
				dataGridDetailToggleControl(cfg, "r2", true, true, ""),
			}
			return append(views, dataGridSourcePagerNav(cfg, "", GridPaginationOffset, 10, dataGridSourceState{})...)
		})
		var got []string
		for _, n := range nodes {
			if n.Role == gg.AccessRoleButton {
				got = append(got, n.Label)
			}
		}
		want := []string{
			c.left, c.right,
			c.pinL, c.pinR, l.StrUnpinColumn,
			l.StrPrevPage, l.StrNextPage,
			l.StrDelete, l.StrExpand, l.StrCollapse,
			l.StrPrevPage, l.StrNextPage,
		}
		if !slices.Equal(got, want) {
			t.Errorf("dir %d:\n got %q\nwant %q", c.dir, got, want)
		}
	}
}

// A grid with its features on has no button without a name. The header
// controls show only on a hovered column, so the test above covers them.
func TestDataGridHasNoUnnamedButton(t *testing.T) {
	layout, nodes := renderNames(t, func(w *gg.Window) []gg.View {
		return []gg.View{New(w, DataGridCfg{
			ID:                     "g",
			Columns:                []GridColumnCfg{{ID: "v", Title: "V"}},
			Rows:                   numberedRows(30, "x"),
			PageSize:               10,
			OnPageChange:           func(int, gg.EventCtx) {},
			OnDetailExpandedChange: func(map[string]bool, gg.EventCtx) {},
			DetailRowView:          func(GridRow, *gg.Window) gg.View { return gg.Column(gg.ContainerCfg{}) },
			ShowColumnChooser:      true,
			ShowCRUDToolbar:        true,
			MaxHeight:              400,
		})}
	})
	var glyphs []*gg.Shape
	glyphButtons(layout, &glyphs)
	if len(glyphs) == 0 {
		t.Fatal("no glyph button to check")
	}
	// A node is matched to its shape by place: the node carries the name.
	for _, shape := range glyphs {
		named := slices.ContainsFunc(nodes, func(n gg.A11yNode) bool {
			return n.Role == gg.AccessRoleButton && hasWord(n.Label) &&
				n.X == shape.X && n.Y == shape.Y && n.W == shape.Width && n.H == shape.Height
		})
		if !named {
			t.Errorf("button %q has no name", shape.ID)
		}
	}
}
