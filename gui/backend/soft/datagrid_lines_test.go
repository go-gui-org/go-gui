//go:build !wasm

package soft

import (
	"slices"
	"strconv"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/gpu"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// Data grid cells overlap side by side, so each inner column line is drawn
// twice and must land on the same device pixels. Rows only touch: their two
// borders must stay together, with no gap between them (#1434).
func TestDataGridLines(t *testing.T) {
	line := gui.RGB(255, 0, 0)
	cols := make([]datagrid.GridColumnCfg, 6)
	for i, width := range []float32{63.3, 81, 57.6, 44.4, 70.7, 52} {
		id := strconv.Itoa(i)
		cols[i] = datagrid.GridColumnCfg{ID: id, Title: id,
			Width: gui.Some(width)}
	}
	rows := make([]datagrid.GridRow, 8)
	for i := range rows {
		rows[i] = datagrid.GridRow{ID: strconv.Itoa(i)}
	}
	variants := []struct {
		name string
		set  func(*datagrid.DataGridCfg)
	}{
		{"plain", func(*datagrid.DataGridCfg) {}},
		{"frozen header and filter row", func(c *datagrid.DataGridCfg) {
			c.FreezeHeader, c.ShowFilterRow = new(true), true
		}},
		{"pinned columns", func(c *datagrid.DataGridCfg) {
			c.Columns = slices.Clone(c.Columns)
			c.Columns[0].Pin = datagrid.GridColumnPinLeft
			c.Columns[len(c.Columns)-1].Pin = datagrid.GridColumnPinRight
			c.Width, c.Sizing = 300, gui.FixedFit
		}},
	}
	for i, s := range []float32{1.25, 1.3, 1.5, 2.6, 1.25, 1.3, 1.5, 2.6, 1.25, 1.3, 1.5, 2.6} {
		v := variants[i/4]
		w := newBackendTestWindow(t, gui.WindowCfg{Width: 500, Height: 400, State: new(int)})
		w.SetView(func(w *gui.Window) gui.View {
			cfg := datagrid.DataGridCfg{ID: "g", SizeBorder: gui.BorderPx(1),
				Columns: cols, Rows: rows}
			cfg.ColorsRow.Border = line
			v.set(&cfg)
			return datagrid.New(w, cfg)
		})
		img, err := RenderToImage(w, s)
		Release(w)
		if err != nil {
			t.Fatal(err)
		}
		isLine := func(x, y int) bool {
			c := img.RGBAAt(x, y)
			return c.R > 200 && c.G < 60 && c.B < 60
		}
		// runs returns the start and length of each run of line color.
		runs := func(n int, at func(int) bool) (out [][2]int) {
			start := -1
			for i := range n + 1 {
				switch on := i < n && at(i); {
				case on && start < 0:
					start = i
				case !on && start >= 0:
					out = append(out, [2]int{start, i - start})
					start = -1
				}
			}
			return out
		}
		want := int(gpu.SnapThickness(1, s))
		b := img.Bounds()

		// Inner column lines: a pixel row through a data row crosses
		// every one. The first and last runs touch the grid frame.
		checked, uneven := 0, map[int]int{}
		for y := range b.Dy() {
			r := runs(b.Dx(), func(x int) bool { return isLine(x, y) })
			if len(r) < 4 {
				continue
			}
			for _, run := range r[1 : len(r)-1] {
				checked++
				if run[1] >= 10 {
					continue // part of a row line, seen along its length
				}
				if run[1] != want {
					uneven[run[1]]++
				}
			}
		}
		if checked == 0 || len(uneven) > 0 {
			t.Errorf("%s, scale %v: %d column lines checked, want %d px, got %v",
				v.name, s, checked, want, uneven)
		}

		// Row lines: no narrow gap between the two borders of two rows.
		for _, x := range []int{int(40 * s), int(100 * s), int(200 * s)} {
			r := runs(b.Dy(), func(y int) bool { return isLine(x, y) })
			for i := 1; i < len(r); i++ {
				if gap := r[i][0] - r[i-1][0] - r[i-1][1]; gap < 8 {
					t.Errorf("%s, scale %v x=%d: %d px gap in a row line at y=%d",
						v.name, s, x, gap, r[i-1][0])
				}
			}
		}
	}
}
