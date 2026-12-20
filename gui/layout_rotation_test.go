package gui

import "testing"

func TestRotationSwapQuarterTurn1(t *testing.T) {
	shape := &Shape{
		Width: 100, Height: 50,
		MinWidth: 80, MinHeight: 30,
		MaxWidth: 200, MaxHeight: 100,
		QuarterTurns: 1,
	}
	layout := &Layout{Shape: shape}
	layoutRotationSwap(layout, nil)

	if shape.Width != 50 || shape.Height != 100 {
		t.Errorf("W/H = %f/%f, want 50/100", shape.Width, shape.Height)
	}
	if shape.MinWidth != 30 || shape.MinHeight != 80 {
		t.Errorf("MinW/MinH = %f/%f, want 30/80",
			shape.MinWidth, shape.MinHeight)
	}
	if shape.MaxWidth != 100 || shape.MaxHeight != 200 {
		t.Errorf("MaxW/MaxH = %f/%f, want 100/200",
			shape.MaxWidth, shape.MaxHeight)
	}
}

func TestRotationSwapQuarterTurn3(t *testing.T) {
	shape := &Shape{
		Width: 100, Height: 50,
		QuarterTurns: 3,
	}
	layout := &Layout{Shape: shape}
	layoutRotationSwap(layout, nil)

	if shape.Width != 50 || shape.Height != 100 {
		t.Errorf("W/H = %f/%f, want 50/100", shape.Width, shape.Height)
	}
}

func TestRotationSwapQuarterTurn0NoOp(t *testing.T) {
	shape := &Shape{
		Width: 100, Height: 50,
		QuarterTurns: 0,
	}
	layout := &Layout{Shape: shape}
	layoutRotationSwap(layout, nil)

	if shape.Width != 100 || shape.Height != 50 {
		t.Errorf("W/H = %f/%f, want 100/50 (no swap)",
			shape.Width, shape.Height)
	}
}

func TestRotationSwapQuarterTurn2NoOp(t *testing.T) {
	shape := &Shape{
		Width: 100, Height: 50,
		QuarterTurns: 2,
	}
	layout := &Layout{Shape: shape}
	layoutRotationSwap(layout, nil)

	if shape.Width != 100 || shape.Height != 50 {
		t.Errorf("W/H = %f/%f, want 100/50 (no swap for turn=2)",
			shape.Width, shape.Height)
	}
}

// A tree that goes through the pass twice keeps its swap: a turned node is
// rigid after the first run, and a second swap would turn it back.
func TestRotationSwapRunsOncePerNode(t *testing.T) {
	shape := &Shape{Width: 100, Height: 50, QuarterTurns: 1}
	layout := &Layout{Shape: shape}
	layoutRotationSwap(layout, nil)
	layoutRotationSwap(layout, nil)

	if shape.Width != 50 || shape.Height != 100 {
		t.Errorf("W/H = %f/%f, want 50/100 (one swap)", shape.Width, shape.Height)
	}
	if !shape.rigid {
		t.Error("a swapped node must be rigid")
	}
}

func TestRotationSwapRecursive(t *testing.T) {
	child := &Shape{
		Width: 60, Height: 30,
		QuarterTurns: 1,
	}
	parent := &Shape{
		Width: 200, Height: 100,
		QuarterTurns: 0,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}
	layoutParents(layout, nil)
	layoutRotationSwap(layout, nil)

	// Child should be swapped.
	if child.Width != 30 || child.Height != 60 {
		t.Errorf("child W/H = %f/%f, want 30/60",
			child.Width, child.Height)
	}
	// Parent (turn=0) should not be swapped.
	if parent.Width == 100 && parent.Height == 200 {
		t.Error("parent should not be swapped for turn=0")
	}
}

func TestReaccumulateAncestorsFitWidth(t *testing.T) {
	child := &Shape{
		Width: 60, Height: 30,
		shapeType: shapeRectangle,
	}
	parent := &Shape{
		Width: 100, Height: 50,
		Axis:   axisLeftToRight,
		Sizing: FitFixed,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}
	layoutParents(layout, nil)

	// Change child width to trigger reaccumulation.
	child.Width = 80
	reaccumulateAncestors(layout.Children[0].Parent)

	if parent.Width != 80 {
		t.Errorf("parent Width = %f, want 80", parent.Width)
	}
}

func TestReaccumulateAncestorsStopsAtFixed(t *testing.T) {
	child := &Shape{Width: 60, Height: 30}
	parent := &Shape{
		Width: 100, Height: 50,
		Sizing: FixedFixed,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}
	layoutParents(layout, nil)

	child.Width = 80
	reaccumulateAncestors(layout.Children[0].Parent)

	// Fixed parent should not change.
	if parent.Width != 100 {
		t.Errorf("parent Width = %f, want 100 (Fixed)", parent.Width)
	}
}

func TestReaccumulateAncestorsStopsWhenNoChange(t *testing.T) {
	child := &Shape{Width: 60, Height: 30, shapeType: shapeRectangle}
	parent := &Shape{
		Width: 60, Height: 50,
		Axis:   axisLeftToRight,
		Sizing: FitFixed,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}
	layoutParents(layout, nil)

	// No actual change — parent already matches child.
	reaccumulateAncestors(layout.Children[0].Parent)

	if parent.Width != 60 {
		t.Errorf("parent Width = %f, want 60 (unchanged)", parent.Width)
	}
}

func TestRecomputeFitWidthLTR(t *testing.T) {
	c1 := &Shape{Width: 30, Height: 10, shapeType: shapeRectangle}
	c2 := &Shape{Width: 50, Height: 10, shapeType: shapeRectangle}
	parent := &Shape{
		Width: 0, Height: 50,
		Axis:    axisLeftToRight,
		Sizing:  FitFit,
		Spacing: 5,
	}
	layout := &Layout{
		Shape: parent,
		Children: []Layout{
			{Shape: c1},
			{Shape: c2},
		},
	}

	got := recomputeFitWidth(layout)
	// sum of children + spacing(1 gap) = 30 + 50 + 5 = 85
	want := float32(85)
	if !f32AreClose(got, want) {
		t.Errorf("recomputeFitWidth = %f, want %f", got, want)
	}
}

func TestRecomputeFitWidthTTB(t *testing.T) {
	c1 := &Shape{Width: 30, Height: 10, shapeType: shapeRectangle}
	c2 := &Shape{Width: 50, Height: 10, shapeType: shapeRectangle}
	parent := &Shape{
		Axis:   axisTopToBottom,
		Sizing: FitFit,
	}
	layout := &Layout{
		Shape: parent,
		Children: []Layout{
			{Shape: c1},
			{Shape: c2},
		},
	}

	got := recomputeFitWidth(layout)
	// max of children = 50
	if got != 50 {
		t.Errorf("recomputeFitWidth = %f, want 50", got)
	}
}

func TestRecomputeFitWidthClampsMinMax(t *testing.T) {
	child := &Shape{Width: 10, Height: 10, shapeType: shapeRectangle}
	parent := &Shape{
		Axis:     axisLeftToRight,
		Sizing:   FitFit,
		MinWidth: 50,
		MaxWidth: 80,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}

	got := recomputeFitWidth(layout)
	if got < 50 {
		t.Errorf("recomputeFitWidth = %f, want >= 50 (MinWidth)", got)
	}

	// Now test max clamp.
	child.Width = 200
	got = recomputeFitWidth(layout)
	if got > 80 {
		t.Errorf("recomputeFitWidth = %f, want <= 80 (MaxWidth)", got)
	}
}

func TestRecomputeFitHeightLTR(t *testing.T) {
	c1 := &Shape{Width: 30, Height: 10, shapeType: shapeRectangle}
	c2 := &Shape{Width: 50, Height: 25, shapeType: shapeRectangle}
	parent := &Shape{
		Axis:   axisLeftToRight,
		Sizing: FitFit,
	}
	layout := &Layout{
		Shape: parent,
		Children: []Layout{
			{Shape: c1},
			{Shape: c2},
		},
	}

	got := recomputeFitHeight(layout)
	// max of children = 25
	if got != 25 {
		t.Errorf("recomputeFitHeight = %f, want 25", got)
	}
}

func TestRecomputeFitHeightTTB(t *testing.T) {
	c1 := &Shape{Width: 30, Height: 10, shapeType: shapeRectangle}
	c2 := &Shape{Width: 50, Height: 25, shapeType: shapeRectangle}
	parent := &Shape{
		Axis:    axisTopToBottom,
		Sizing:  FitFit,
		Spacing: 5,
	}
	layout := &Layout{
		Shape: parent,
		Children: []Layout{
			{Shape: c1},
			{Shape: c2},
		},
	}

	got := recomputeFitHeight(layout)
	// sum + spacing = 10 + 25 + 5 = 40
	want := float32(40)
	if !f32AreClose(got, want) {
		t.Errorf("recomputeFitHeight = %f, want %f", got, want)
	}
}

func TestRecomputeFitHeightClampsMinMax(t *testing.T) {
	child := &Shape{Width: 10, Height: 5, shapeType: shapeRectangle}
	parent := &Shape{
		Axis:      axisTopToBottom,
		Sizing:    FitFit,
		MinHeight: 20,
		MaxHeight: 50,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}

	got := recomputeFitHeight(layout)
	if got < 20 {
		t.Errorf("recomputeFitHeight = %f, want >= 20 (MinHeight)", got)
	}

	child.Height = 200
	got = recomputeFitHeight(layout)
	if got > 50 {
		t.Errorf("recomputeFitHeight = %f, want <= 50 (MaxHeight)", got)
	}
}

func TestRecomputeFitWidthSkipsOverDraw(t *testing.T) {
	c1 := &Shape{Width: 30, Height: 10, shapeType: shapeRectangle}
	c2 := &Shape{Width: 50, Height: 10, shapeType: shapeRectangle,
		OverDraw: true}
	parent := &Shape{
		Axis:   axisLeftToRight,
		Sizing: FitFit,
	}
	layout := &Layout{
		Shape: parent,
		Children: []Layout{
			{Shape: c1},
			{Shape: c2},
		},
	}

	got := recomputeFitWidth(layout)
	// Only c1 contributes (c2 is OverDraw).
	if got != 30 {
		t.Errorf("recomputeFitWidth = %f, want 30 (skip OverDraw)", got)
	}
}

// TestRecomputeFitSkipsOutOfFlow guards the child set the rotation
// re-accumulation measures. recomputeFitWidth and recomputeFitHeight mirror
// layoutWidths and layoutHeights for a single Fit node, so they must drop
// the same children skipLayoutChild names — Float and shapeNone included,
// not just OverDraw. A Float child otherwise widens the re-fit parent after
// a rotation swap.
func TestRecomputeFitSkipsOutOfFlow(t *testing.T) {
	// fitBox builds a Fit row (LTR) or column (TTB) of one 40px in-flow
	// child plus one wide out-of-flow child.
	fitBox := func(axis Axis, extra *Shape) *Layout {
		return &Layout{
			Shape: &Shape{
				Axis:      axis,
				Sizing:    FitFit,
				Spacing:   10,
				shapeType: shapeRectangle,
			},
			Children: []Layout{
				{Shape: &Shape{Width: 40, Height: 20, shapeType: shapeRectangle}},
				{Shape: extra},
			},
		}
	}

	cases := []struct {
		name  string
		extra *Shape
	}{
		{"float", &Shape{Float: true, Width: 200, Height: 100, shapeType: shapeRectangle}},
		{"shapeNone", &Shape{Width: 200, Height: 100, shapeType: shapeNone}},
		{"overDraw", &Shape{OverDraw: true, Width: 200, Height: 100, shapeType: shapeRectangle}},
	}
	for _, tc := range cases {
		t.Run("width/"+tc.name, func(t *testing.T) {
			// One 40px child, no fence post for a single in-flow child.
			if got := recomputeFitWidth(fitBox(axisLeftToRight, tc.extra)); !f32AreClose(got, 40) {
				t.Errorf("recomputeFitWidth = %f, want 40", got)
			}
		})
		t.Run("height/"+tc.name, func(t *testing.T) {
			if got := recomputeFitHeight(fitBox(axisTopToBottom, tc.extra)); !f32AreClose(got, 20) {
				t.Errorf("recomputeFitHeight = %f, want 20", got)
			}
		})
	}
}

// rotationCacheTree runs the width and height passes and then the rotation
// swap, in pipeline order, so contentW/contentH hold what the fill passes
// cached from the un-swapped tree before layoutRotationSwap runs.
func rotationCacheTree(root *Layout) {
	var pools scratchPools
	pools.beginFillPass()
	layoutParents(root, nil)
	layoutRotationSwap(root, nil)
	layoutWidths(root)
	layoutFillWidths(root, &pools)
	layoutHeights(root)
	layoutFillHeights(root, &pools)
}

// A rotated child under a Fixed scrolling parent changes that parent's
// content extent without changing its size. The swap runs before the fill
// passes, so the caches they record already hold the turned sum, and the
// scroll clamp and the scrollbar thumb read it.
func TestRotationSwapRefreshesFixedParentContentCache(t *testing.T) {
	root := &Layout{
		Shape: &Shape{
			Axis: axisTopToBottom, Sizing: FixedFixed, Scrollable: true,
			Width: 200, Height: 50, shapeType: shapeRectangle,
		},
		Children: []Layout{{Shape: &Shape{
			Sizing: FixedFixed, Width: 80, Height: 20,
			QuarterTurns: 1, shapeType: shapeRectangle,
		}}},
	}
	rotationCacheTree(root)

	if got := contentHeight(root); !f32AreClose(got, 80) {
		t.Errorf("contentHeight = %f, want 80 (turned sum)", got)
	}
	if got := contentWidth(root); !f32AreClose(got, 20) {
		t.Errorf("contentWidth = %f, want 20 (turned sum)", got)
	}
}

// The Fit row and the Fixed row above a turned child take its turned size
// and cache the turned content sum. A stale Fit-row cache would offset
// HAlignCenter children by half the pre-swap difference.
func TestRotationSwapRefreshesFitAncestorContentCache(t *testing.T) {
	root := &Layout{
		Shape: &Shape{
			Axis: axisLeftToRight, Sizing: FixedFixed,
			Width: 300, Height: 100, shapeType: shapeRectangle,
		},
		Children: []Layout{{
			Shape: &Shape{
				Axis: axisLeftToRight, Sizing: FitFit, HAlign: HAlignCenter,
				shapeType: shapeRectangle,
			},
			Children: []Layout{{Shape: &Shape{
				Sizing: FixedFixed, Width: 80, Height: 20,
				QuarterTurns: 1, shapeType: shapeRectangle,
			}}},
		}},
	}
	rotationCacheTree(root)

	fit := &root.Children[0]
	if !f32AreClose(fit.Shape.Width, 20) {
		t.Fatalf("fit row Width = %f, want 20 (fit)", fit.Shape.Width)
	}
	if got := contentWidth(fit); !f32AreClose(got, 20) {
		t.Errorf("fit row contentWidth = %f, want 20", got)
	}
	if got := contentHeight(fit); !f32AreClose(got, 80) {
		t.Errorf("fit row contentHeight = %f, want 80", got)
	}
	if got := contentWidth(root); !f32AreClose(got, 20) {
		t.Errorf("root contentWidth = %f, want 20", got)
	}
}

// An axisNone container with no in-flow child keeps its size on re-fit,
// the same as the sizing pass (fitAxisNoneWidth / fitAxisNoneHeight change
// nothing when there is nothing to enclose). The re-fit used to answer 0.
func TestRecomputeFitAxisNoneNoInFlowChildKeepsSize(t *testing.T) {
	layout := &Layout{
		Shape: &Shape{Axis: axisNone, Sizing: FitFit, Width: 40, Height: 30},
		Children: []Layout{
			{Shape: &Shape{shapeType: shapeRectangle, Width: 10, Height: 10, Float: true}},
		},
	}
	nearF(t, "re-fit width", recomputeFitWidth(layout), 40, 0.01)
	nearF(t, "re-fit height", recomputeFitHeight(layout), 30, 0.01)
	// Truly childless encloses nothing either, so it keeps its size too.
	empty := &Layout{
		Shape: &Shape{Axis: axisNone, Sizing: FitFit, Width: 40, Height: 30},
	}
	nearF(t, "re-fit width empty", recomputeFitWidth(empty), 40, 0.01)
	nearF(t, "re-fit height empty", recomputeFitHeight(empty), 30, 0.01)
}
