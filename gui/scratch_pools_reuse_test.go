package gui

import "testing"

// A frame that holds the same large UI as the frame before it must reuse
// what that frame allocated. The pools once released everything past an
// absolute cap on each reset, so a large window rebuilt them every frame.
// Each test runs a "frame" past every cap and asserts it allocates nothing.

func TestResetViewPools_SteadyLargeFrameDoesNotAllocate(t *testing.T) {
	p := newScratchPools()
	frame := func() {
		p.resetViewPools()
		for range 20_000 {
			p.viewShapes.alloc(Shape{})
			p.buttonColors.alloc(shapeButtonColors{})
			p.viewEvents.alloc(eventHandlers{})
		}
		_ = p.takeLayoutChildren(layoutChildrenRetainMax + 1)
		_ = p.takeViews(viewArenaRetainMax + 1)
	}
	// The first frame allocates. The second settles the arena capacity.
	frame()
	frame()
	if n := testing.AllocsPerRun(5, frame); n != 0 {
		t.Fatalf("steady frame must not allocate, got %v allocs", n)
	}
}

func TestResetRenderPools_SteadyLargeFrameDoesNotAllocate(t *testing.T) {
	p := newScratchPools()
	frame := func() {
		p.resetRenderPools()
		for range 5_000 {
			p.renderTextStyles.alloc(TextStyle{})
		}
		_ = p.takeVColors(svgVColRetainMax + 1)
		_ = p.takeTextItems(textItemRetainMax + 1)
		_ = p.takeTextGlyphs(textGlyphRetainMax + 1)
		_ = p.takeTextGradientStops(textGradStopRetainMax + 1)
	}
	frame()
	frame()
	if n := testing.AllocsPerRun(5, frame); n != 0 {
		t.Fatalf("steady frame must not allocate, got %v allocs", n)
	}
}

func TestPutFloatingLayouts_SteadyLargeFrameDoesNotAllocate(t *testing.T) {
	p := newScratchPools()
	const floats = scratchFloatingLayoutsRetainMax + 1
	frame := func() {
		s := p.takeFloatingLayouts(0)
		for range floats {
			s = append(s, p.allocFloatingLayout(Layout{}))
			p.allocPlaceholderShape()
		}
		p.putFloatingLayouts(s)
	}
	frame()
	frame()
	if n := testing.AllocsPerRun(5, frame); n != 0 {
		t.Fatalf("steady frame must not allocate, got %v allocs", n)
	}
}

// The other half of the rule: one large frame must not hold its capacity
// after the window goes back to a small one.
func TestScratchPools_ReleaseAfterSpike(t *testing.T) {
	p := newScratchPools()
	for range 20_000 {
		p.viewShapes.alloc(Shape{})
	}
	_ = p.takeLayoutChildren(4 * layoutChildrenRetainMax)
	_ = p.takeTextItems(4 * textItemRetainMax)
	s := p.takeFloatingLayouts(0)
	for range 2 * scratchFloatingLayoutsRetainMax {
		s = append(s, p.allocFloatingLayout(Layout{}))
		p.allocPlaceholderShape()
	}
	p.putFloatingLayouts(s)

	// Two empty frames: the first reset still sees the spike as the last
	// frame's use, the second sees none.
	for range 2 {
		p.resetViewPools()
		p.resetRenderPools()
		p.putFloatingLayouts(p.takeFloatingLayouts(0))
	}

	if n := len(p.viewShapes.items); n != 0 {
		t.Errorf("viewShapes kept %d items", n)
	}
	if c := cap(p.layoutChildrenArena); c > layoutChildrenShrinkTo {
		t.Errorf("layoutChildrenArena kept cap %d", c)
	}
	if c := cap(p.textItemArena); c != 0 {
		t.Errorf("textItemArena kept cap %d", c)
	}
	if c := cap(p.floatingLayouts); c > scratchFloatingLayoutsShrinkTo {
		t.Errorf("floatingLayouts kept cap %d", c)
	}
	if n := len(p.floatingLayoutPool); n != 0 {
		t.Errorf("floatingLayoutPool kept %d items", n)
	}
	if n := len(p.placeholderShapePool); n != 0 {
		t.Errorf("placeholderShapePool kept %d items", n)
	}
}

// With a window, every wrap row's Shape comes from the frame pool. The
// no-window fallback must not make the pooled path put a Shape on the heap.
func TestLayoutWrapContainers_PooledRowsDoNotAllocate(t *testing.T) {
	w := &Window{scratch: newScratchPools()}
	const children = 40
	shapes := make([]Shape, children)
	kids := make([]Layout, children)
	rootShape := Shape{}
	root := Layout{Shape: &rootShape}
	frame := func() {
		w.scratch.resetViewPools()
		rootShape = Shape{
			shapeType: shapeRectangle, Axis: axisLeftToRight,
			Wrap: true, Sizing: FixedFit, Width: 100,
		}
		for i := range kids {
			shapes[i] = Shape{shapeType: shapeRectangle, Width: 40, Height: 10}
			kids[i] = Layout{Shape: &shapes[i]}
		}
		root.Children = kids
		layoutWrapContainers(&root, w)
	}
	frame()
	if len(root.Children) != children/2 {
		t.Fatalf("precondition: want %d rows, got %d",
			children/2, len(root.Children))
	}
	if n := testing.AllocsPerRun(10, frame); n != 0 {
		t.Fatalf("pooled wrap must not allocate, got %v allocs", n)
	}
}

// takeFloatingLayouts sizes the slice from the root's child count, and
// most children do not float. The slice must not look idle for that.
func TestPutFloatingLayouts_ManyChildrenFewFloatsDoesNotAllocate(t *testing.T) {
	p := newScratchPools()
	frame := func() {
		s := p.takeFloatingLayouts(scratchFloatingLayoutsRetainMax + 1)
		s = append(s, p.allocFloatingLayout(Layout{}))
		p.putFloatingLayouts(s)
	}
	frame()
	frame()
	if n := testing.AllocsPerRun(5, frame); n != 0 {
		t.Fatalf("steady frame must not allocate, got %v allocs", n)
	}
}
