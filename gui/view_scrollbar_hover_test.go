package gui

import "testing"

// hoverBarRow is a 200x40 row that scrolls sideways, with a hover-only
// bar. Its n boxes are 30 px wide, so up to 6 fit in the row; box
// builds one, nil a plain 30x20 rectangle. With hook set, the thumb is
// a hook view.
func hoverBarRow(n int, hook bool, box func() View) func(*Window) View {
	if box == nil {
		box = func() View {
			return Rectangle(RectangleCfg{Width: 30, Height: 20, Sizing: FixedFixed})
		}
	}
	return func(*Window) View {
		content := make([]View, n)
		for i := range content {
			content[i] = box()
		}
		bar := &ScrollbarCfg{ID: "bar", Overflow: ScrollbarOnHover, ColorThumb: RGB(255, 0, 0)}
		if hook {
			bar.Thumb = func(ScrollbarState) View {
				return Column(ContainerCfg{Sizing: FillFill, Padding: NoPadding, SizeBorder: NoBorder})
			}
		}
		return Row(ContainerCfg{
			ID:            "row",
			Width:         200,
			Height:        40,
			Sizing:        FixedFixed,
			Scrollable:    true,
			ScrollMode:    ScrollHorizontalOnly,
			ScrollbarCfgX: bar,
			Padding:       NoPadding,
			SizeBorder:    NoBorder,
			Spacing:       NoSpacing,
			Content:       content,
		})
	}
}

// A hover-only bar shows its thumb under the pointer only when there is
// something to scroll. With nothing to scroll the thumb filled the
// track and covered the content: the DataGrid toolbar, pager and CRUD
// bar showed a bar across their controls (#1451).
func TestScrollbarOnHoverNeedsOverflow(t *testing.T) {
	for _, c := range []struct {
		name string
		n    int
		hook bool
		want bool
	}{
		{"fits", 3, false, false},
		{"overflows", 12, false, true},
		{"hook fits", 3, true, false},
		{"hook overflows", 12, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(hoverBarRow(c.n, c.hook, nil))
			w.TestRender(nil)
			bar := lookFind(t, w, "row:bar").Shape
			w.EventFn(&Event{Type: EventMouseMove,
				MouseX: bar.X + bar.Width/2, MouseY: bar.Y + bar.Height/2})
			w.TestRender(nil)
			w.TestRender(nil)
			thumb := lookFind(t, w, "row:bar").Children[0].Shape
			shown := thumb.Color == RGB(255, 0, 0)
			if c.hook {
				shown = thumb.shapeType != shapeNone
			}
			if shown != c.want {
				t.Fatalf("thumb shown = %v under the pointer, want %v", shown, c.want)
			}
		})
	}
}

// A bar with nothing to scroll takes no press: a click on it reaches the
// box under it. A bar that can scroll keeps the press. Each box fills
// the row's height, so the bar lies over its bottom edge (#1451).
func TestScrollbarNoTravelPassesPress(t *testing.T) {
	for _, c := range []struct {
		name string
		n    int
		hook bool
		want int
	}{
		{"fits", 3, false, 1},
		{"overflows", 12, false, 0},
		{"hook fits", 3, true, 1},
		{"hook overflows", 12, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			clicks := 0
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(hoverBarRow(c.n, c.hook, func() View {
				return Column(ContainerCfg{
					Width: 30, Height: 40, Sizing: FixedFixed,
					OnClick: func(ctx EventCtx) { clicks++; ctx.Consume() },
				})
			}))
			w.TestRender(nil)
			bar := lookFind(t, w, "row:bar").Shape
			// The first box, at the bar's start: under the thumb when
			// the bar can scroll.
			x, y := bar.X+5, bar.Y+bar.Height/2
			w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
			w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
			w.TestRender(nil)
			if clicks != c.want {
				t.Fatalf("box got %d clicks through the bar, want %d", clicks, c.want)
			}
		})
	}
}
