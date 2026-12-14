//go:build !wasm

package soft

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/gpu"
)

// Every line of a full-grid table has the same device thickness at a
// fractional scale. Neighbour cells overlap by their border, and edge
// rounding placed the two copies of a line on different pixels (#1434).
func TestTableGridLinesOneThickness(t *testing.T) {
	line := gui.RGB(255, 0, 0)
	for _, s := range []float32{1.25, 1.3, 1.5, 2.6} {
		w := newBackendTestWindow(t, gui.WindowCfg{Width: 500, Height: 400, State: new(int)})
		w.SetView(func(w *gui.Window) gui.View {
			var data [][]string
			for range 8 {
				data = append(data, []string{"a", "bbbbbb", "ccc", "d", "eeeeeeeee"})
			}
			cfg := gui.TableCfgFromData(data)
			cfg.ID = "t"
			cfg.BorderStyle = gui.TableBorderAll
			cfg.SizeBorder = 1
			cfg.Colors.Border = line
			return w.Table(cfg)
		})
		img, err := RenderToImage(w, s)
		Release(w)
		if err != nil {
			t.Fatal(err)
		}
		want := int(gpu.SnapThickness(1, s))
		b := img.Bounds()
		// Run lengths of the line color along every pixel column, then
		// every pixel row. A long run is a line seen along its length.
		for axis, size := range [][2]int{{b.Dx(), b.Dy()}, {b.Dy(), b.Dx()}} {
			bad := map[int]int{}
			found := 0
			for i := range size[0] {
				run := 0
				for j := range size[1] {
					x, y := i, j
					if axis == 1 {
						x, y = j, i
					}
					if c := img.RGBAAt(x, y); c.R > 200 && c.G < 60 && c.B < 60 {
						run++
						continue
					}
					if run > 0 && run < 10 {
						found++
						if run != want {
							bad[run]++
						}
					}
					run = 0
				}
			}
			if found == 0 || len(bad) > 0 {
				t.Errorf("scale %v axis %d: %d lines seen, want %d px, got others %v",
					s, axis, found, want, bad)
			}
		}
	}
}

// A frozen header and the body only touch, so their two borders must stay
// together: the rule must not open a gap between them (#1434).
func TestTableFrozenHeaderNoGap(t *testing.T) {
	line := gui.RGB(255, 0, 0)
	// The header height decides where the boundary rounds, so try several
	// paddings and scales.
	for _, pad := range []float32{2, 2.3, 2.6, 3.1, 3.5} {
		for _, s := range []float32{1.25, 1.3, 1.5, 1.75, 2.6} {
			w := newBackendTestWindow(t, gui.WindowCfg{Width: 400, Height: 300, State: new(int)})
			w.SetView(func(w *gui.Window) gui.View {
				data := [][]string{{"a", "b"}, {"c", "d"}, {"e", "f"}}
				cfg := gui.TableCfgFromData(data)
				cfg.ID = "t"
				cfg.BorderStyle = gui.TableBorderAll
				cfg.SizeBorder = 1
				cfg.CellPadding = gui.NewPadding(pad, 5, pad, 5)
				cfg.Colors.Border = line
				cfg.FreezeHeader = true
				return w.Table(cfg)
			})
			img, err := RenderToImage(w, s)
			Release(w)
			if err != nil {
				t.Fatal(err)
			}
			x, last := int(2*s)+3, -100
			for y := range img.Bounds().Dy() {
				if c := img.RGBAAt(x, y); c.R > 200 && c.G < 60 && c.B < 60 {
					if gap := y - last - 1; gap > 0 && gap < 8 {
						t.Errorf("pad %v scale %v: %d px gap above y=%d", pad, s, gap, y)
					}
					last = y
				}
			}
			if last < 0 {
				t.Fatalf("pad %v scale %v: no line at x=%d", pad, s, x)
			}
		}
	}
}
