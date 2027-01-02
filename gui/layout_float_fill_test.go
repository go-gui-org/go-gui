package gui

import "testing"

func TestFloatFillFillInStackCoversViewportAndCentersChild(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Rectangle(RectangleCfg{
					Sizing: FillFill,
					Color:  RGB(30, 30, 30),
				}),
				Column(ContainerCfg{
					ID:         "modal_backdrop",
					Float:      true,
					Sizing:     FillFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					HAlign:     HAlignCenter,
					VAlign:     VAlignMiddle,
					Color:      RGBA(0, 0, 0, 128),
					Content: []View{
						Rectangle(RectangleCfg{
							ID:     "modal_card",
							Width:  300,
							Height: 200,
							Sizing: FixedFixed,
							Color:  White,
						}),
					},
				}),
			},
		})
	})

	backdrop, _ := w.layout.FindByID("modal_backdrop")
	if backdrop == nil || backdrop.Shape == nil {
		t.Fatal("modal_backdrop not found")
	}
	if backdrop.Shape.Width != 800 || backdrop.Shape.Height != 600 {
		t.Fatalf("backdrop size = %.1fx%.1f, want 800x600",
			backdrop.Shape.Width, backdrop.Shape.Height)
	}
	if backdrop.Shape.X != 0 || backdrop.Shape.Y != 0 {
		t.Fatalf("backdrop pos = (%.1f, %.1f), want (0, 0)",
			backdrop.Shape.X, backdrop.Shape.Y)
	}

	card, _ := w.layout.FindByID("modal_backdrop:modal_card")
	if card == nil || card.Shape == nil {
		t.Fatal("modal_card not found")
	}
	if card.Shape.X != 250 || card.Shape.Y != 200 {
		t.Fatalf("modal_card pos = (%.1f, %.1f), want centered (250, 200)",
			card.Shape.X, card.Shape.Y)
	}
}

func TestFloatFillFitFillsParentWidthAndFitsHeight(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 640, Height: 480})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Row(ContainerCfg{
					ID:         "floating_bar",
					Float:      true,
					Sizing:     FillFit,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{
							Width:  100,
							Height: 44,
							Sizing: FixedFixed,
						}),
					},
				}),
			},
		})
	})

	bar, _ := w.layout.FindByID("floating_bar")
	if bar == nil || bar.Shape == nil {
		t.Fatal("floating_bar not found")
	}
	if bar.Shape.Width != 640 || bar.Shape.Height != 44 {
		t.Fatalf("floating_bar size = %.1fx%.1f, want 640x44",
			bar.Shape.Width, bar.Shape.Height)
	}
}

func TestFloatFillRespectsSubContainerBounds(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Row(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Spacing:    NoSpacing,
			Content: []View{
				Rectangle(RectangleCfg{Width: 200, Height: 600, Sizing: FixedFixed}),
				Stack(ContainerCfg{
					ID:         "pane",
					Width:      400,
					Height:     300,
					Sizing:     FixedFixed,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Column(ContainerCfg{
							ID:         "pane_overlay",
							Float:      true,
							Sizing:     FillFill,
							Padding:    NoPadding,
							SizeBorder: NoBorder,
							HAlign:     HAlignCenter,
							VAlign:     VAlignMiddle,
							Content: []View{
								Rectangle(RectangleCfg{
									ID:     "pane_modal",
									Width:  100,
									Height: 60,
									Sizing: FixedFixed,
								}),
							},
						}),
					},
				}),
			},
		})
	})

	ov, _ := w.layout.FindByID("pane:pane_overlay")
	if ov == nil || ov.Shape == nil {
		t.Fatal("pane_overlay not found")
	}
	if ov.Shape.X != 200 || ov.Shape.Y != 0 || ov.Shape.Width != 400 || ov.Shape.Height != 300 {
		t.Fatalf("pane_overlay box = (%.1f, %.1f, %.1f, %.1f), want (200, 0, 400, 300)",
			ov.Shape.X, ov.Shape.Y, ov.Shape.Width, ov.Shape.Height)
	}
	modal, _ := w.layout.FindByID("pane:pane_overlay:pane_modal")
	if modal == nil || modal.Shape == nil {
		t.Fatal("pane_modal not found")
	}
	if modal.Shape.X != 350 || modal.Shape.Y != 120 {
		t.Fatalf("pane_modal pos = (%.1f, %.1f), want centered (350, 120)",
			modal.Shape.X, modal.Shape.Y)
	}
}

func TestFloatFillInZeroSizedParentDoesNotExpandToWindow(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			ID:         "collapsed",
			Width:      0,
			Height:     0,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:         "overlay",
					Float:      true,
					Sizing:     FillFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{
							Width:  120,
							Height: 80,
							Sizing: FixedFixed,
						}),
					},
				}),
			},
		})
	})

	ov, _ := w.layout.FindByID("collapsed:overlay")
	if ov == nil || ov.Shape == nil {
		t.Fatal("overlay not found")
	}
	if ov.Shape.Width != 120 || ov.Shape.Height != 80 {
		t.Fatalf("overlay in zero-sized parent = %.1fx%.1f, want content size 120x80 (not window 800x600)",
			ov.Shape.Width, ov.Shape.Height)
	}
}

func TestFloatFillQuarterTurnedMatchesParentDimensions(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	parent := &Layout{
		Shape: &Shape{Width: 400, Height: 200},
	}
	turned := &Layout{
		Parent: parent,
		Shape: &Shape{
			Float:        true,
			QuarterTurns: 1,
			Sizing:       FillFill,
			Axis:         axisTopToBottom,
		},
		Children: []Layout{{
			Shape: &Shape{Width: 20, Height: 20, Sizing: FixedFixed},
		}},
	}
	layoutParents(turned, parent)

	layoutSizes(turned, w)

	if turned.Shape.Width != 400 || turned.Shape.Height != 200 {
		t.Fatalf("quarter-turned float size = %.1fx%.1f, want 400x200",
			turned.Shape.Width, turned.Shape.Height)
	}

	// Asymmetric FillFit on a 90-degree turned float: pre-swap width fills
	// parent height (200) -> post-swap height is 200, while pre-swap height
	// fits child (30) -> post-swap width is 30.
	asym := &Layout{
		Parent: parent,
		Shape: &Shape{
			Float:        true,
			QuarterTurns: 1,
			Sizing:       FillFit,
			Axis:         axisTopToBottom,
		},
		Children: []Layout{{
			Shape: &Shape{
				shapeType: shapeRectangle,
				Width:     20,
				Height:    30,
				MinWidth:  20,
				MaxWidth:  20,
				MinHeight: 30,
				MaxHeight: 30,
				Sizing:    FixedFixed,
			},
		}},
	}
	layoutParents(asym, parent)
	layoutSizes(asym, w)
	if asym.Shape.Width != 30 || asym.Shape.Height != 200 {
		t.Fatalf("asymmetric quarter-turned FillFit float size = %.1fx%.1f, want 30x200",
			asym.Shape.Width, asym.Shape.Height)
	}
}

func TestFloatFillScrollableInsidePopulatedRowAndColumn(t *testing.T) {
	t.Run("scrollable_column_float_in_populated_row", func(t *testing.T) {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		w.TestRender(func(_ *Window) View {
			return Row(ContainerCfg{
				ID:         "host",
				Sizing:     FillFill,
				Padding:    NoPadding,
				SizeBorder: NoBorder,
				Content: []View{
					Rectangle(RectangleCfg{Width: 800, Height: 600, Sizing: FixedFixed}),
					Column(ContainerCfg{
						ID:         "overlay",
						Float:      true,
						Scrollable: true,
						Sizing:     FillFill,
						Padding:    NoPadding,
						SizeBorder: NoBorder,
						Content: []View{
							Rectangle(RectangleCfg{Width: 200, Height: 1200, Sizing: FixedFixed}),
						},
					}),
				},
			})
		})
		ov, _ := w.layout.FindByID("host:overlay")
		if ov == nil || ov.Shape == nil {
			t.Fatal("overlay not found")
		}
		if ov.Shape.Width != 800 || ov.Shape.Height != 600 {
			t.Fatalf("scrollable float in Row = %.1fx%.1f, want 800x600",
				ov.Shape.Width, ov.Shape.Height)
		}
	})

	t.Run("scrollable_row_float_in_populated_column", func(t *testing.T) {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		w.TestRender(func(_ *Window) View {
			return Column(ContainerCfg{
				ID:         "host",
				Sizing:     FillFill,
				Padding:    NoPadding,
				SizeBorder: NoBorder,
				Content: []View{
					Rectangle(RectangleCfg{Width: 800, Height: 600, Sizing: FixedFixed}),
					Row(ContainerCfg{
						ID:         "overlay",
						Float:      true,
						Scrollable: true,
						Sizing:     FillFill,
						Padding:    NoPadding,
						SizeBorder: NoBorder,
						Content: []View{
							Rectangle(RectangleCfg{Width: 1200, Height: 200, Sizing: FixedFixed}),
						},
					}),
				},
			})
		})
		ov, _ := w.layout.FindByID("host:overlay")
		if ov == nil || ov.Shape == nil {
			t.Fatal("overlay not found")
		}
		if ov.Shape.Width != 800 || ov.Shape.Height != 600 {
			t.Fatalf("scrollable float in Column = %.1fx%.1f, want 800x600",
				ov.Shape.Width, ov.Shape.Height)
		}
	})

	t.Run("non_finite_parent_does_not_pin_inf", func(t *testing.T) {
		parent := &Layout{Shape: &Shape{Width: f32Inf, Height: f32Inf}}
		fl := &Layout{
			Parent: parent,
			Shape:  &Shape{Float: true, Sizing: FillFill},
		}
		applyFloatRootFill(fl, distributeHorizontal, nil)
		applyFloatRootFill(fl, distributeVertical, nil)
		if fl.Shape.Width != 0 || fl.Shape.Height != 0 ||
			fl.Shape.MinWidth != 0 || fl.Shape.MaxWidth != 0 ||
			fl.Shape.MinHeight != 0 || fl.Shape.MaxHeight != 0 {
			t.Fatalf("non-finite parent altered float size/constraints: size=(%v,%v) min=(%v,%v) max=(%v,%v)",
				fl.Shape.Width, fl.Shape.Height,
				fl.Shape.MinWidth, fl.Shape.MinHeight, fl.Shape.MaxWidth, fl.Shape.MaxHeight)
		}
	})
}

func TestFloatFillUnclippedCanGrowPastNarrowParent(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{
			ID:         "trigger",
			Width:      40,
			Height:     30,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:          "dropdown",
					Float:       true,
					FloatAnchor: FloatBottomLeft,
					FloatTieOff: FloatTopLeft,
					Sizing:      FillFit,
					Padding:     NoPadding,
					SizeBorder:  NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{Width: 200, Height: 24, Sizing: FixedFixed}),
					},
				}),
			},
		})
	})

	dd, _ := w.layout.FindByID("trigger:dropdown")
	if dd == nil || dd.Shape == nil {
		t.Fatal("dropdown not found")
	}
	if dd.Shape.Width != 200 || dd.Shape.Height != 24 {
		t.Fatalf("dropdown size = %.1fx%.1f, want 200x24 (grow past 40px parent)",
			dd.Shape.Width, dd.Shape.Height)
	}
}

func TestFloatFillClippedCapsAtParentSize(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			ID:         "host",
			Width:      120,
			Height:     80,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:         "clipped",
					Float:      true,
					Clip:       true,
					Sizing:     FillFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{Width: 300, Height: 200, Sizing: FixedFixed}),
					},
				}),
			},
		})
	})

	cl, _ := w.layout.FindByID("host:clipped")
	if cl == nil || cl.Shape == nil {
		t.Fatal("clipped float not found")
	}
	if cl.Shape.Width != 120 || cl.Shape.Height != 80 {
		t.Fatalf("clipped float size = %.1fx%.1f, want 120x80",
			cl.Shape.Width, cl.Shape.Height)
	}
}

func TestFloatMenubarDefaultsToFitFit(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Menubar(w, MenubarCfg{
					ID:          "floating_default",
					Float:       true,
					FloatAnchor: FloatTopCenter,
					FloatTieOff: FloatTopCenter,
					Items:       []MenuItemCfg{{ID: "file", Text: "File"}},
				}),
				Menubar(w, MenubarCfg{
					ID:          "floating_fill",
					Float:       true,
					FloatAnchor: FloatTopLeft,
					FloatTieOff: FloatTopLeft,
					Sizing:      FillFit,
					Items:       []MenuItemCfg{{ID: "edit", Text: "Edit"}},
				}),
			},
		})
	})

	def, _ := w.layout.FindByID("floating_default")
	if def == nil || def.Shape == nil {
		t.Fatal("floating_default menubar not found")
	}
	if def.Shape.Width >= 400 || def.Shape.X <= 0 {
		t.Fatalf("floating_default menubar = (x=%.1f, w=%.1f), want centered fit width (<400, x>0)",
			def.Shape.X, def.Shape.Width)
	}

	fill, _ := w.layout.FindByID("floating_fill")
	if fill == nil || fill.Shape == nil {
		t.Fatal("floating_fill menubar not found")
	}
	if fill.Shape.Width != 800 {
		t.Fatalf("floating_fill menubar width = %.1f, want 800", fill.Shape.Width)
	}
}

func TestFloatFillWrapsTextAndWrappingRowAtParentWidth(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	longCopy := "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega"
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:         "wrap_modal",
					Float:      true,
					Sizing:     FillFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Text(TextCfg{
							ID:   "body",
							Text: longCopy,
							Mode: TextModeWrap,
						}),
						Row(ContainerCfg{
							ID:         "chips",
							Sizing:     FillFit,
							Wrap:       true,
							Padding:    NoPadding,
							SizeBorder: NoBorder,
							Content: []View{
								Rectangle(RectangleCfg{Width: 180, Height: 20, Sizing: FixedFixed}),
								Rectangle(RectangleCfg{Width: 180, Height: 20, Sizing: FixedFixed}),
								Rectangle(RectangleCfg{Width: 180, Height: 20, Sizing: FixedFixed}),
							},
						}),
					},
				}),
			},
		})
	})

	modal, _ := w.layout.FindByID("wrap_modal")
	if modal == nil || modal.Shape == nil {
		t.Fatal("wrap_modal not found")
	}
	if modal.Shape.Width != 400 || modal.Shape.Height != 300 {
		t.Fatalf("wrap_modal size = %.1fx%.1f, want 400x300 (must not blow out past viewport)",
			modal.Shape.Width, modal.Shape.Height)
	}
	chips, _ := w.layout.FindByID("wrap_modal:chips")
	if chips == nil || chips.Shape == nil {
		t.Fatal("wrap_modal:chips not found")
	}
	if chips.Shape.Height <= 20 {
		t.Fatalf("wrapping row height = %.1f, want >20 (wrapped onto multiple lines at 400px)", chips.Shape.Height)
	}
}

func TestFloatFillScrollVerticalOnlyRespectsPartialAxisScroll(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			ID:         "host",
			Width:      60,
			Height:     100,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:         "vscroll",
					Float:      true,
					Scrollable: true,
					ScrollMode: ScrollVerticalOnly,
					Sizing:     FillFill,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{Width: 200, Height: 400, Sizing: FixedFixed}),
					},
				}),
			},
		})
	})

	vs, _ := w.layout.FindByID("host:vscroll")
	if vs == nil || vs.Shape == nil {
		t.Fatal("vscroll float not found")
	}
	if vs.Shape.Width != 200 || vs.Shape.Height != 100 {
		t.Fatalf("ScrollVerticalOnly float size = %.1fx%.1f, want 200x100 (grow width, cap height)",
			vs.Shape.Width, vs.Shape.Height)
	}
}

func TestFloatFillMultiChildWithSpacingCapsScrollableAndClipped(t *testing.T) {
	items := make([]View, 80)
	for i := range items {
		items[i] = Rectangle(RectangleCfg{Width: 20, Height: 20, Sizing: FixedFixed})
	}

	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(_ *Window) View {
		return Stack(ContainerCfg{
			ID:         "host",
			Width:      200,
			Height:     180,
			Sizing:     FixedFixed,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				Column(ContainerCfg{
					ID:         "scroll_col",
					Float:      true,
					Scrollable: true,
					Sizing:     FillFill,
					Spacing:    SpacingPx(10),
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content:    items,
				}),
				Row(ContainerCfg{
					ID:         "scroll_row",
					Float:      true,
					Scrollable: true,
					Sizing:     FillFill,
					Spacing:    SpacingPx(10),
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content:    items,
				}),
				Column(ContainerCfg{
					ID:         "clip_col",
					Float:      true,
					Clip:       true,
					Sizing:     FillFill,
					Spacing:    SpacingPx(10),
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content:    items,
				}),
				Row(ContainerCfg{
					ID:         "clip_row",
					Float:      true,
					Clip:       true,
					Sizing:     FillFill,
					Spacing:    SpacingPx(10),
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content:    items,
				}),
			},
		})
	})

	for _, id := range []string{"host:scroll_col", "host:scroll_row", "host:clip_col", "host:clip_row"} {
		ly, _ := w.layout.FindByID(id)
		if ly == nil || ly.Shape == nil {
			t.Fatalf("%s not found", id)
		}
		if ly.Shape.Width != 200 || ly.Shape.Height != 180 {
			t.Errorf("%s size = %.1fx%.1f, want 200x180 (must not blow out by (N-1)*Spacing)",
				id, ly.Shape.Width, ly.Shape.Height)
		}
	}
}
