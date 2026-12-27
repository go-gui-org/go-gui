package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The switches of the column chooser stay clear of its scrollbar in a
// theme with no padding.
func TestColumnChooserLeavesRoomForScrollbar(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 1400, Height: 900})
	w.SetTheme(gg.ThemeDark.WithChanges(func(c *gg.ThemeCfg) { c.Padding = gg.PaddingNone }))
	w.TestRender(func(w *gg.Window) gg.View {
		return pinGrid(w, nil, func(c *DataGridCfg) {
			c.ShowColumnChooser = true
			c.ColumnChooserMaxHeight = 100
			c.Columns = make([]GridColumnCfg, 0, 40)
			for i := range 40 {
				c.Columns = append(c.Columns, GridColumnCfg{
					ID: gg.ScopeIDN("", "c", i), Title: gg.ScopeIDN("", "C", i),
				})
			}
		})
	})
	w.TestRender(nil)
	if err := w.TestClick(gg.ScopeID("g", "column_chooser")); err != nil {
		t.Fatal(err)
	}
	root := w.TestRender(nil)
	popupID := gg.ScopeID("g", "col-chooser")
	popup := pinFind(t, root, popupID)
	sw := pinFind(t, root, gg.ScopeID(popupID, gg.ScopeIDN("", "c", 0)))
	bar := w.Theme().ScrollbarStyle.Size + w.Theme().ScrollbarStyle.GapEdge
	if free := popup.X + popup.Width - (sw.X + sw.Width); free < bar {
		t.Errorf("%v px beside the switch, the bar needs %v", free, bar)
	}
}
