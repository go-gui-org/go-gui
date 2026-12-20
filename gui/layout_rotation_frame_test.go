package gui

import "testing"

// Issue #1643: the re-deal after a rotation swap left three gaps. These
// tests use the oracle of layout_rotation_refill_test.go: the rotated tree
// must match the same tree built with the box already turned. Each one fails
// when a rotated frame is sized after its parent frame instead of before it.

// A row with Overflow hides the children that do not fit. A turned label
// that gets wider than its box must push the next item out, as the
// pre-turned tree does.
func TestRotationFrameOverflowRowSeesTurnedWidth(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFixed, Width: 150, Height: 40,
			Overflow: true, Padding: NoPadding, SizeBorder: NoBorder,
			Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "lbl", 20, 100),
				refillBox("b", 60, 20),
				refillBox("trig", 30, 20),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "b", "trig")
}

// A Wrap row breaks its rows with the turned width of its children.
func TestRotationFrameWrapRowSeesTurnedWidth(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "row", Sizing: FixedFit, Width: 150, Wrap: true,
			Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				refillTurned(rotated, "lbl", 20, 100),
				refillBox("b", 60, 20),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "row", "b")
}

// A Fit column shrinks when its widest child is turned narrower. Its Fill
// child must not keep the old width and hold the column open.
func TestRotationFrameFitColumnShrinks(t *testing.T) {
	build := func(rotated bool) View {
		return Column(ContainerCfg{
			ID: "col", Sizing: FitFit, Padding: NoPadding,
			SizeBorder: NoBorder, Spacing: NoSpacing,
			Content: []View{
				// 100 wide before the turn, 20 wide after it.
				refillTurned(rotated, "lbl", 100, 20),
				Column(ContainerCfg{
					ID: "fill", Sizing: FillFit, Padding: NoPadding,
					SizeBorder: NoBorder,
				}),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "col", "fill")
}

// A Fit grid track shrinks the same way. A Fill cell of the track must not
// hold it at the width it had before the turn.
func TestRotationFrameFitGridTrackShrinks(t *testing.T) {
	build := func(rotated bool) View {
		// gridCfg names the grid "g".
		return Grid(gridCfg(
			ContainerCfg{Sizing: FitFit},
			[]GridTrack{TrackFit()}, nil,
			refillTurned(rotated, "lbl", 100, 20),
			Column(ContainerCfg{
				ID: "fill", Sizing: FillFit, Padding: NoPadding,
				SizeBorder: NoBorder,
			}),
		))
	}
	assertRefillMatchesTurned(t, build, "g", "fill")
}

// Text that wraps taller beside a turned label makes the row taller. A Fill
// column that sits beside that row in a Fit parent must take the new
// height.
func TestRotationFrameFillSiblingOfTallerRow(t *testing.T) {
	build := func(rotated bool) View {
		return Row(ContainerCfg{
			ID: "outer", Sizing: FitFit, Padding: NoPadding,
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
				Column(ContainerCfg{
					ID: "side", Sizing: FixedFill, Width: 10,
					Padding: NoPadding, SizeBorder: NoBorder,
				}),
			},
		})
	}
	assertRefillMatchesTurned(t, build, "outer", "row", "txt", "side")
}
