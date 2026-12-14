//go:build !wasm

package soft

import (
	"strconv"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/gpu"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A line and the boxes beside it share device edges: no pixel of the parent
// color shows between them, and the line keeps one thickness (#1436).
func TestNoSeamBesideSeparator(t *testing.T) {
	bg, fill, line := gui.RGB(0, 0, 255), gui.RGB(0, 255, 0), gui.RGB(255, 0, 0)
	for _, s := range []float32{1.25, 1.3, 1.5, 1.75, 2.6} {
		for i := range 20 {
			above := 20 + float32(i)/10
			w := newBackendTestWindow(t, gui.WindowCfg{Width: 40, Height: 60, State: new(int)})
			w.SetView(func(*gui.Window) gui.View {
				box := func(h float32) gui.View {
					return gui.Rectangle(gui.RectangleCfg{
						Color: fill, Height: h, Sizing: gui.FillFixed})
				}
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Color: bg, Padding: gui.NoPadding,
					SizeBorder: gui.NoBorder, Spacing: gui.NoSpacing,
					Radius: gui.NoRadius,
					Content: []gui.View{
						box(above),
						gui.Separator(gui.SeparatorCfg{Color: line, Size: 1}),
						box(10),
					},
				})
			})
			img, err := RenderToImage(w, s)
			Release(w)
			if err != nil {
				t.Fatal(err)
			}
			x := img.Bounds().Dx() / 2
			reds, seams := 0, 0
			for y := range int((above + 8) * s) {
				switch c := img.RGBAAt(x, y); {
				case c.R > 200:
					reds++
				case c.G < 60:
					seams++
				}
			}
			if want := int(gpu.SnapThickness(1, s)); reds != want || seams != 0 {
				t.Errorf("scale %v above %v: line %d px (want %d), %d seam px",
					s, above, reds, want, seams)
			}
		}
	}
}

// An opaque header cell fill must not erase part of the previous cell's top
// or bottom border (#1436).
func TestDataGridHeaderFillKeepsBorder(t *testing.T) {
	line := gui.RGB(255, 0, 0)
	for _, s := range []float32{1.25, 1.3, 1.5, 1.75, 2.6} {
		for i := range 20 {
			width := 50 + float32(i)*0.13
			cols := make([]datagrid.GridColumnCfg, 4)
			for c := range cols {
				id := strconv.Itoa(c)
				cols[c] = datagrid.GridColumnCfg{ID: id, Title: id,
					Width: gui.Some(width)}
			}
			w := newBackendTestWindow(t, gui.WindowCfg{Width: 300, Height: 120, State: new(int)})
			w.SetView(func(w *gui.Window) gui.View {
				cfg := datagrid.DataGridCfg{ID: "g", SizeBorder: gui.BorderPx(1),
					Columns: cols, Rows: []datagrid.GridRow{{ID: "0"}}}
				cfg.ColorsRow.Border = line
				cfg.ColorsHeader.Base = gui.RGB(0, 255, 0)
				return datagrid.New(w, cfg)
			})
			img, err := RenderToImage(w, s)
			Release(w)
			if err != nil {
				t.Fatal(err)
			}
			// Look only inside the columns, clear of the grid's own
			// rounded frame. A pixel row that is mostly line there must
			// be all line.
			x0, x1 := int(8*s), int((4*(width-1)-8)*s)
			lines := 0
			for y := range img.Bounds().Dy() {
				n := 0
				for x := x0; x < x1; x++ {
					if c := img.RGBAAt(x, y); c.R > 200 && c.G < 60 && c.B < 60 {
						n++
					}
				}
				if n < (x1-x0)/2 {
					continue
				}
				lines++
				if n != x1-x0 {
					t.Errorf("scale %v width %v: %d px missing from the line at y=%d",
						s, width, x1-x0-n, y)
				}
			}
			if lines == 0 {
				t.Fatalf("scale %v width %v: no lines found", s, width)
			}
		}
	}
}
