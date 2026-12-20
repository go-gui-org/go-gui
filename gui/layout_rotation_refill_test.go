package gui

import "testing"

// Issue #1641: a rotation swap changes a node's size after both fill passes
// ran, so the Fill siblings and Fill descendants kept sizes dealt from the
// un-rotated tree. These tests use one oracle: the same tree built with the
// box already turned (a plain box of the swapped size) is laid out with the
// rotated size known from the start, and the rotated tree must agree with it
// on every id.

// refillBox is a fixed box with no padding or border.
func refillBox(id string, w, h float32) View {
	return Column(ContainerCfg{
		ID: id, Width: w, Height: h, Sizing: FixedFixed,
		Padding: NoPadding, SizeBorder: NoBorder,
	})
}

// refillTurned returns box w x h inside a RotatePanel when rotated is true,
// and the box already turned (h x w) when it is false. Both end up h wide
// and w tall in their parent.
func refillTurned(rotated bool, id string, w, h float32) View {
	if rotated {
		return RotatePanel(RotatePanelCfg{
			QuarterTurns: 1, Content: refillBox(id, w, h),
		})
	}
	return refillBox(id, h, w)
}

// refillFill is a Fill/Fill column with no padding or border.
func refillFill(id string) View {
	return Column(ContainerCfg{
		ID: id, Sizing: FillFill, Padding: NoPadding, SizeBorder: NoBorder,
	})
}

// refillSizes renders build(rotated) and returns the width and height of
// each effective id.
func refillSizes(t *testing.T, build func(rotated bool) View, ids []string, rotated bool) [][2]float32 {
	t.Helper()
	win := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	l := win.TestRender(func(*Window) View { return build(rotated) })
	out := make([][2]float32, len(ids))
	for i, id := range ids {
		eff := win.ResolveID(id)
		if len(eff) != 1 {
			t.Fatalf("id %q resolves to %v (rotated=%v)", id, eff, rotated)
		}
		n, ok := l.FindByID(eff[0])
		if !ok {
			t.Fatalf("id %q not found (rotated=%v)", id, rotated)
		}
		out[i] = [2]float32{n.Shape.Width, n.Shape.Height}
	}
	return out
}

// assertRefillMatchesTurned fails when the rotated tree differs from the
// tree that had the turned size from the start.
func assertRefillMatchesTurned(t *testing.T, build func(rotated bool) View, ids ...string) {
	t.Helper()
	want := refillSizes(t, build, ids, false)
	got := refillSizes(t, build, ids, true)
	for i, id := range ids {
		// nearF passes a NaN, so check for a finite size first.
		if !f32IsFinite(got[i][0]) || !f32IsFinite(got[i][1]) {
			t.Fatalf("%s size = %v, want finite", id, got[i])
		}
		nearF(t, id+" width", got[i][0], want[i][0], 0.01)
		nearF(t, id+" height", got[i][1], want[i][1], 0.01)
	}
}

// A Fill sibling of a rotated label takes the width the turn left over.
// Before the fix it kept the width dealt for the un-rotated 100 px label
// and left an 80 px strip empty.
func TestRotationRefillFillSiblingTakesRest(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 400, Height: 200,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "lbl", 100, 20),
				refillFill("fill"),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "fill")
	got := refillSizes(t, build, []string{"fill"}, true)
	nearF(t, "fill width", got[0][0], 380, 0.01)
}

// The repro of the issue: a Fit column grows to the rotated width, and a
// Fill column inside it must follow.
func TestRotationRefillFitColumnFillChild(t *testing.T) {
	build := func(rotated bool) View {
		return Column(ContainerCfg{
			ID: "outer", Sizing: FixedFixed, Width: 400, Height: 300,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{Column(ContainerCfg{
				ID: "fit", Sizing: FitFit, Padding: NoPadding,
				SizeBorder: NoBorder, Spacing: NoSpacing,
				Content: []View{
					refillTurned(rotated, "rot", 20, 100),
					Column(ContainerCfg{
						ID: "fc", Sizing: FillFixed, Height: 30,
						Padding: NoPadding, SizeBorder: NoBorder,
					}),
				},
			})},
		})
	}
	assertRefillMatchesTurned(t, build, "outer", "fit", "fc")
	got := refillSizes(t, build, []string{"fit", "fc"}, true)
	nearF(t, "fit width", got[0][0], 100, 0.01)
	nearF(t, "fc width", got[1][0], 100, 0.01)
}

// The ancestor between the rotation and the Fill child is each container
// kind: a Column (cross axis), a Row and a Canvas.
func TestRotationRefillContainerKinds(t *testing.T) {
	wrap := map[string]func(content []View) View{
		"column": func(c []View) View {
			return Column(ContainerCfg{ID: "box", Sizing: FixedFixed, Width: 300,
				Height: 200, Padding: NoPadding, SizeBorder: NoBorder,
				Spacing: NoSpacing, Content: c})
		},
		"row": func(c []View) View {
			return Row(ContainerCfg{ID: "box", Sizing: FixedFixed, Width: 300,
				Height: 200, Padding: NoPadding, SizeBorder: NoBorder,
				Spacing: NoSpacing, Content: c})
		},
		"canvas": func(c []View) View {
			return Canvas(ContainerCfg{ID: "box", Sizing: FixedFixed, Width: 300,
				Height: 200, Padding: NoPadding, SizeBorder: NoBorder, Content: c})
		},
		"grid": func(c []View) View {
			return Grid(GridCfg{
				ContainerCfg: ContainerCfg{ID: "box", Sizing: FixedFixed,
					Width: 300, Height: 200, Padding: PaddingNone,
					SizeBorder: NoBorder, Spacing: NoSpacing, Content: c},
				Columns: []GridTrack{TrackFit(), TrackFill()},
				// A Fit row would keep the stale height of a Fill cell: the
				// known limit, see refillSubtree.
				Rows: []GridTrack{TrackFixed(150)},
			})
		},
		"fit column": func(c []View) View {
			return Column(ContainerCfg{ID: "box", Sizing: FitFit,
				Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
				Content: c})
		},
		"canvas in canvas": func(c []View) View {
			return Canvas(ContainerCfg{ID: "outer", Sizing: FixedFixed,
				Width: 300, Height: 200, Content: []View{
					Canvas(ContainerCfg{ID: "box", Sizing: FillFill, Content: c})}})
		},
	}
	extra := map[string]func() View{
		"none":      func() View { return nil },
		"fit":       func() View { return refillBox("x", 30, 10) },
		"fill/fill": func() View { return refillFill("x") },
		"fixed/fill": func() View {
			return Column(ContainerCfg{ID: "x", Sizing: FixedFill, Width: 30, Padding: NoPadding, SizeBorder: NoBorder})
		},
		"fill/fixed": func() View {
			return Column(ContainerCfg{ID: "x", Sizing: FillFixed, Height: 30, Padding: NoPadding, SizeBorder: NoBorder})
		},
		"fit/fill": func() View {
			return Column(ContainerCfg{ID: "x", Sizing: FitFill, Padding: NoPadding, SizeBorder: NoBorder})
		},
		"nested row": func() View {
			return Row(ContainerCfg{ID: "x", Sizing: FillFill, Padding: NoPadding,
				SizeBorder: NoBorder, Spacing: NoSpacing,
				Content: []View{refillFill("y")}})
		},
	}
	for wn, w := range wrap {
		for en, e := range extra {
			t.Run(wn+"/"+en, func(t *testing.T) {
				build := func(rotated bool) View {
					content := []View{
						refillTurned(rotated, "rot", 20, 100),
						nil,
						refillFill("fill"),
					}
					if x := e(); x != nil {
						content = append(content, x)
					}
					return w(content)
				}
				ids := []string{"box", "fill"}
				if en != "none" {
					ids = append(ids, "x")
				}
				assertRefillMatchesTurned(t, build, ids...)
			})
		}
	}
}

// Two rotated siblings: the second still has its un-rotated size while the
// first turns, so a re-deal at the first turn would shrink the Fill child by
// the second's un-turned width (#1640 review).
func TestRotationRefillTwoRotatedSiblings(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 400, Height: 200,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "a", 100, 20),
				refillFill("f1"),
				refillTurned(rotated, "b", 150, 30),
				refillFill("f2"),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "f1", "f2")
	got := refillSizes(t, build, []string{"f1", "f2"}, true)
	nearF(t, "f1", got[0][0], 175, 0.01)
	nearF(t, "f2", got[1][0], 175, 0.01)
}

// A rotation inside a rotation: the inner refill runs in the un-rotated
// frame of the outer one.
func TestRotationRefillNestedRotation(t *testing.T) {
	build := func(rotated bool) View {
		inner := Row(ContainerCfg{
			ID: "inner", Sizing: FixedFixed, Width: 300, Height: 100,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "lbl", 100, 20),
				refillFill("fill"),
			},
		})
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 400, Height: 300,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				RotatePanel(RotatePanelCfg{QuarterTurns: 1, Content: inner}),
				refillFill("side"),
			},
		})
	}
	// The outer panel turns in both trees, so it stays in the oracle: only
	// the inner label differs.
	assertRefillMatchesTurned(t, build, "row", "inner", "fill", "side")
	got := refillSizes(t, build, []string{"inner", "fill", "side"}, true)
	nearF(t, "inner fill", got[1][0], 280, 0.01)
	// The outer panel is 100 wide and 300 tall after its turn.
	nearF(t, "side", got[2][0], 300, 0.01)
}

// A Fill child with wrapped text is narrower after the refill: the text
// wraps again and the Fit parent grows taller.
func TestRotationRefillRewrapsText(t *testing.T) {
	const words = "alpha beta gamma delta epsilon zeta eta theta iota kappa " +
		"lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega"
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFit, Width: 400,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				// 20 wide before the turn, 100 wide after it.
				refillTurned(rotated, "lbl", 20, 100),
				Column(ContainerCfg{
					ID: "txt", Sizing: FillFit, Padding: NoPadding,
					SizeBorder: NoBorder,
					Content: []View{Text(TextCfg{
						ID: "t", Text: words, Mode: TextModeWrap,
					})},
				}),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "txt", "t")
}

// A rotated node that is Fill keeps the size the swap gave it: the deal in
// its parent leaves it alone and does not go into it. Built by hand,
// because no factory makes a rotated Fill node.
func TestRotationRefillFreezesRotatedFill(t *testing.T) {
	win := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	root := &Layout{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisLeftToRight, Sizing: FixedFixed, Width: 400, Height: 100,
	}}
	rot := Layout{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisTopToBottom, Sizing: FillFixed, Width: 50, Height: 40,
		QuarterTurns: 1,
	}}
	rot.Children = []Layout{{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisTopToBottom, Sizing: FillFill, Width: 50, Height: 40,
	}}}
	side := Layout{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisTopToBottom, Sizing: FillFixed, Width: 100, Height: 40,
	}}
	root.Children = []Layout{rot, side}
	layoutParents(root, nil)

	layoutSizes(root, win)

	r, s := &root.Children[0], &root.Children[1]
	nearF(t, "rot width", r.Shape.Width, 40, 0.01)
	nearF(t, "rot height", r.Shape.Height, 50, 0.01)
	nearF(t, "rot child width", r.Children[0].Shape.Width, 50, 0.01)
	nearF(t, "side width", s.Shape.Width, 360, 0.01)
}

// Sizing a frame that holds a rotation allocates nothing once the scratch
// buffers are warm.
func TestRotationRefillAllocatesNothing(t *testing.T) {
	win := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	root := &Layout{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisLeftToRight, Sizing: FixedFixed, Width: 400, Height: 100,
	}}
	rot := Layout{Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisTopToBottom, Sizing: FixedFixed, Width: 100, Height: 20,
		QuarterTurns: 1,
	}}
	root.Children = []Layout{rot, {Shape: &Shape{
		shapeType: shapeRectangle, Axis: axisTopToBottom, Sizing: FillFixed, Width: 100, Height: 40,
	}}}
	layoutParents(root, nil)
	// A swapped node stays swapped, so put the sizes back before each run.
	reset := func() {
		r, s := root.Children[0].Shape, root.Children[1].Shape
		r.Width, r.Height, r.rigid = 100, 20, false
		s.Width, s.Height = 100, 40
	}
	reset()
	layoutSizes(root, win) // warm the pools
	allocs := testing.AllocsPerRun(50, func() {
		reset()
		layoutSizes(root, win)
	})
	if allocs != 0 {
		t.Errorf("allocs = %v, want 0", allocs)
	}
}

// A turned Fit cell wider than its track keeps the width the swap gave it. The
// grid does not shrink it to the track on the re-deal: its children were sized
// in the un-rotated frame (#1641).
func TestGridRotationRefillKeepsTurnedCell(t *testing.T) {
	cell := RotatePanel(RotatePanelCfg{
		QuarterTurns: 1,
		Content: Column(ContainerCfg{
			ID: "a", Width: 20, Height: 100, Sizing: FixedFixed,
			Padding: PaddingNone, SizeBorder: NoBorder,
		}),
	})
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 200},
		[]GridTrack{TrackFixed(40)}, nil, cell)))
	g, _ := l.FindByID("g")
	nearF(t, "cell width", g.Children[0].Shape.Width, 100, 0.01)
	nearF(t, "cell height", g.Children[0].Shape.Height, 20, 0.01)
}

// With a text measurer, the re-wrap after a re-deal leaves the text block
// shaped at the width the text finally has, in the frame of the turn and in
// the next one. The first wrap ran at the stale width.
func TestRotationRefillTextBlockKeepsFinalWidth(t *testing.T) {
	win := newBlockTestWindow(t)
	build := func(*Window) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 400, Height: 200,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				// 100 wide before the turn, 20 after it.
				refillTurned(true, "lbl", 100, 20),
				Column(ContainerCfg{
					ID: "col", Sizing: FillFit, Padding: NoPadding,
					SizeBorder: NoBorder,
					Content: []View{Text(TextCfg{
						ID: "t", Mode: TextModeWrap,
						Text: "alpha beta gamma delta epsilon zeta eta theta " +
							"iota kappa lambda mu nu xi omicron pi rho sigma",
					})},
				}),
			},
		})
	}
	for frame := 1; frame <= 2; frame++ {
		l := win.TestRender(build)
		n, ok := l.FindByID(win.ResolveID("t")[0])
		if !ok {
			t.Fatalf("frame %d: text not found", frame)
		}
		sh := n.Shape
		nearF(t, "text width", sh.Width, 380, 0.01)
		blk := sh.TC.block
		if blk == nil {
			t.Fatalf("frame %d: no text block", frame)
		}
		if want := plainTextLayoutWidthArg(sh, sh.TC, textStyleOrDefault(sh)); blk.widthArg != want {
			t.Errorf("frame %d: block shaped at %v, want the final %v",
				frame, blk.widthArg, want)
		}
	}
}

const refillWords = "word word word word word word word word word word word word " +
	"word word word word word word word word word word word word word word word " +
	"word word word word word word word word word word word word word word word"

// A re-wrap that grows the refill root's height gives that growth to the
// ancestors too, not only to the root. Here the root is a row whose height
// is already current from the swap walk when the text grows.
func TestRotationRefillTextGrowthReachesAncestors(t *testing.T) {
	build := func(rotated bool) View {
		return Column(ContainerCfg{
			ID: "col", Sizing: FitFit, Clip: true, Padding: NoPadding,
			SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				Row(ContainerCfg{
					ID: "row", Sizing: FixedFit, Width: 400, Padding: NoPadding,
					SizeBorder: NoBorder, Spacing: NoSpacing,
					Content: []View{
						refillTurned(rotated, "lbl", 20, 100),
						refillBox("s", 20, 100),
						Column(ContainerCfg{
							ID: "txt", Sizing: FillFit, Padding: NoPadding,
							SizeBorder: NoBorder,
							Content: []View{Text(TextCfg{
								ID: "t", Text: refillWords, Mode: TextModeWrap,
							})},
						}),
					},
				}),
				refillBox("foot", 50, 10),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "col", "row", "txt", "foot")
}

// A wrapped text with a Fixed height keeps its one-line height when the
// re-deal narrows it.
func TestRotationRefillKeepsFixedTextHeight(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 400, Height: 200,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "lbl", 20, 100),
				Text(TextCfg{
					ID: "t", Text: refillWords, Mode: TextModeWrap,
					Sizing: FillFixed,
				}),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "t")
	// Parity alone passes when both trees lose the clamp, so check the
	// one line itself.
	win := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	l := win.TestRender(func(*Window) View { return build(true) })
	n, ok := l.FindByID(win.ResolveID("t")[0])
	if !ok {
		t.Fatal("text not found")
	}
	if !f32IsFinite(n.Shape.Height) {
		t.Fatalf("text height = %v, want finite", n.Shape.Height)
	}
	nearF(t, "text height", n.Shape.Height,
		fallbackLineHeight(textStyleOrDefault(n.Shape)), 0.01)
}
