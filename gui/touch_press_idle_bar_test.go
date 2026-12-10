package gui

import (
	"fmt"
	"testing"
)

// idleBarPage runs the frame pipeline over a page "page" that scrolls
// sideways, with drag to scroll when dragScroll is set. At its start is
// a row "tools" that scrolls sideways but whose content fits, like a
// DataGrid toolbar line: its bar has nothing to scroll. The row's button
// "btn" fills the row's height, so the bar lies over its bottom edge.
func idleBarPage(t *testing.T, dragScroll bool, clicks *int) *Window {
	t.Helper()
	w := NewWindow(WindowCfg{State: new(int), Width: 300, Height: 400})
	w.viewGenerator = func(*Window) View {
		content := []View{Row(ContainerCfg{
			ID: "tools", Scrollable: true, ScrollMode: ScrollHorizontalOnly,
			Sizing: FixedFixed, Width: 200, Height: 40,
			Padding: NoPadding, SizeBorder: NoBorder,
			Content: []View{Button(ButtonCfg{
				ID: "btn", Label: "btn", Sizing: FixedFixed, Width: 80, Height: 40,
				OnClick: func(ctx EventCtx) { *clicks++; ctx.Consume() },
			})},
		})}
		for i := range 5 {
			content = append(content, Column(ContainerCfg{
				ID: fmt.Sprintf("wide%d", i), Sizing: FixedFixed, Width: 200, Height: 300,
			}))
		}
		return Row(ContainerCfg{
			ID: "page", Scrollable: true, ScrollMode: ScrollHorizontalOnly,
			DragScroll: dragScroll, Sizing: FillFill, Content: content,
		})
	}
	w.markLayoutRefresh(refreshTest)
	w.FrameFn()
	w.viewState.gesture.nowFn = fixedClock(0)
	return w
}

// A sideways swipe that starts on a button in a row with nothing to
// scroll scrolls the page around it, from the button's bottom edge as
// from its middle. On the edge the row's idle bar was noted as the
// press's bar: a pan along it sent the press, the bar declined it, and
// the button under it was clicked instead of the page scrolling. With
// drag to scroll the bar kept the pan from claiming the press (#1451).
func TestTouchSwipeOverIdleBarScrollsPage(t *testing.T) {
	for _, dragScroll := range []bool{false, true} {
		for _, edge := range []bool{false, true} {
			t.Run(fmt.Sprintf("dragScroll=%v edge=%v", dragScroll, edge), func(t *testing.T) {
				clicks := 0
				w := idleBarPage(t, dragScroll, &clicks)
				x, y := rowCenter(t, w, "btn")
				if edge {
					bar := barOf(t, w, ScopeID("page", "tools"), ScrollbarHorizontal)
					if !scrollbarIdle(bar) {
						t.Fatal("the row's bar has something to scroll")
					}
					y = bar.Shape.Y + bar.Shape.Height/2
				}
				touchAt(w, EventTouchesBegan, 0, x, y)
				for i, dx := range []float32{-12, -30, -60} {
					touchAt(w, EventTouchesMoved, int64(i+1)*16_000_000, x+dx, y)
				}
				touchAt(w, EventTouchesEnded, 300_000_000, x-60, y)
				if clicks != 0 {
					t.Errorf("button clicked %d times by a sideways swipe", clicks)
				}
				if v, _ := w.scrollX().Get("page"); v >= 0 {
					t.Errorf("page offset = %v, want it scrolled", v)
				}
			})
		}
	}
}

// A hook bar keeps its settings on its shape, as a stock bar does, so
// the touch scan counts its travel with the MinThumbSize the press
// handlers use. Here the minimum thumb fills the 40 px track, so the
// thumb cannot move though the content is ten times wider. With 0 for
// the minimum the scan found 36 px of travel and held the press for a
// bar that then declined it.
func TestScrollbarIdleUsesHookMinThumb(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{
			ID: "row", Scrollable: true, ScrollMode: ScrollHorizontalOnly,
			Width: 40, Height: 40, Sizing: FixedFixed,
			Padding: NoPadding, SizeBorder: NoBorder,
			ScrollbarCfgX: &ScrollbarCfg{
				ID: "bar", MinThumbSize: 40,
				Thumb: func(ScrollbarState) View {
					return Column(ContainerCfg{Sizing: FillFill, Padding: NoPadding, SizeBorder: NoBorder})
				},
			},
			Content: []View{Rectangle(RectangleCfg{Width: 400, Height: 20, Sizing: FixedFixed})},
		})
	})
	w.TestRender(nil)
	bar := lookFind(t, w, "row:bar")
	if scrollbarHasTravel(ScrollbarHorizontal, 40, bar) {
		t.Fatal("setup: the bar has travel with its minimum thumb")
	}
	if !scrollbarIdle(bar) {
		t.Fatal("scrollbarIdle sees travel the press handlers do not")
	}
}
