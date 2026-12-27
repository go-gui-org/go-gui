package gui

import (
	"fmt"
	"strings"
	"testing"
)

// openSelectList focuses the select or combobox id, opens its list and
// returns the laid-out dropdown.
func openSelectList(t *testing.T, w *Window, id string) *Layout {
	t.Helper()
	if err := w.TestClick(id); err != nil {
		t.Fatal(err)
	}
	dd, ok := w.TestRender(nil).findByID(ScopeID(id, "dropdown"))
	if !ok || len(dd.Children) == 0 {
		t.Fatal("no dropdown")
	}
	return dd
}

// TestDropdownRowsStopBeforeScrollbar checks that a theme with no padding
// still leaves room for the scrollbar: rows wider than the field must not
// run under it, also with a wider bar and in a right-to-left layout.
func TestDropdownRowsStopBeforeScrollbar(t *testing.T) {
	items := make([]string, 40)
	for i := range items {
		items[i] = fmt.Sprintf("%02d %s", i, strings.Repeat("long text ", 12))
	}
	views := map[string]func() View{
		"select":   func() View { return Select(SelectCfg{ID: "x", Items: items}) },
		"combobox": func() View { return Combobox(ComboboxCfg{ID: "x", Items: items}) },
	}
	for name, view := range views {
		for _, bar := range []float32{7, 20} {
			for _, dir := range []TextDirection{TextDirLTR, TextDirRTL} {
				t.Run(fmt.Sprintf("%s bar %v dir %v", name, bar, dir), func(t *testing.T) {
					w := NewTestWindow(t, WindowCfg{Width: 500, Height: 500})
					w.SetTheme(ThemeDark.WithChanges(func(c *ThemeCfg) {
						c.Padding = PaddingNone
						c.Input.Padding = PaddingNone
						c.SizeScrollbar = bar
					}))
					w.TestRender(func(*Window) View {
						return Column(ContainerCfg{
							Sizing: FillFill, TextDir: dir, Content: []View{view()},
						})
					})
					dd := openSelectList(t, w, "x")
					s, row := dd.Shape, dd.Children[0].Shape
					free := s.X + s.Width - (row.X + row.Width)
					if dir == TextDirRTL {
						free = row.X - s.X
					}
					gap := w.Theme().ScrollbarStyle.GapEdge
					if free < bar+gap {
						t.Errorf("%v px beside the rows, the bar needs %v", free, bar+gap)
					}
				})
			}
		}
	}
}

// TestSelectFirstScrollInThemedSubtree checks type-ahead on a closed
// select. Its list is not laid out yet, so the scroll is an estimate. The
// estimate must use the sizes of the subtree's theme, or the match opens
// outside the visible part of the list.
func TestSelectFirstScrollInThemedSubtree(t *testing.T) {
	const match = 20
	items := make([]string, 40)
	for i := range items {
		items[i] = fmt.Sprintf("a%02d", i)
	}
	items[match] = "zebra"
	for name, change := range map[string]func(*ThemeCfg){
		"same":         func(*ThemeCfg) {},
		"wide padding": func(c *ThemeCfg) { c.Padding = PadAll(60) },
		"no padding":   func(c *ThemeCfg) { c.Padding = PaddingNone },
		"thick border": func(c *ThemeCfg) { c.SizeBorder = 4 },
	} {
		t.Run(name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{Width: 500, Height: 600})
			w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 20}
			sub := ThemeDark.WithChanges(change)
			w.TestRender(func(*Window) View {
				return Themed(sub, func(*Window) View {
					return Select(SelectCfg{ID: "x", Items: items})
				})
			})
			w.SetFocus("x")
			w.EventFn(&Event{Type: EventChar, CharCode: 'z'})
			dd, ok := w.TestRender(nil).findByID(ScopeID("x", "dropdown"))
			if !ok || len(dd.Children) <= match {
				t.Fatal("the key did not open the list")
			}
			s, row := dd.Shape, dd.Children[match].Shape
			top := s.Y + s.SizeBorder + s.Padding.Top
			bottom := s.Y + s.Height - s.SizeBorder - s.Padding.Bottom
			if row.Y < top-0.5 || row.Y+row.Height > bottom+0.5 {
				t.Errorf("match at %v..%v, visible %v..%v",
					row.Y, row.Y+row.Height, top, bottom)
			}
		})
	}
}
