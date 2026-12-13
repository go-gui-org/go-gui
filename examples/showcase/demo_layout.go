package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

func demoRotatePanel(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	labels := []string{"0°", "90°", "180°", "270°"}
	colors := []gui.Color{t.ColorActive, t.ColorSelect, t.ColorHover, t.ColorFocus}
	boxes := make([]gui.View, 4)
	for i := range boxes {
		boxes[i] = gui.Column(gui.ContainerCfg{
			Sizing:  gui.FitFit,
			Spacing: gui.SpacingSmall,
			Padding: gui.NoPadding,
			HAlign:  gui.HAlignCenter,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: labels[i], TextStyle: t.TextStyleBodySmall.Bold()}),
				gui.RotatePanel(gui.RotatePanelCfg{
					QuarterTurns: i,
					Content:      demoBoxSized("R", colors[i], 80, 50),
				}),
			},
		})
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: boxes,
			}),
		},
	})
}

func demoRow(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Left-aligned (default):", TextStyle: t.TextStyleTitleSmall}),
			gui.Row(gui.ContainerCfg{
				Sizing:      gui.FillFit,
				Spacing:     gui.SpacingMedium,
				ColorBorder: t.ColorBorder,
				Content: []gui.View{
					demoBox("A", t.ColorActive),
					demoBox("B", t.ColorSelect),
					demoBox("C", t.ColorHover),
				},
			}),
			gui.Text(gui.TextCfg{Text: "Right-aligned:", TextStyle: t.TextStyleTitleSmall}),
			gui.Row(gui.ContainerCfg{
				Sizing:      gui.FillFit,
				Spacing:     gui.SpacingMedium,
				ColorBorder: t.ColorBorder,
				HAlign:      gui.HAlignRight,
				Content: []gui.View{
					demoBox("X", t.ColorActive),
					demoBox("Y", t.ColorSelect),
				},
			}),
			gui.Text(gui.TextCfg{Text: "Center-aligned:", TextStyle: t.TextStyleTitleSmall}),
			gui.Row(gui.ContainerCfg{
				Sizing:      gui.FillFit,
				Spacing:     gui.SpacingMedium,
				ColorBorder: t.ColorBorder,
				HAlign:      gui.HAlignCenter,
				Content: []gui.View{
					demoBox("1", t.ColorActive),
					demoBox("2", t.ColorSelect),
				},
			}),
			gui.Text(gui.TextCfg{Text: "Row with Title:", TextStyle: t.TextStyleTitleSmall}),
			gui.Row(gui.ContainerCfg{
				Title:   "Options",
				TitleBG: t.ColorBackground,
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Content: []gui.View{
					demoBox("A", t.ColorActive),
					demoBox("B", t.ColorSelect),
					demoBox("C", t.ColorHover),
				},
			}),
		},
	})
}

func demoColumn(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "All columns are fixed size and center-aligned.",
				TextStyle: t.TextStyleBody,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Column(gui.ContainerCfg{
						Title:   "Top (default)",
						TitleBG: t.ColorBackground,
						Width:   180,
						Height:  180,
						Sizing:  gui.FixedFixed,
						Spacing: gui.SpacingMedium,
						HAlign:  gui.HAlignCenter,
						Content: []gui.View{
							demoBoxSized("A", t.ColorActive, 90, 40),
							demoBoxSized("B", t.ColorSelect, 90, 40),
						},
					}),
					gui.Column(gui.ContainerCfg{
						Title:   "Middle",
						TitleBG: t.ColorBackground,
						Width:   180,
						Height:  180,
						Sizing:  gui.FixedFixed,
						Spacing: gui.SpacingMedium,
						HAlign:  gui.HAlignCenter,
						VAlign:  gui.VAlignMiddle,
						Content: []gui.View{
							demoBoxSized("X", t.ColorActive, 90, 40),
							demoBoxSized("Y", t.ColorSelect, 90, 40),
						},
					}),
					gui.Column(gui.ContainerCfg{
						Title:   "Bottom",
						TitleBG: t.ColorBackground,
						Width:   180,
						Height:  180,
						Sizing:  gui.FixedFixed,
						Spacing: gui.SpacingMedium,
						HAlign:  gui.HAlignCenter,
						VAlign:  gui.VAlignBottom,
						Content: []gui.View{
							demoBoxSized("M", t.ColorActive, 90, 40),
							demoBoxSized("N", t.ColorSelect, 90, 40),
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "TitleCorner puts the title in any corner.",
				TextStyle: t.TextStyleBody,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					demoTitleCorner("Top start", gui.TitleTopStart),
					demoTitleCorner("Top end", gui.TitleTopEnd),
					demoTitleCorner("Bottom start", gui.TitleBottomStart),
					demoTitleCorner("Bottom end", gui.TitleBottomEnd),
				},
			}),
		},
	})
}

// demoTitleCorner is a small group box with its title in one corner.
func demoTitleCorner(title string, corner gui.TitleCorner) gui.View {
	return gui.Column(gui.ContainerCfg{
		Title:       title,
		TitleCorner: corner,
		Width:       140,
		Height:      90,
		Sizing:      gui.FixedFixed,
		HAlign:      gui.HAlignCenter,
		VAlign:      gui.VAlignMiddle,
		Content: []gui.View{
			demoBoxSized("A", gui.CurrentTheme().ColorActive, 80, 30),
		},
	})
}

func demoWrapPanel(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	colors := []gui.Color{t.ColorActive, t.ColorSelect, t.ColorHover, t.ColorFocus, t.ColorBorder}
	views := make([]gui.View, 12)
	for i := range views {
		views[i] = demoBoxSized("W", colors[i%len(colors)], 70, 40)
	}
	return gui.Wrap(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: views,
	})
}

func demoOverflowPanel(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	// The subtle washes are made to sit under body text. The raw status
	// colors are fills for a badge or toast accent: under the body
	// color they read at about 2:1.
	colors := []gui.Color{
		t.ColorActive, t.ColorSuccessSubtle, t.ColorWarningSubtle, t.ColorErrorSubtle,
		t.ColorActive, t.ColorSuccessSubtle, t.ColorWarningSubtle, t.ColorErrorSubtle,
	}
	items := make([]gui.OverflowItem, len(colors))
	for i := range items {
		label := fmt.Sprintf("Item %d", i+1)
		items[i] = gui.OverflowItem{
			ID: label,
			View: gui.Button(gui.ButtonCfg{
				// Per item: a constant ID here would give all eight
				// buttons one tab stop and one state slot.
				ID:      "demo_layout_demo_overflow_panel_" + strconv.Itoa(i),
				Color:   colors[i],
				Content: []gui.View{gui.Text(gui.TextCfg{Text: label})},
			}),
			Text:   label,
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {},
		}
	}
	return gui.OverflowPanel(gui.OverflowPanelCfg{
		ID:        "overflow_panel_demo",
		Focusable: true,
		Items:     items,
	})
}

// expandPanelBody is the demo panel's content. Blank lines make the
// paragraph breaks; TextModeWrap keeps them and wraps each paragraph
// to the panel width.
const expandPanelBody = "This content is revealed when the panel is expanded.\n\n" +
	"The panel sizes itself to whatever the body needs, so the rows below push " +
	"the layout down as they appear.\n\n" +
	"Collapsing hides the body with Invisible, which removes it from sizing as " +
	"well as from painting.\n\n" +
	"Any view works here — text, controls, or a nested panel."

func demoExpandPanel(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.ExpandPanel(gui.ExpandPanelCfg{
				ID: "expand-1",
				// Demo panel: the focus ring distracts from the
				// layout being shown, so keep it out of tab order.
				FocusDisabled: true,
				Open:          app.ExpandOpen,
				Head:          gui.Text(gui.TextCfg{Text: "Click to expand", TextStyle: t.TextStyleTitleSmall}),
				Content: gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFit,
					// The panel's PaddingContent insets the body (#1494).
					Padding: gui.NoPadding,
					Content: []gui.View{
						gui.Text(gui.TextCfg{
							Text:      expandPanelBody,
							TextStyle: t.TextStyleBody,
							Mode:      gui.TextModeWrap,
						}),
					},
				}),
				OnToggle: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.ExpandOpen = !a.ExpandOpen
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Accordion: opening one panel closes the others",
				TextStyle: t.TextStyleTitleSmall,
			}),
			accordionPanel(t, app, "acc-1", "Shipping", "Orders ship in two days."),
			accordionPanel(t, app, "acc-2", "Returns", "Return any item within 30 days."),
			accordionPanel(t, app, "acc-3", "Warranty", "Every item has a one-year warranty."),
		},
	})
}

// accordionPanel is one panel of an accordion. An accordion is not a
// widget: it is one app-state field (the open panel's ID) shared by
// plain ExpandPanels. The panels also show plus and minus icons in
// place of the default triangles.
func accordionPanel(t gui.Theme, app *ShowcaseApp, id, head, body string) gui.View {
	return gui.ExpandPanel(gui.ExpandPanelCfg{
		ID:               id,
		FocusDisabled:    true,
		Open:             app.AccordionOpen == id,
		DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
		DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
		Head:             gui.Text(gui.TextCfg{Text: head, TextStyle: t.TextStyleBody}),
		Content: gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit,
			// The panel's PaddingContent insets the body (#1494).
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: body, TextStyle: t.TextStyleBody, Mode: gui.TextModeWrap}),
			},
		}),
		OnToggle: func(ctx gui.EventCtx) {
			a := appState(ctx.Window)
			if a.AccordionOpen == id {
				a.AccordionOpen = ""
			} else {
				a.AccordionOpen = id
			}
		},
	})
}

func demoSidePanel(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.SpacingSmall,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-sidebar-toggle",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Toggle Side Panel", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							a.SidePanelOpen = !a.SidePanelOpen
							ctx.Consume()
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-sidebar-end-toggle",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Toggle End Panel", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							a.SidePanelEndOpen = !a.SidePanelEndOpen
							ctx.Consume()
						},
					}),
				},
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFixed,
				Height:  200,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.SidePanel(gui.SidePanelCfg{
						ID:    "demo-sidebar",
						Open:  app.SidePanelOpen,
						Width: 200,
						Content: []gui.View{
							gui.Column(gui.ContainerCfg{
								Sizing:  gui.FillFill,
								Padding: gui.PaddingMedium,
								Spacing: gui.SpacingSmall,
								Content: []gui.View{
									gui.Text(gui.TextCfg{Text: "Side Panel", TextStyle: t.TextStyleBodySmall.Bold()}),
									gui.Text(gui.TextCfg{
										Text:      "Slide-out panel content.",
										TextStyle: t.TextStyleBody,
									}),
								},
							}),
						},
					}),
					gui.Column(gui.ContainerCfg{
						Sizing:  gui.FillFill,
						Padding: gui.PaddingMedium,
						Color:   t.ColorPanel,
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Main content area", TextStyle: t.TextStyleBody}),
						},
					}),
					// An end-side panel sits last in the Row. Side: PanelSideEnd
					// keeps its content at the outer (window) edge while it
					// slides, so it slides in from that edge (#1513). The
					// content fills the open panel, and MinWidth stops it
					// shrinking with the panel during the slide, so the
					// panel slides it in whole. The padding is on the
					// content, not the panel, so the open panel's inner
					// width stays above MinWidth whatever the theme.
					gui.SidePanel(gui.SidePanelCfg{
						ID:      "demo-sidebar-end",
						Open:    app.SidePanelEndOpen,
						Width:   200,
						Side:    gui.PanelSideEnd,
						Padding: gui.NoPadding,
						Content: []gui.View{
							gui.Column(gui.ContainerCfg{
								Sizing:   gui.FillFill,
								MinWidth: 180,
								Padding:  gui.PaddingMedium,
								Spacing:  gui.SpacingSmall,
								Content: []gui.View{
									gui.Text(gui.TextCfg{Text: "End Panel", TextStyle: t.TextStyleBodySmall.Bold()}),
									gui.Text(gui.TextCfg{
										Text:      "Slides in from the end edge.",
										TextStyle: t.TextStyleBody,
									}),
								},
							}),
						},
					}),
				},
			}),
		},
	})
}

func demoSplitter(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	mainRatio := int(app.SplitterMainState.Ratio * 100)
	detailRatio := int(app.SplitterDetailState.Ratio * 100)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingSmall,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Drag handle. Focus splitter, then use arrow keys. Shift+arrow moves faster.",
				TextStyle: t.TextStyleCaption,
				Mode:      gui.TextModeWrap,
			}),
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Main %d%% (%s), detail %d%% (%s).", mainRatio, splitterCollapsedLabel(app.SplitterMainState.Collapsed), detailRatio, splitterCollapsedLabel(app.SplitterDetailState.Collapsed)),
				TextStyle: t.TextStyleCaption,
				Mode:      gui.TextModeWrap,
			}),
			gui.Row(gui.ContainerCfg{
				Height:      373,
				Sizing:      gui.FillFixed,
				Color:       t.ColorPanel,
				ColorBorder: t.ColorBorder,
				SizeBorder:  gui.BorderThin,
				Radius:      gui.RadiusSmall,
				Padding:     gui.NoPadding,
				Content: []gui.View{
					showcaseSplitterMain(w),
				},
			}),
		},
	})
}

func showcaseSplitterMain(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Splitter(gui.SplitterCfg{
		ID:          "catalog-splitter-main",
		Focusable:   true,
		Sizing:      gui.FillFill,
		Orientation: gui.SplitterHorizontal,
		Ratio:       gui.SomeF(app.SplitterMainState.Ratio),
		Collapsed:   app.SplitterMainState.Collapsed,
		OnChange:    onShowcaseSplitterMainChange,
		First: gui.SplitterPaneCfg{
			MinSize: 140,
			MaxSize: 340,
			Content: []gui.View{
				showcaseSplitterPane("Project", "- src\n- docs\n- tests", gui.CornflowerBlue),
			},
		},
		Second: gui.SplitterPaneCfg{
			MinSize: 220,
			Content: []gui.View{
				showcaseSplitterDetail(w),
			},
		},
	})
}

func showcaseSplitterDetail(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Splitter(gui.SplitterCfg{
		ID:                  "catalog-splitter-detail",
		Focusable:           true,
		Orientation:         gui.SplitterVertical,
		Sizing:              gui.FillFill,
		HandleSize:          gui.SomeF(10),
		ShowCollapseButtons: true,
		Ratio:               gui.SomeF(app.SplitterDetailState.Ratio),
		Collapsed:           app.SplitterDetailState.Collapsed,
		OnChange:            onShowcaseSplitterDetailChange,
		First: gui.SplitterPaneCfg{
			MinSize: 110,
			Content: []gui.View{
				showcaseSplitterPane("Editor", "Top pane. Home/End collapses pane.", gui.Green),
			},
		},
		Second: gui.SplitterPaneCfg{
			MinSize: 90,
			Content: []gui.View{
				showcaseSplitterPane("Preview", "Bottom pane. Drag or use keyboard.", gui.Orange),
			},
		},
	})
}

func showcaseSplitterPane(title, note string, accent gui.Color) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Padding: gui.PaddingMedium,
		Spacing: gui.SpacingSmall,
		Color:   t.ColorPanel,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Padding: gui.NoPadding,
				VAlign:  gui.VAlignMiddle,
				Spacing: gui.SpacingSmall,
				Content: []gui.View{
					gui.Row(gui.ContainerCfg{
						Width:   8,
						Height:  8,
						Sizing:  gui.FixedFixed,
						Color:   accent,
						Padding: gui.NoPadding,
						Radius:  gui.RadiusSmall,
					}),
					gui.Text(gui.TextCfg{Text: title, TextStyle: t.TextStyleCaption.Bold()}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      note,
				TextStyle: t.TextStyleCaption,
				Mode:      gui.TextModeWrap,
			}),
			gui.Rectangle(gui.RectangleCfg{
				Sizing:      gui.FillFill,
				Color:       t.ColorBackground,
				ColorBorder: t.ColorBorder,
				SizeBorder:  1,
				Radius:      t.RadiusSmall,
			}),
		},
	})
}

func onShowcaseSplitterMainChange(ratio float32, collapsed gui.SplitterCollapsed, ctx gui.EventCtx) {
	app := appState(ctx.Window)
	app.SplitterMainState = gui.SplitterStateNormalize(gui.SplitterState{
		Ratio:     ratio,
		Collapsed: collapsed,
	})
}

func onShowcaseSplitterDetailChange(ratio float32, collapsed gui.SplitterCollapsed, ctx gui.EventCtx) {
	app := appState(ctx.Window)
	app.SplitterDetailState = gui.SplitterStateNormalize(gui.SplitterState{
		Ratio:     ratio,
		Collapsed: collapsed,
	})
}

func splitterCollapsedLabel(collapsed gui.SplitterCollapsed) string {
	switch collapsed {
	case gui.SplitterCollapseFirst:
		return "first"
	case gui.SplitterCollapseSecond:
		return "second"
	default:
		return "none"
	}
}

func demoScrollbar(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()

	vItems := make([]gui.View, 30)
	for i := range vItems {
		vItems[i] = gui.Text(gui.TextCfg{
			Text:      fmt.Sprintf("Vertical item %d", i+1),
			TextStyle: t.TextStyleBody,
		})
	}

	hItems := make([]gui.View, 15)
	for i := range hItems {
		hItems[i] = demoBoxSized(fmt.Sprintf("H%d", i+1), t.ColorActive, 80, 30)
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			sectionLabel(t, "Vertical Scrollbar"),
			gui.Column(gui.ContainerCfg{
				ID:            "layout-vscroll",
				Sizing:        gui.FillFixed,
				Height:        180,
				Overflow:      true,
				Scrollable:    true,
				Padding:       gui.NoPadding,
				Spacing:       gui.SpacingSmall,
				ScrollbarCfgY: &gui.ScrollbarCfg{GapEdge: gui.SomeF(4)},
				Content:       vItems,
			}),
			sectionLabel(t, "Horizontal Scrollbar"),
			gui.Row(gui.ContainerCfg{
				ID:            "layout-hscroll",
				Sizing:        gui.FillFixed,
				Height:        50,
				Overflow:      true,
				Scrollable:    true,
				ScrollMode:    gui.ScrollHorizontalOnly,
				Padding:       gui.NoPadding,
				Spacing:       gui.SpacingSmall,
				ScrollbarCfgX: &gui.ScrollbarCfg{GapEdge: gui.SomeF(4)},
				Content:       hItems,
			}),
		},
	})
}

// multiWindowChildState holds state for the child window opened by
// the multi-window demo.
type multiWindowChildState struct {
	Message string
}

func demoMultiWindow(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)

	childActive := app.MultiWindowChildID != 0 &&
		w.App() != nil &&
		w.App().Window(app.MultiWindowChildID) != nil

	// Reset stale ID when child was closed via OS chrome.
	if !childActive && app.MultiWindowChildID != 0 {
		app.MultiWindowChildID = 0
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: "Open a child window from the showcase. Only one " +
					"child window is allowed at a time.",
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.Button(gui.ButtonCfg{
				ID:       "btn-open-child-window",
				Disabled: childActive,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      "Open Child Window",
						TextStyle: t.TextStyleBody,
					}),
				},
				OnClick: func(ctx gui.EventCtx) {
					a := ctx.Window.App()
					if a == nil {
						return
					}
					parent := ctx.Window
					a.OpenWindow(gui.WindowCfg{
						State:  &multiWindowChildState{},
						Title:  "Showcase Child",
						Width:  320,
						Height: 220,
						OnInit: func(child *gui.Window) {
							sa := appState(parent)
							sa.MultiWindowChildID = child.PlatformID()
							parent.InvalidateLayout()
							child.SetView(multiWindowChildView(parent))
						},
					})
				},
			}),
			multiWindowStatus(t, childActive),
		},
	})
}

func multiWindowChildView(parent *gui.Window) func(*gui.Window) gui.View {
	return func(w *gui.Window) gui.View {
		t := gui.CurrentTheme()
		cs := gui.State[multiWindowChildState](w)

		return gui.Column(gui.ContainerCfg{
			Sizing:  gui.FillFill,
			Padding: gui.PaddingMedium,

			Spacing: gui.SpacingMedium,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      "Child Window",
					TextStyle: t.TextStyleTitle,
				}),
				gui.Button(gui.ButtonCfg{
					ID: "showcase_child_window_button",
					Content: []gui.View{
						gui.Text(gui.TextCfg{
							Text:      "Say Hello to Parent",
							TextStyle: t.TextStyleBody,
						}),
					},
					OnClick: func(ctx gui.EventCtx) {
						cs := gui.State[multiWindowChildState](ctx.Window)
						cs.Message = "Sent!"
						parent.QueueCommand(func(p *gui.Window) {
							appState(p).DialogResult =
								"Hello from child window"
							p.InvalidateLayout()
						})
					},
				}),
				gui.Text(gui.TextCfg{
					Text:      cs.Message,
					TextStyle: t.TextStyleBodySmall,
				}),
				gui.Row(gui.ContainerCfg{
					Sizing:  gui.FillFit,
					Padding: gui.NoPadding,
				}),
				gui.Button(gui.ButtonCfg{
					ID: "showcase_child_window_close",
					Content: []gui.View{
						gui.Text(gui.TextCfg{
							Text:      "Close",
							TextStyle: t.TextStyleBody,
						}),
					},
					OnClick: func(ctx gui.EventCtx) {
						ctx.Window.Close()
						parent.QueueCommand(func(p *gui.Window) {
							appState(p).MultiWindowChildID = 0
							p.InvalidateLayout()
						})
					},
				}),
			},
		})
	}
}

func multiWindowStatus(t gui.Theme, active bool) gui.View {
	text := "No child window open"
	color := t.TextStyleCaption
	if active {
		text = "Child window is open"
		color = t.TextStyleBodySmall.Bold()
		// The success text role, not the success fill: the fill is
		// picked for badges and reads at about 3:1 as text on light.
		color.Color = t.TextStyleSuccess.Color
	}
	return gui.Text(gui.TextCfg{Text: text, TextStyle: color})
}

func demoPrinting(w *gui.Window) gui.View {
	t := gui.CurrentTheme()
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingMedium,
				Padding: gui.NoPadding,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-export-pdf",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconExport, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Export PDF", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							outPath := filepath.Join(os.TempDir(), "showcase_export.pdf")
							job := gui.NewPrintJob()
							job.OutputPath = outPath
							job.Title = "showcase Export"
							r := ctx.Window.ExportPrintJob(job)
							if r.ErrorMessage != "" {
								a.PrintingStatus = "Error: " + r.ErrorMessage
							} else {
								a.PrintingLastPath = r.Path
								a.PrintingStatus = "Exported: " + r.Path
							}
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID: "btn-print",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: gui.IconPrint, TextStyle: t.TextStyleIconMedium}),
							gui.Text(gui.TextCfg{Text: "Print", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							job := gui.NewPrintJob()
							job.Title = "showcase Print"
							r := ctx.Window.RunPrintJob(job)
							if r.ErrorMessage != "" {
								a.PrintingStatus = "Error: " + r.ErrorMessage
							} else {
								a.PrintingStatus = "Print sent"
							}
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      app.PrintingStatus,
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}
