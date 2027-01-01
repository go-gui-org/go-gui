package gui

// The recorded widget set for TestGolden.
//
// These are the widgets issue #335 touches. Each case is deliberately
// small — one widget, states pinned by config rather than by driving
// events — so a golden diff points at a styling change and nothing
// else.
//
// Cases cover the states that carry the visual roles under audit:
// placeholder text, disabled text, secondary text, and focus/hover
// borders. A widget recorded only in its resting state would not
// catch a change to the role it uses.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// goldenHSLA is one fixed color for every color-widget case, so a
// diff never reflects a different input color.
var goldenHSLA = HSLA{H: 210, S: 0.6, L: 0.5, A: 1}

// goldenFieldShadow is an app's own field shadow in the shadow recordings.
func goldenFieldShadow() *BoxShadow {
	return &BoxShadow{Color: RGBA(0, 0, 0, 90), OffsetY: 2, BlurRadius: 11}
}

func goldenCases() []goldenCase {
	cases := []goldenCase{
		// A faded container fades what it holds (#1724): fill, border, text,
		// a button, disabled text and a nested fade.
		{
			name: "group_opacity",
			build: func(w *Window) View {
				return Column(ContainerCfg{
					Sizing: FitFit, Opacity: SomeF(0.5),
					Color: CurrentTheme().ColorPanel, SizeBorder: BorderThin,
					Content: []View{
						Text(TextCfg{Text: "faded"}),
						Button(ButtonCfg{ID: "go", Label: "go"}),
						Column(ContainerCfg{Disabled: true, SizeBorder: NoBorder,
							Content: []View{Text(TextCfg{Text: "off"})}}),
						Column(ContainerCfg{Opacity: SomeF(0.5),
							Color:   CurrentTheme().ColorActive,
							Content: []View{Text(TextCfg{Text: "twice"})}}),
					},
				})
			},
		},
		// Open tooltips (#1721): the default gap below and above the
		// control, and a card with custom content.
		goldenTooltipCase("tooltip_below", WithTooltipCfg{Text: "Save"}),
		goldenTooltipCase("tooltip_above", WithTooltipCfg{
			Text:   "Save",
			Anchor: Some(FloatTopCenter),
			TieOff: Some(FloatBottomCenter),
		}),
		goldenTooltipCase("tooltip_card", WithTooltipCfg{
			Text: "Save",
			Card: func(*Window) []View {
				return []View{
					Text(TextCfg{Text: "Save", TextStyle: CurrentTheme().TextStyleBody}),
					Text(TextCfg{Text: "Ctrl+S", TextStyle: CurrentTheme().TextStyleSecondary}),
				}
			},
		}),
		// A rotated label beside a Fill panel (#1641). The panel takes the
		// width the turn left over, so the two boxes meet with no gap.
		{
			name: "rotate_panel_fill_row",
			build: func(w *Window) View {
				return Row(ContainerCfg{
					Sizing: FixedFixed, Width: 300, Height: 120,
					Padding: NoPadding, SizeBorder: NoBorder, Spacing: NoSpacing,
					Content: []View{
						RotatePanel(RotatePanelCfg{
							QuarterTurns: 1,
							Content: Column(ContainerCfg{
								Sizing: FixedFixed, Width: 100, Height: 20,
								Color:   RGB(200, 60, 60),
								Padding: NoPadding, SizeBorder: NoBorder,
							}),
						}),
						Column(ContainerCfg{
							Sizing: FillFill, Color: RGB(60, 120, 200),
							Padding: NoPadding, SizeBorder: NoBorder,
						}),
					},
				})
			},
		},
		// The text animations, each pinned at one point in its cycle.
		// build seeds the progress so the recording is deterministic:
		// a live animation would record whatever frame the clock
		// happened to land on. Seeding also marks the state done,
		// which keeps the recording from starting a real animation.
		//
		// What these pin is the alpha and the painted string. They do
		// not pin the transform: this harness runs with a nil
		// TextMeasurer, so renderText can never build the glyph layout
		// a transformed draw needs and always takes the plain
		// RenderText path. TestTextAnimEmitsTransformedCommand covers
		// the transform, with a stub measurer.
		{
			// Mid-fade, so the recording pins a partial alpha rather
			// than the resting appearance a plain Text already covers.
			name: "text_anim_fade",
			build: func(w *Window) View {
				seedTextAnim(w, "fade", 0.5)
				return Text(TextCfg{
					ID:   "fade",
					Text: "Fading in",
					Anim: TextAnimCfg{Kind: TextAnimFadeIn},
				})
			},
		},
		{
			// Mid-slide. Here this pins the alpha the slide fades
			// through; the offset itself rides the transform.
			name: "text_anim_slide",
			build: func(w *Window) View {
				seedTextAnim(w, "slide", 0.25)
				return Text(TextCfg{
					ID:   "slide",
					Text: "Sliding up",
					Anim: TextAnimCfg{Kind: TextAnimSlideUp},
				})
			},
		},
		{
			// Pop past its overshoot, where easeOutBack has carried
			// progress above 1. This is the case that would notice the
			// alpha clamp going missing and the color turning invalid.
			name: "text_anim_pop",
			build: func(w *Window) View {
				seedTextAnim(w, "pop", 0.4)
				return Text(TextCfg{
					ID:   "pop",
					Text: "Popping",
					Anim: TextAnimCfg{Kind: TextAnimPop},
				})
			},
		},
		{
			// The typewriter pins two things at once: the painted
			// substring, and the full string's width beside it.
			name: "text_anim_typewriter",
			build: func(w *Window) View {
				seedTextAnim(w, "type", 0.5)
				return Text(TextCfg{
					ID:   "type",
					Text: "Typing this out",
					Anim: TextAnimCfg{Kind: TextAnimTypewriter},
				})
			},
		},
		{
			// Shimmer keeps its resting alpha: the sweep lives in the
			// gradient, which the plain-text path carries but this
			// serialization does not spell out.
			name: "text_anim_shimmer",
			build: func(w *Window) View {
				seedTextAnim(w, "shimmer", 0.5)
				return Text(TextCfg{
					ID:   "shimmer",
					Text: "Shimmering",
					Anim: TextAnimCfg{
						Kind:   TextAnimShimmer,
						Repeat: true,
					},
				})
			},
		},
		{
			// A single-line Text narrowed by its box ends in an
			// ellipsis (#1722). The nil measurer makes the cut point the
			// fallback width estimate, so the recording pins the painted
			// cut string, not a shaped one.
			name: "text_ellipsis",
			build: func(_ *Window) View {
				return Row(ContainerCfg{
					Sizing:     FixedFit,
					Width:      100,
					Padding:    NoPadding,
					SizeBorder: NoBorder,
					Content: []View{Text(TextCfg{
						Text:     "A long label that outgrows its box",
						Ellipsis: true,
					})},
				})
			},
		},
		// A numeric content transition from "41" to "42" at the start,
		// the middle and the end of its roll (#1021). The "4" holds
		// still in all three; the "1" leaves upward while the "2"
		// arrives from below, inside a clip of the line box. Column x
		// comes from the nil-measurer width estimate here;
		// TestContentTransitionNumericAlignsFromRight pins the columns
		// with a stub measurer.
		goldenContentTransitionCase("content_transition_numeric_0", 0),
		goldenContentTransitionCase("content_transition_numeric_50", 0.5),
		goldenContentTransitionCase("content_transition_numeric_100", 1),
		{
			// The dock had no golden coverage at all (issue #389). One
			// two-group split pins the tab strip, the separator, and the
			// panel background against a styling change.
			name: "dock_layout",
			build: func(_ *Window) View {
				return DockPanel(DockPanelCfg{
					ID: "dock",
					Root: DockSplit("s1", DockSplitHorizontal, 0.5,
						DockPanelGroup("g1", []string{"a", "b"}, "a"),
						DockPanelGroup("g2", []string{"c"}, "c")),
					Panels: []DockPanelDef{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
						{ID: "c", Label: "Gamma"},
					},
				})
			},
		},
		{
			name: "input",
			build: func(_ *Window) View {
				return Input(InputCfg{ID: "in", Text: "typed value"})
			},
		},
		{
			// Focused input: the ring on the field, the focus border
			// color, and the caret. The ring is the shadow the theme's
			// FocusRing paints outside the field (visual-refresh § 5.4).
			name:    "input_focused",
			focusID: "in",
			build: func(_ *Window) View {
				return Input(InputCfg{ID: "in", Text: "typed value"})
			},
		},
		{
			// An app's own shadow on a field, at rest (#1748).
			name: "input_shadow",
			build: func(_ *Window) View {
				return Input(InputCfg{ID: "in", Text: "typed value",
					Shadow: goldenFieldShadow()})
			},
		},
		{
			// Focused: the own shadow stays and the ring is drawn over it.
			name:    "input_shadow_focus",
			focusID: "in",
			build: func(_ *Window) View {
				return Input(InputCfg{ID: "in", Text: "typed value",
					Shadow: goldenFieldShadow()})
			},
		},
		{
			// The other five field frames with a shadow (#1748). The
			// window is taller so that all five are on screen.
			name:   "field_shadows",
			height: 400,
			build: func(_ *Window) View {
				sh := goldenFieldShadow()
				return Column(ContainerCfg{SizeBorder: NoBorder, Content: []View{
					NumericInput(NumericInputCfg{ID: "num", Shadow: sh,
						StepCfg: NumericStepCfg{ShowButtons: true}}),
					InputDate(InputDateCfg{ID: "date", Shadow: sh}),
					Select(SelectCfg{ID: "sel", Items: []string{"a"}, Shadow: sh}),
					Combobox(ComboboxCfg{ID: "cb", Items: []string{"a"}, Shadow: sh}),
					InputGroup(InputGroupCfg{ID: "grp", Shadow: sh,
						Segments: []InputGroupSegment{
							InputGroupInput(InputCfg{ID: "in"}),
						}}),
				}})
			},
		},
		{
			// A focused field with a live selection: pins the
			// highlight's vertical overhang
			// (selectionPadTopRatio, selectionPadBottomRatio), as
			// the nil-measurer fallback paints it end to end. The
			// shaped arm is pinned by
			// TestRenderInputSelectionOverhang. build seeds the
			// selection the way input_scrolled_x seeds its offset —
			// a golden records appearance, not the gesture.
			name:    "input_selection",
			focusID: "in",
			build: func(w *Window) View {
				StateMap[string, inputState](w, nsInput, capMany).
					Set("in", inputState{selectBeg: 6, selectEnd: 11})
				return Input(InputCfg{ID: "in", Text: "typed value"})
			},
		},
		{
			// Placeholder is the only path that reaches the
			// placeholder text role.
			name: "input_placeholder",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:          "in",
					Placeholder: "enter a value",
				})
			},
		},
		{
			// Issue #534: a single-line field scrolled horizontally.
			// The offset is set here rather than driven, the way
			// virtual_list pins its scroll — a golden records
			// appearance, and a fixed offset is the same every run.
			// This case needs no measurer: the shift is arithmetic in
			// AmendLayout, so it records headlessly.
			name:    "input_scrolled_x",
			focusID: "in",
			build: func(w *Window) View {
				w.scrollX().Set("in", -60)
				return Input(InputCfg{
					ID: "in",
					// Fixed width, long text: the field cannot hug its
					// content, so the golden records the shift itself
					// rather than the end of the scroll range.
					Width:  200,
					Sizing: FixedFit,
					Text: "a long value that runs a very long way " +
						"past the right edge of the field it sits in",
				})
			},
		},
		{
			// Pins that a placeholder is never shifted, however the
			// field was left scrolled: it is not the user's text.
			name: "input_scrolled_x_placeholder",
			build: func(w *Window) View {
				w.scrollX().Set("in", -60)
				return Input(InputCfg{
					ID:          "in",
					Placeholder: "enter a value",
				})
			},
		},
		{
			// Pins that the horizontal bar of a scrollable multiline
			// input stays invisible while nothing overflows.
			//
			// Only the hidden state is recordable here. Ink overflow is
			// discovered from a glyph layout, and layoutPlainText
			// returns before that path when there is no measurer, so a
			// headless frame can never make the bar appear. The visible
			// case is covered by the unit tests in
			// view_input_scroll_test.go.
			name: "input_multiline_hscroll_hidden",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:         "in",
					Mode:       InputMultiline,
					Scrollable: true,
					Height:     80,
					Sizing:     FillFixed,
					Text:       "one two three four five six seven",
				})
			},
		},
		{
			// A masked single-line field: pins the bullet glyph and
			// the advance it measures at. maskPassword is what both
			// the measure and the paint path go through, so a change
			// to the mask character moves this file.
			name: "input_password",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:         "in",
					Text:       "hunter2",
					IsPassword: true,
				})
			},
		},
		{
			// The multiline mask is a separate helper
			// (passwordMaskKeepNewlines) reached only when the text
			// holds a newline. It rendered '*' against the single-line
			// bullet until this was recorded, with no golden to catch
			// the mismatch.
			name: "input_password_multiline",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:         "in",
					Mode:       InputMultiline,
					Height:     80,
					Sizing:     FillFixed,
					Text:       "one two\nthree four",
					IsPassword: true,
				})
			},
		},
		{
			name: "input_disabled",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:       "in",
					Text:     "typed value",
					Disabled: true,
				})
			},
		},
		{
			name: "select",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:       "sel",
					Items:    []string{"alpha", "beta", "gamma"},
					Selected: []string{"beta"},
				})
			},
		},
		{
			// Records Select's placeholder beside Input's, which is
			// how the two insets in audit §7 become visible.
			name: "select_placeholder",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:          "sel",
					Items:       []string{"alpha", "beta"},
					Placeholder: "choose one",
				})
			},
		},
		{
			// A descender-bearing placeholder, which is where Select
			// parts company with Badge and Button: those measure the
			// run and leave a descender alone, this one centres the
			// cap band regardless, so both spellings sit level
			// (issue #346). If this ever records the same Y as an
			// uncorrected shape, the widget has reverted to the
			// measured form.
			name: "select_placeholder_descender",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:          "sel",
					Items:       []string{"alpha", "beta"},
					Placeholder: "pick a language",
				})
			},
		},
		{
			// Open, so the detail hints at the far end of the rows are
			// recorded (#1725).
			name: "select_detail_open",
			build: func(w *Window) View {
				StateMap[string, bool](w, nsSelect, capModerate).Set("sel", true)
				return Select(SelectCfg{
					ID: "sel",
					Options: []SelectOption{
						{Label: "Go", Value: "go", Detail: "compiled"},
						{Label: "Python", Value: "py", Detail: "interpreted"},
						{Label: "Zig", Value: "zig"},
					},
					Selected: []string{"go"},
				})
			},
		},
		{
			name: "combobox_detail_open",
			build: func(w *Window) View {
				StateMap[string, bool](w, nsCombobox, capModerate).Set("cb", true)
				return Combobox(ComboboxCfg{
					ID: "cb",
					Options: []SelectOption{
						{Label: "Go", Value: "go", Detail: "compiled"},
						{Label: "Python", Value: "py", Detail: "interpreted"},
						{Label: "Zig", Value: "zig"},
					},
					Value: "go",
				})
			},
		},
		{
			name: "combobox",
			build: func(_ *Window) View {
				return Combobox(ComboboxCfg{
					ID:    "cb",
					Items: []string{"alpha", "beta"},
					Value: "alpha",
				})
			},
		},
		{
			name: "listbox",
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
				})
			},
		},
		{
			// Focused, so the ring Listbox previously lacked is
			// actually in the recording (issue #335, audit s6).
			name:    "listbox_focused",
			focusID: "lb",
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
				})
			},
		},
		{
			// The reorderable path builds its rows through
			// listboxReorderItemView, which had no focus
			// indication at all until the ring landed.
			name:    "listbox_reorder_focused",
			focusID: "lb",
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					Reorderable: true,
					OnReorder: func(string, string, EventCtx) {
					},
				})
			},
		},
		{
			// ItemView rows (#1583): the list still paints the
			// selected wash and the focus ring around the caller's
			// icon block and two lines of text.
			name:    "listbox_itemview_focused",
			focusID: "lb",
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID: "lb",
					Data: []ListboxOption{
						NewListboxOption("one", "One", ""),
						NewListboxOption("two", "Two", ""),
						NewListboxOption("three", "Three", ""),
					},
					SelectedIDs: []string{"two"},
					ItemView: func(opt ListboxOption,
						_ ListboxRowState,
					) View {
						return Row(ContainerCfg{
							Sizing:     FillFit,
							SizeBorder: NoBorder,
							Padding:    NoPadding,
							Spacing:    SpacingMedium,
							Content: []View{
								Rectangle(RectangleCfg{
									Color:  RGB(200, 80, 60),
									Width:  24,
									Height: 24,
									Sizing: FixedFixed,
								}),
								Column(ContainerCfg{
									Sizing:     FillFit,
									SizeBorder: NoBorder,
									Padding:    NoPadding,
									Spacing:    NoSpacing,
									Content: []View{
										Text(TextCfg{
											Text: opt.Name,
											Mode: TextModeSingleLine,
										}),
										Text(TextCfg{
											Text:      "detail",
											Mode:      TextModeSingleLine,
											TextStyle: guiTheme.TextStyleSecondary,
										}),
									},
								}),
							},
						})
					},
				})
			},
		},
		{
			// Hovered unselected row takes the hover fill; the
			// selected row keeps its resting wash until the
			// pointer is over it (listbox_selected_hover).
			name:   "listbox_hover",
			hoverX: 50, hoverY: 40,
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					OnSelect:    func([]string, EventCtx) {},
				})
			},
		},
		{
			// A selected row hovers one OKLCH step lighter than its
			// resting wash, the same as data grid rows (#744). The
			// point lands on the selected middle row.
			name:   "listbox_selected_hover",
			hoverX: 50, hoverY: 60,
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					OnSelect:    func([]string, EventCtx) {},
				})
			},
		},
		{
			name:   "listbox_hover_pressed",
			hoverX: 50, hoverY: 40,
			mousePressed: true,
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					OnSelect:    func([]string, EventCtx) {},
				})
			},
		},
		{
			// Disabled rows never take the hover color (89cbf85a).
			name:   "listbox_disabled_hover",
			hoverX: 50, hoverY: 40,
			hoverInert: true,
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					Disabled:    true,
				})
			},
		},
		{
			name:    "select_focused",
			focusID: "sel",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:       "sel",
					Items:    []string{"alpha", "beta"},
					Selected: []string{"beta"},
				})
			},
		},
		{
			name: "table",
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID: "tbl",
					Data: []TableRowCfg{
						{Cells: []TableCellCfg{
							{Value: "Name", HeadCell: true},
							{Value: "Size", HeadCell: true},
						}},
						{Cells: []TableCellCfg{
							{Value: "alpha"},
							{Value: "12"},
						}},
					},
				})
			},
		},
		{
			// The same table from RawData. Its header takes
			// TextStyleHead like the case above, so both record the
			// same commands.
			name: "table_raw_data",
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID: "tbl",
					RawData: [][]string{
						{"Name", "Size"},
						{"alpha", "12"},
					},
				})
			},
		},
		{
			// Row header column (issue #1156): the corner on the
			// header row, the current-row marker on row 1, and the
			// selection wash under it. Cell borders show that the
			// header cell lines up with the data cells.
			// The first column takes the width the columns leave
			// free (#1744).
			name: "table_flex",
			build: func(w *Window) View {
				return Table(TableCfg{
					ID:          "tbl",
					ColumnFlex:  []float32{1},
					BorderStyle: TableBorderAll,
					SizeBorder:  1,
					RawData: [][]string{
						{"Name", "Size"},
						{"alpha", "12"},
						{"beta", "7"},
					},
				})
			},
		},
		{
			name: "table_row_header",
			build: func(w *Window) View {
				StateMap[string, int](w, nsTableFocus, capModerate).
					Set("tbl", 1)
				return Table(TableCfg{
					ID:          "tbl",
					RowHeader:   true,
					MultiSelect: true,
					BorderStyle: TableBorderAll,
					SizeBorder:  1,
					Selected:    map[int]bool{1: true},
					OnSelect:    func(map[int]bool, int, EventCtx) {},
					RawData: [][]string{
						{"Name", "Size"},
						{"alpha", "12"},
						{"beta", "7"},
					},
				})
			},
		},
		{
			// Carries a disabled tab, which is one of the two
			// themed textStyleDisabled sites (audit §1).
			name: "tab_control",
			build: func(_ *Window) View {
				return TabControl(TabControlCfg{
					ID:       "tabs",
					Selected: "a",
					Items: []TabItemCfg{
						{ID: "a", Label: "First"},
						{ID: "b", Label: "Second"},
						{ID: "c", Label: "Third", Disabled: true},
					},
				})
			},
		},
		{
			// TabBar is the strip alone, on the tab control's theme values.
			name:  "tab_bar",
			build: goldenTabBar,
		},
		{
			// The bar is one tab stop, so the strip carries the focus ring.
			name:    "tab_bar_focused",
			build:   goldenTabBar,
			focusID: "tabs",
		},
		{
			name: "tab_bar_lifted",
			build: func(_ *Window) View {
				return goldenVariantTabs(TabLifted)
			},
		},
		{
			name:    "tab_bar_sides",
			build:   func(_ *Window) View { return goldenSideTabs(TabUnderline) },
			focusID: "tabs",
		},
		{
			name:  "tab_bar_sides_lifted",
			build: func(_ *Window) View { return goldenSideTabs(TabLifted) },
		},
		{
			name: "tab_bar_boxed",
			build: func(_ *Window) View {
				return goldenVariantTabs(TabBoxed)
			},
		},
		{
			name: "tab_bar_equal",
			build: func(_ *Window) View {
				return goldenWidthTabs(TabWidthEqual)
			},
		},
		{
			name: "tab_bar_stretch",
			build: func(_ *Window) View {
				return goldenWidthTabs(TabWidthStretch)
			},
		},
		{
			name: "tab_bar_menu",
			build: func(_ *Window) View {
				return goldenOverflowTabs(TabMenu)
			},
		},
		{
			name: "tab_bar_shrink",
			build: func(_ *Window) View {
				return goldenOverflowTabs(TabShrink)
			},
		},
		{
			// The selected tab under the pointer. Before #741 a
			// selected tab painted ColorsTab.Selected in every fill
			// slot and showed no hover; pick now moves it one OKLCH
			// lightness step. The point is inside the first tab
			// (xy=16,16 wh=56,33.6 in tab_control.*.golden).
			name:   "tab_control_selected_hover",
			build:  goldenSelectedTabs,
			hoverX: 40, hoverY: 30,
		},
		{
			// The selected tab with keyboard focus: the fill stays
			// Selected and the border takes the focus color, because
			// selection does not change the border rule (#741).
			name:    "tab_control_selected_focused",
			build:   goldenSelectedTabs,
			focusID: "tabs:tab:a",
		},
		{
			// Input group (issue #820): one outer border, dividers at
			// the seams, segments with no border or radius, the addon
			// on the panel fill, the stencil clip inset by the border.
			name:  "input_group",
			build: goldenInputGroup,
		},
		{
			// Focus on a segment lights the group: focus border and
			// ring on the group, no ring on the segment.
			name:    "input_group_focused",
			build:   goldenInputGroup,
			focusID: "grp:user",
		},
		{
			name: "input_group_disabled",
			build: func(_ *Window) View {
				return InputGroup(InputGroupCfg{
					ID: "grp", Disabled: true,
					Segments: goldenInputGroupSegments(),
				})
			},
		},
		{
			// The inset pill (issue #600): sunken track, raised pill
			// on the selected segment, a divider only between two
			// unselected segments, a disabled segment in the
			// themed disabled text.
			name:  "segmented",
			build: goldenSegmented,
		},
		{
			// Focus sits on the track, never on a segment: the ring
			// goes round the whole control.
			name:    "segmented_focus",
			build:   goldenSegmented,
			focusID: "seg",
		},
		{
			// An unselected segment under the pointer tints like a
			// ghost button. The point is inside "Day" (xy=18,18
			// wh=45.2,25.6 in segmented.*.golden).
			name:   "segmented_hover",
			build:  goldenSegmented,
			hoverX: 40, hoverY: 30,
		},
		{
			name:   "segmented_hover_pressed",
			build:  goldenSegmented,
			hoverX: 40, hoverY: 30,
			mousePressed: true,
		},
		{
			// The pill under the pointer moves one OKLCH step off
			// Selected, as a selected tab does (#741). The point is
			// inside "Week" (xy=64.2,18 wh=53.6,25.6).
			name:   "segmented_selected_hover",
			build:  goldenSegmented,
			hoverX: 90, hoverY: 30,
		},
		{
			name: "segmented_disabled",
			build: func(_ *Window) View {
				return SegmentedControl(SegmentedControlCfg{
					ID: "seg", Value: "Day", Disabled: true,
					Items: []string{"Day", "Week", "Month"},
				})
			},
		},
		{
			// FillFit: the control spans the root and every segment
			// takes the same width whatever its label.
			name: "segmented_fill",
			build: func(_ *Window) View {
				return SegmentedControl(SegmentedControlCfg{
					ID: "seg", Value: "b", Sizing: FillFit,
					Items: []string{"a", "b", "a longer label"},
				})
			},
		},
		{
			// Icon-only and icon-with-label segments.
			name: "segmented_icon",
			build: func(_ *Window) View {
				return SegmentedControl(SegmentedControlCfg{
					ID: "seg", Value: "list",
					Options: []SegmentOption{
						{Icon: IconListBullet, Value: "list"},
						{Icon: IconTable, Value: "table"},
						{Icon: IconCalendar, Label: "Calendar", Value: "cal"},
					},
				})
			},
		},
		{
			// Carries both the disabled crumb and the separator,
			// the other two themed alphas.
			name: "breadcrumb",
			build: func(_ *Window) View {
				return Breadcrumb(BreadcrumbCfg{
					ID:       "bc",
					Selected: "c",
					Items: []BreadcrumbItemCfg{
						{ID: "a", Label: "Home"},
						{ID: "b", Label: "Docs", Disabled: true},
						{ID: "c", Label: "Page"},
					},
				})
			},
		},
		{
			// The new Label field. A labelled Input must differ from
			// the unlabelled one by exactly a label Text plus the
			// stack it sits in -- the field itself must not move
			// relative to its own box (issue #335, audit section 3).
			name: "input_labelled",
			build: func(_ *Window) View {
				return Input(InputCfg{
					ID:    "in",
					Text:  "typed value",
					Label: "Full name",
				})
			},
		},
		{
			// Same label convention on a different control: the two
			// recordings are what prove there is one convention and
			// not two implementations.
			name: "select_labelled",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:       "sel",
					Items:    []string{"alpha", "beta"},
					Selected: []string{"beta"},
					Label:    "Variant",
				})
			},
		},
		{
			// The regression pin for the labelledField sizing bug:
			// the wrapper Column hardcoded FitFit, so a FillFit
			// field inside a label stack shrink-wrapped its text
			// and no labelled field in any app could fill its row.
			// Both fields must span half the row here.
			//
			// MinWidth is stated on purpose, so this case pins the
			// width pass-through and not the field floor -- the
			// plain `input` and `select` cases pin that.
			name: "form_row_labelled",
			build: func(_ *Window) View {
				return Row(ContainerCfg{
					Sizing:  FillFit,
					Spacing: SpacingSmall,
					Content: []View{
						Input(InputCfg{
							ID:       "fn",
							Label:    "First",
							Text:     "Mike",
							Sizing:   FillFit,
							MinWidth: 40,
						}),
						Select(SelectCfg{
							ID:       "role",
							Label:    "Role",
							Items:    []string{"admin", "user"},
							Selected: []string{"user"},
							Sizing:   FillFit,
							MinWidth: 40,
						}),
					},
				})
			},
		},
		{
			// The three boolean controls each spelled their trailing
			// label differently; only Radio left a gap. Recording all
			// three is what makes "one convention" checkable.
			name: "boolean_labels",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Content: []View{
						Switch(SwitchCfg{ID: "sw", Label: "Enabled"}),
						Checkbox(CheckboxCfg{ID: "tg", Label: "Enabled"}),
						Radio(RadioCfg{ID: "rd", Label: "Enabled"}),
					},
				})
			},
		},
		{
			name: "color_fields",
			build: func(_ *Window) View {
				return ColorFields(ColorFieldsCfg{
					ID:    "cf",
					Value: goldenHSLA,
				})
			},
		},
		{
			// The HSL variant is where the shrunk, dimmed channel
			// labels appear — the case that prompted #335.
			name: "color_fields_hsl",
			build: func(_ *Window) View {
				return ColorFields(ColorFieldsCfg{
					ID:      "cf",
					Value:   goldenHSLA,
					ShowHSL: true,
				})
			},
		},
		{
			name: "color_plane",
			build: func(_ *Window) View {
				return ColorPlane(ColorPlaneCfg{
					ID:    "cp",
					Value: goldenHSLA,
				})
			},
		},
		{
			// The plane had no focus indication at all. The ring is
			// painted from AmendLayout rather than reserved as a
			// border, so this golden must show a stroke appearing
			// while the gradient image stays at the same xy as the
			// resting case — a shifted image means the ring went
			// back to insetting content (issue #335).
			name:    "color_plane_focused",
			focusID: "cp",
			build: func(_ *Window) View {
				return ColorPlane(ColorPlaneCfg{
					ID:    "cp",
					Value: goldenHSLA,
				})
			},
		},
		// --- Disabled-text sweep (issue #341) ---
		//
		// One case per text-bearing widget that can be disabled.
		// Before the fix, every disabled text command here renders
		// at alpha 127 (#7f) on both themes — dimAlpha halving the
		// color instead of the theme's TextStyleDisabled (128 dark,
		// 149 light). The fix moves the dark recording to #80 and
		// the light recording to #95; a case whose text does not
		// move was never reaching dimAlpha and is not part of the
		// sweep.
		{
			name: "select_disabled",
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:       "sel",
					Items:    []string{"alpha", "beta"},
					Selected: []string{"beta"},
					Disabled: true,
				})
			},
		},
		{
			// The field has no hover pass of its own; a disabled
			// field under the pointer keeps its resting appearance.
			name:   "select_disabled_hover",
			hoverX: 60, hoverY: 30,
			hoverInert: true,
			build: func(_ *Window) View {
				return Select(SelectCfg{
					ID:       "sel",
					Items:    []string{"alpha", "beta"},
					Selected: []string{"beta"},
					Disabled: true,
				})
			},
		},
		{
			name: "combobox_disabled",
			build: func(_ *Window) View {
				return Combobox(ComboboxCfg{
					ID:       "cb",
					Items:    []string{"alpha", "beta"},
					Value:    "alpha",
					Disabled: true,
				})
			},
		},
		{
			// The field has no hover pass of its own; a disabled
			// field under the pointer keeps its resting appearance.
			name:   "combobox_disabled_hover",
			hoverX: 60, hoverY: 30,
			hoverInert: true,
			build: func(_ *Window) View {
				return Combobox(ComboboxCfg{
					ID:       "cb",
					Items:    []string{"alpha", "beta"},
					Value:    "alpha",
					Disabled: true,
				})
			},
		},
		{
			name: "listbox_disabled",
			build: func(_ *Window) View {
				return Listbox(ListboxCfg{
					ID:          "lb",
					Items:       []string{"one", "two", "three"},
					SelectedIDs: []string{"two"},
					Disabled:    true,
				})
			},
		},
		{
			// Arrow-key stepping (#503) changes no pixel by itself, but
			// it makes the field interactive, so both the resting and
			// focused appearances are now worth pinning.
			name: "numericinput",
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:      "num",
					Text:    "42.5",
					StepCfg: NumericStepCfg{Step: 1, ShowButtons: true},
				})
			},
		},
		{
			name: "numericinput_focused",
			// The inner field is the tab stop; the wrapper is
			// structural, so focus lives on "num:field".
			focusID: ScopeID("num", "field"),
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:      "num",
					Text:    "42.5",
					StepCfg: NumericStepCfg{Step: 1, ShowButtons: true},
				})
			},
		},
		{
			name: "numericinput_disabled",
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:       "num",
					Text:     "42.5",
					Disabled: true,
				})
			},
		},
		{
			name:   "numericinput_hover",
			hoverX: 60, hoverY: 30,
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:   "num",
					Text: "42.5",
				})
			},
		},
		{
			name:   "numericinput_hover_pressed",
			hoverX: 60, hoverY: 30,
			mousePressed: true,
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:   "num",
					Text: "42.5",
				})
			},
		},
		{
			// Focused wrapper under the pointer: the fill follows
			// the pointer while the border keeps saying "focused".
			name:    "numericinput_focus_hover",
			focusID: ScopeID("num", "field"),
			hoverX:  60, hoverY: 30,
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:   "num",
					Text: "42.5",
				})
			},
		},
		{
			name:   "numericinput_disabled_hover",
			hoverX: 60, hoverY: 30,
			hoverInert: true,
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{
					ID:       "num",
					Text:     "42.5",
					Disabled: true,
				})
			},
		},
		{
			name: "inputdate_disabled",
			build: func(_ *Window) View {
				return InputDate(InputDateCfg{
					ID:       "id",
					Date:     time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
					Disabled: true,
				})
			},
		},
		{
			name: "datepicker_disabled",
			build: func(_ *Window) View {
				return DatePicker(DatePickerCfg{
					ID:       "dp",
					Dates:    []time.Time{time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)},
					Disabled: true,
				})
			},
		},
		{
			// Focused header button (#718): the month label is a
			// ghost button, so this pins its focus ring without
			// the old focused-button fill.
			name:    "datepicker_focused",
			focusID: ScopeID("dp", "month"),
			build: func(_ *Window) View {
				return DatePicker(DatePickerCfg{
					ID:    "dp",
					Dates: []time.Time{time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)},
				})
			},
		},
		{
			name: "button_disabled",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID:       "btn",
					Disabled: true,
					Content:  []View{Text(TextCfg{Text: "Save"})},
				})
			},
		},
		{
			name: "boolean_labels_disabled",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Content: []View{
						Switch(SwitchCfg{ID: "sw", Label: "Enabled", Disabled: true}),
						Checkbox(CheckboxCfg{ID: "tg", Label: "Enabled", Disabled: true}),
						Radio(RadioCfg{ID: "rd", Label: "Enabled", Disabled: true}),
					},
				})
			},
		},
		{
			name: "tree_disabled",
			build: func(_ *Window) View {
				return Tree(TreeCfg{
					ID:       "tr",
					Disabled: true,
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha"},
						{ID: "b", Text: "Beta"},
					},
				})
			},
		},
		{
			// Hovered row takes the hover fill even when it is the
			// focused row — the fill follows the pointer (#690).
			name:   "tree_hover",
			hoverX: 60, hoverY: 25,
			build: func(_ *Window) View {
				return Tree(TreeCfg{
					ID: "tr",
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha"},
						{ID: "b", Text: "Beta"},
					},
					OnSelect: func(string, EventCtx) {},
				})
			},
		},
		{
			name:   "tree_hover_pressed",
			hoverX: 60, hoverY: 25,
			mousePressed: true,
			build: func(_ *Window) View {
				return Tree(TreeCfg{
					ID: "tr",
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha"},
						{ID: "b", Text: "Beta"},
					},
					OnSelect: func(string, EventCtx) {},
				})
			},
		},
		{
			name:   "tree_disabled_hover",
			hoverX: 60, hoverY: 25,
			hoverInert: true,
			build: func(_ *Window) View {
				return Tree(TreeCfg{
					ID:       "tr",
					Disabled: true,
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha"},
						{ID: "b", Text: "Beta"},
					},
				})
			},
		},
		{
			// The icon font is smaller than the label font. The arrow,
			// icon and label share one vertical center (#1465).
			name: "tree_icons",
			build: func(_ *Window) View {
				return Tree(TreeCfg{
					ID: "tr",
					Nodes: []TreeNodeCfg{
						{ID: "a", Text: "Alpha", Icon: IconFolder, Nodes: []TreeNodeCfg{
							{ID: "a1", Text: "Child"},
						}},
						{ID: "b", Text: "Beta", Icon: IconFolder},
					},
				})
			},
		},
		{
			name: "menubar_disabled",
			build: func(w *Window) View {
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuItemText("f", "File"),
						MenuSubtitle("Grouped"),
					},
				})
			},
		},
		{
			// The bar carries no hover fill of its own; a disabled
			// bar under the pointer keeps its resting appearance.
			name:   "menubar_disabled_hover",
			hoverX: 40, hoverY: 30,
			hoverInert: true,
			build: func(w *Window) View {
				return Menubar(w, MenubarCfg{
					ID:       "mb",
					Disabled: true,
					Items: []MenuItemCfg{
						MenuItemText("f", "File"),
						MenuItemText("e", "Edit"),
					},
				})
			},
		},
		{
			// Disabled items in an open menu: the check mark, the shortcut hint and
			// the submenu arrow all take the disabled look (#1705).
			name:    "menu_open_disabled_item",
			focusID: "mb",
			build: func(w *Window) View {
				StateMap[string, string](w, nsMenu, capModerate).
					Set("mb", "open")
				// Window-scoped, and each case has its own window. The second
				// registration on a later frame fails and changes nothing.
				_ = w.RegisterCommand(Command{
					ID:    "save",
					Label: "Save",
					// No modifier: modifier labels differ by OS, and the golden must not.
					Shortcut: Shortcut{Key: KeyF5},
					Execute:  func(*Event, *Window) {},
				})
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuSubmenu("file", "File", []MenuItemCfg{
							MenuItemText("open", "Open"),
							{ID: "save", CommandID: "save", Disabled: true},
							{ID: "wrap", Text: "Wrap", Disabled: true,
								Check: MenuCheckCheckbox, Checked: true},
							{ID: "recent", Text: "Recent", Disabled: true,
								Submenu: []MenuItemCfg{MenuItemText("r1", "One")}},
						}),
					},
				})
			},
		},
		{
			// Item icons share a column after the check gutter: an item with no
			// icon keeps it empty, a checked item draws both, and a disabled
			// and a selected item recolor theirs (#1745).
			name:    "menu_open_icons",
			focusID: "mb",
			build: func(w *Window) View {
				sm := StateMap[string, string](w, nsMenu, capModerate)
				// Focus keeps a selection the test sets; "file" opens the pane.
				if _, ok := sm.Get("mb"); !ok {
					sm.Set("mb", "selected")
				}
				icon := IconCfg{Glyph: IconPalette}
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuSubmenu("file", "File", []MenuItemCfg{
							{ID: "selected", Text: "Selected", Icon: icon},
							MenuItemText("none", "No icon"),
							{ID: "wrap", Text: "Wrap", Icon: icon,
								Check: MenuCheckCheckbox, Checked: true},
							{ID: "off", Text: "Disabled", Icon: icon,
								Disabled: true},
							{ID: "more", Text: "Copy", Icon: icon,
								Submenu: []MenuItemCfg{MenuItemText("r1", "One")}},
						}),
					},
				})
			},
		},
		{
			// An open menu, which is where the choice of band shows:
			// items stack at a regular pitch, so a descending label and
			// a cap-only one must record the same offset from their own
			// row. The cap band gives that; measuring each run would
			// move "Paste" down and leave the descending "Copy" where
			// it was, skewing the pitch between them (issue #346).
			name:    "menu_open_descender",
			focusID: "mb",
			build: func(w *Window) View {
				// Menu selection lives in nsMenu keyed by the menubar's
				// ID; setting it is what opens the menu for one frame.
				StateMap[string, string](w, nsMenu, capModerate).
					Set("mb", "edit")
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuSubmenu("edit", "Edit", []MenuItemCfg{
							MenuItemText("copy", "Copy"),
							MenuItemText("paste", "Paste"),
						}),
					},
				})
			},
		},
		{
			// A nested submenu item shows its arrow flush right on the
			// item's own row, after the Fill spacer, and never wraps
			// onto a second line (issue #1443).
			name:    "menu_nested_arrow",
			focusID: "mb",
			build: func(w *Window) View {
				StateMap[string, string](w, nsMenu, capModerate).
					Set("mb", "more")
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuSubmenu("edit", "Edit", []MenuItemCfg{
							MenuItemText("copy", "Copy"),
							MenuSubmenu("more", "More actions", []MenuItemCfg{
								MenuItemText("a", "Alpha"),
							}),
						}),
					},
				})
			},
		},
		{
			// A titled container with no explicit colors resolves the
			// group-box ink and the hairline border, so the box reads
			// on both polarities where the hairline wash alone does
			// not (visual-refresh §4.1 keeps the wash for filled
			// controls). The disabled case below pins the
			// explicit-color path.
			name: "container_title",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Title: "Group",
				})
			},
		},
		{
			// The group-box title is the one text path dimmed twice:
			// addGroupBoxTitle halves at generation and renderText
			// halves the stamp again. Before the fix the title
			// records at ~63, a full stop under every other widget.
			name: "container_title_disabled",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Title:       "Group",
					ColorBorder: Hex(0x4a6b8a),
					Disabled:    true,
				})
			},
		},
		{
			// ContainerCfg.TitleCorner: top end.
			name: "container_title_top_end",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Title:       "Group",
					TitleCorner: TitleTopEnd,
					Width:       200,
					Height:      80,
					Sizing:      FixedFixed,
				})
			},
		},
		{
			// ContainerCfg.TitleCorner: bottom start.
			name: "container_title_bottom_start",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Title:       "Group",
					TitleCorner: TitleBottomStart,
					Width:       200,
					Height:      80,
					Sizing:      FixedFixed,
				})
			},
		},
		{
			// ContainerCfg.TitleCorner: bottom end.
			name: "container_title_bottom_end",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Title:       "Group",
					TitleCorner: TitleBottomEnd,
					Width:       200,
					Height:      80,
					Sizing:      FixedFixed,
				})
			},
		},
		{
			name: "text_disabled",
			build: func(_ *Window) View {
				return Text(TextCfg{
					Text:     "quiet",
					Disabled: true,
				})
			},
		},
		// The optical-centring cases (issue #346). Both widgets render
		// digits the widget owns, so both take the correction, and both
		// exist to make the ~0.09em downward shift of the text command a
		// reviewable diff rather than something only a screenshot would
		// catch.
		//
		// TextMeasurer is nil here, so what these pin is the fallback
		// ratio path, not the per-face measurement: that the correction
		// happens and by how much, not what a given font measures.
		{
			name: "badge",
			build: func(_ *Window) View {
				return Badge(BadgeCfg{Label: "128"})
			},
		},
		{
			// Max forces the "+" form, the widest label a badge
			// produces and still descender-free.
			name: "badge_capped",
			build: func(_ *Window) View {
				return Badge(BadgeCfg{Label: "250", Max: 99})
			},
		},
		{
			// The counter-case: a label that paints below the baseline
			// keeps metric centring, because it already sits low. If
			// this one ever moves, the correction has stopped asking
			// what the run actually does.
			name: "badge_descender",
			build: func(_ *Window) View {
				return Badge(BadgeCfg{Label: "gypsy"})
			},
		},
		{
			// The tinted form (#1719): the four status variants and one
			// caller color.
			name: "badge_tinted",
			build: func(_ *Window) View {
				tinted := func(label string, v BadgeVariant, c Color) View {
					return Badge(BadgeCfg{
						Label: label, Variant: v, Color: c,
						Fill: BadgeFillTinted,
					})
				}
				return Row(ContainerCfg{SizeBorder: NoBorder, Content: []View{
					tinted("Open", BadgeInfo, Color{}),
					tinted("Paid", BadgeSuccess, Color{}),
					tinted("Due", BadgeWarning, Color{}),
					tinted("Failed", BadgeError, Color{}),
					tinted("Draft", BadgeDefault, RGB(140, 80, 200)),
				}})
			},
		},
		{
			// The border (#1746): solid, the four tinted variants and a
			// caller's border color.
			name: "badge_border",
			build: func(_ *Window) View {
				bordered := func(cfg BadgeCfg) View {
					cfg.SizeBorder = BorderPx(1)
					return Badge(cfg)
				}
				tinted := func(label string, v BadgeVariant) View {
					return bordered(BadgeCfg{
						Label: label, Variant: v, Fill: BadgeFillTinted,
					})
				}
				return Row(ContainerCfg{SizeBorder: NoBorder, Content: []View{
					bordered(BadgeCfg{Label: "128"}),
					tinted("Open", BadgeInfo),
					tinted("Paid", BadgeSuccess),
					tinted("Due", BadgeWarning),
					tinted("Failed", BadgeError),
					bordered(BadgeCfg{Label: "Own", ColorBorder: RGB(140, 80, 200)}),
				}})
			},
		},
		{
			name: "badge_dot_border",
			build: func(_ *Window) View {
				return Badge(BadgeCfg{
					Dot: true, DotSize: SomeF(12), Variant: BadgeSuccess,
					SizeBorder: BorderPx(2),
				})
			},
		},
		{
			// Stack (#1071): a Fill background layer under a centered
			// button. Pins the draw order (background first) and that the
			// top layer is centered over the content box, not placed after
			// the background.
			name: "stack",
			build: func(_ *Window) View {
				return Stack(ContainerCfg{
					Sizing: FixedFixed, Width: 200, Height: 120,
					HAlign: HAlignCenter, VAlign: VAlignMiddle,
					Content: []View{
						Column(ContainerCfg{
							Sizing: FillFill, Color: RGB(40, 90, 160),
							SizeBorder: NoBorder,
						}),
						Button(ButtonCfg{
							ID: "play", Content: []View{Text(TextCfg{Text: "Play"})},
						}),
					},
				})
			},
		},
		{
			// Enabled and disabled buttons must take the same
			// correction: buttonAmendLayout returns early for a
			// disabled button, so the label would otherwise sit a
			// pixel above its enabled neighbour. button_disabled is
			// the other half of this pair.
			name: "button",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID:      "btn",
					Content: []View{Text(TextCfg{Text: "Save"})},
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			// Focused after a press: no ring (#1720).
			name:    "button_pointer_focused",
			focusID: "btn",
			build: func(w *Window) View {
				w.viewState.pointerInput = true
				return Button(ButtonCfg{
					ID:      "btn",
					Content: []View{Text(TextCfg{Text: "Save"})},
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			// The closed picker button with keyboard focus.
			name:    "theme_picker_focused",
			focusID: "th",
			build: func(_ *Window) View {
				return ThemePicker(ThemePickerCfg{ID: "th", Focusable: true})
			},
		},
		{
			name:    "toggle_pointer_focused",
			focusID: "tg",
			build: func(w *Window) View {
				w.viewState.pointerInput = true
				return Toggle(CheckboxCfg{ID: "tg", Label: "Wrap",
					OnClick: func(EventCtx) {}})
			},
		},
		{
			// A text field keeps its ring after a press.
			name:    "input_pointer_focused",
			focusID: "in",
			build: func(w *Window) View {
				w.viewState.pointerInput = true
				return Input(InputCfg{ID: "in", Text: "typed value"})
			},
		},
		{
			// Focused and held by Space: the click color replaces the
			// focus color, as a held mouse button does (#658).
			name:       "button_space_pressed",
			focusID:    "btn",
			keyPressID: "btn",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID:      "btn",
					Content: []View{Text(TextCfg{Text: "Save"})},
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			// A hold button 40% filled: the fill color left of a
			// hard edge, the pressed color right of it. The hold state is
			// set in the build because there is no pointer to drive it.
			name: "button_hold_fill",
			build: func(w *Window) View {
				w.viewState.hold = holdState{id: "btn", progress: 0.4}
				return Button(ButtonCfg{
					ID:           "btn",
					Variant:      ButtonDanger,
					Label:        "Hold to delete",
					HoldDuration: time.Second,
					OnClick:      func(EventCtx) {},
				})
			},
		},
		{
			// The same button draining after an early release: the fill
			// is shorter and nothing has fired.
			name: "button_hold_drain",
			build: func(w *Window) View {
				w.viewState.hold = holdState{
					id: "btn", progress: 0.15, draining: true}
				return Button(ButtonCfg{
					ID:           "btn",
					Variant:      ButtonDanger,
					Label:        "Hold to delete",
					HoldDuration: time.Second,
					OnClick:      func(EventCtx) {},
				})
			},
		},
		{
			// A descending label takes the same offset as a cap-only
			// one: a button is a control whose text is a label, and a
			// row of them must agree. This records level with `button`
			// (issue #346); measuring the run would leave this one
			// behind.
			name: "button_descender",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID:      "btn",
					Content: []View{Text(TextCfg{Text: "Apply gypsy"})},
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			// The two editable fields whose mask constrains the
			// alphabet, so they take the content-free correction while
			// the plain `input` case above must stay put. That pairing
			// is the rule: `input` moving is the regression to watch
			// for, not these two.
			name: "numeric_input",
			build: func(_ *Window) View {
				return NumericInput(NumericInputCfg{ID: "num", Text: "42.5"})
			},
		},
		{
			name: "input_date",
			build: func(_ *Window) View {
				return InputDate(InputDateCfg{
					ID:   "id",
					Date: time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
				})
			},
		},
		{
			// Same date as `input_date` above, drawn through a
			// caller-supplied DateFormat. The pairing is the point:
			// this case shows the dotted day-first spelling while
			// `input_date` must stay on the locale's (issue #578).
			name: "input_date_format",
			build: func(_ *Window) View {
				return InputDate(InputDateCfg{
					ID:         "id",
					DateFormat: "DD.MM.YYYY",
					Date:       time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC),
				})
			},
		},
		{
			name: "progress_bar",
			build: func(_ *Window) View {
				return ProgressBar(ProgressBarCfg{
					ID:       "pb",
					Percent:  0.42,
					TextShow: true,
				})
			},
		},
		{
			// The widget itself is enabled; a disabled ancestor does
			// the stamping via layoutDisables. This is the case the
			// per-widget sweep could not reach — a widget themes its
			// own disabled state, but cannot know about an ancestor's
			// at generation time. The renderer's role read covers it.
			name: "disabled_ancestor",
			build: func(_ *Window) View {
				return Column(ContainerCfg{
					Disabled: true,
					Content: []View{
						Input(InputCfg{ID: "in", Text: "typed value"}),
					},
				})
			},
		},
		// --- ColorSet migration (issue #342) ---
		//
		// The eleven flat-Color* widgets gain a Colors ColorSet that
		// folds through applyTo into their flat fields. The migration
		// must not move a pixel: these four widgets had no recording
		// before, so the no-diff criterion could not see them. Each
		// case is recorded pre-migration behavior and must hold
		// across the refactor.
		{
			name: "slider",
			build: func(_ *Window) View {
				return Slider(SliderCfg{ID: "sl", Value: 40})
			},
		},
		{
			// Hover tints the track border; the fill stays resting.
			name:   "slider_hover",
			hoverX: 35, hoverY: 23,
			build: func(_ *Window) View {
				return Slider(SliderCfg{ID: "sl", Value: 40})
			},
		},
		{
			name:   "slider_disabled_hover",
			hoverX: 35, hoverY: 23,
			hoverInert: true,
			build: func(_ *Window) View {
				return Slider(SliderCfg{ID: "sl", Value: 40, Disabled: true})
			},
		},
		{
			// Focused: the ring lands on the thumb, not around the
			// control (#1577). The recording pins the shadow's bounds
			// to the thumb's position along the track.
			name:    "slider_focus",
			focusID: "sl",
			build: func(_ *Window) View {
				return Slider(SliderCfg{ID: "sl", Value: 40})
			},
		},
		{
			name: "expand_panel",
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:      "ep",
					Head:    Text(TextCfg{Text: "Details"}),
					Content: Text(TextCfg{Text: "content"}),
					Open:    true,
				})
			},
		},
		{
			// Focused header: the ring that lands on the header row
			// when it joins the tab order (issue #345). The header is
			// scoped under the panel, hence the ep:head focus ID.
			name:    "expand_panel_focused",
			focusID: "ep:head",
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:      "ep",
					Head:    Text(TextCfg{Text: "Details"}),
					Content: Text(TextCfg{Text: "content"}),
					Open:    true,
				})
			},
		},
		{
			// Hovered header takes the hover fill; release falls
			// back to it after a press takes the click color.
			name:   "expand_panel_hover",
			hoverX: 150, hoverY: 35,
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:      "ep",
					Head:    Text(TextCfg{Text: "Details"}),
					Content: Text(TextCfg{Text: "content"}),
					Open:    true,
				})
			},
		},
		{
			name:   "expand_panel_hover_pressed",
			hoverX: 150, hoverY: 35,
			mousePressed: true,
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:      "ep",
					Head:    Text(TextCfg{Text: "Details"}),
					Content: Text(TextCfg{Text: "content"}),
					Open:    true,
				})
			},
		},
		{
			// Focused header under the pointer: the fill follows
			// the pointer while the border keeps saying "focused".
			name:    "expand_panel_focus_hover",
			focusID: "ep:head",
			hoverX:  150, hoverY: 35,
			build: func(_ *Window) View {
				return ExpandPanel(ExpandPanelCfg{
					ID:      "ep",
					Head:    Text(TextCfg{Text: "Details"}),
					Content: Text(TextCfg{Text: "content"}),
					Open:    true,
				})
			},
		},
		{
			// Resting swatch: hairline outline, no ring. The focused
			// case is the contrast that proves the ring replaces the
			// outline on the color layer rather than adding a frame
			// around the box.
			name: "color_swatch",
			build: func(_ *Window) View {
				return ColorSwatch(ColorSwatchCfg{
					ID:    "sw",
					Color: RGBA(80, 120, 200, 128),
				})
			},
		},
		{
			name:    "color_swatch_focused",
			focusID: "sw",
			build: func(_ *Window) View {
				return ColorSwatch(ColorSwatchCfg{
					ID:        "sw",
					Color:     RGBA(80, 120, 200, 128),
					Focusable: true,
				})
			},
		},
		{
			// Focused table: the outer ring plus the active row's
			// hover tint (row 0 by default) are what keyboard
			// navigation looks like before any arrow key is pressed.
			name:    "table_focused",
			focusID: "tbl",
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID:        "tbl",
					Focusable: true,
					Data: []TableRowCfg{
						{Cells: []TableCellCfg{
							{Value: "Name", HeadCell: true},
							{Value: "Size", HeadCell: true},
						}},
						{Cells: []TableCellCfg{
							{Value: "alpha"},
							{Value: "12"},
						}},
						{Cells: []TableCellCfg{
							{Value: "beta"},
							{Value: "9"},
						}},
					},
				})
			},
		},
		{
			// Hovered unselected row takes the hover fill (a
			// selected row under the pointer steps lighter
			// instead — table_selected_hover).
			name:   "table_hover",
			hoverX: 40, hoverY: 48,
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID:       "tbl",
					OnSelect: func(map[int]bool, int, EventCtx) {},
					Data: []TableRowCfg{
						{Cells: []TableCellCfg{
							{Value: "Name", HeadCell: true},
							{Value: "Size", HeadCell: true},
						}},
						{Cells: []TableCellCfg{
							{Value: "alpha"},
							{Value: "12"},
						}},
					},
				})
			},
		},
		{
			// A selected row hovers one OKLCH step lighter than its
			// resting wash (#744). The point lands on the selected
			// alpha row.
			name:   "table_selected_hover",
			hoverX: 40, hoverY: 48,
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID:       "tbl",
					OnSelect: func(map[int]bool, int, EventCtx) {},
					Data: []TableRowCfg{
						{Cells: []TableCellCfg{
							{Value: "Name", HeadCell: true},
							{Value: "Size", HeadCell: true},
						}},
						{Cells: []TableCellCfg{
							{Value: "alpha"},
							{Value: "12"},
						}},
					},
					Selected: map[int]bool{1: true},
				})
			},
		},
		{
			name:   "table_hover_pressed",
			hoverX: 40, hoverY: 48,
			mousePressed: true,
			build: func(_ *Window) View {
				return Table(TableCfg{
					ID:       "tbl",
					OnSelect: func(map[int]bool, int, EventCtx) {},
					Data: []TableRowCfg{
						{Cells: []TableCellCfg{
							{Value: "Name", HeadCell: true},
							{Value: "Size", HeadCell: true},
						}},
						{Cells: []TableCellCfg{
							{Value: "alpha"},
							{Value: "12"},
						}},
					},
				})
			},
		},
		{
			name: "context_menu",
			build: func(w *Window) View {
				return ContextMenu(w, ContextMenuCfg{
					ID: "cm",
					Content: []View{
						Button(ButtonCfg{
							ID:      "cm_btn",
							Content: []View{Text(TextCfg{Text: "Target"})},
						}),
					},
					Items: []MenuItemCfg{
						MenuItemText("open", "Open"),
						MenuItemText("save", "Save"),
					},
				})
			},
		},
		{
			// The built-in Input context menu, open over a field with a
			// selection and an empty clipboard: Paste records disabled
			// (#1151). The state is seeded rather than driven by a right
			// press, so the case pins the menu's look and nothing else.
			name:    "input_context_menu",
			focusID: inputMenuFocusID,
			build: func(w *Window) View {
				w.viewState.inputMenu = inputMenuState{
					hcfg:         &inputHandlerCfg{},
					owner:        "name",
					x:            40,
					y:            30,
					canCut:       true,
					canCopy:      true,
					canSelectAll: true,
					open:         true,
				}
				return Input(InputCfg{ID: "name", Text: "hello world"})
			},
		},
		{
			// A variable-height virtualized list, scrolled into the
			// middle so both spacers and the row window are recorded.
			// This is the pixel-level guard on the spacer arithmetic:
			// a leading spacer sized from the wrong prefix moves every
			// row, and reading GenerateLayout would not show it —
			// spacer heights only become geometry after arrange.
			name: "virtual_list",
			build: func(w *Window) View {
				const id = "vl"
				rowH := func(i int, _ float32) float32 {
					if i%3 == 0 {
						return 44
					}
					return 22
				}
				// Fixed offset rather than a driven scroll: a golden
				// pins appearance, and an offset set here is the same
				// every run.
				w.scrollY().Set(id, -300)
				return VirtualList(VirtualListCfg{
					ID:         id,
					ItemCount:  400,
					Height:     160,
					Sizing:     FillFixed,
					OverscanPx: 20,
					ItemHeight: rowH,
					ItemView: func(i int, _ float32) View {
						return Column(ContainerCfg{
							ID:         ScopeIDN(id, "row", i),
							Height:     rowH(i, 0),
							Sizing:     FillFixed,
							SizeBorder: NoBorder,
							Content: []View{Text(TextCfg{
								Text: "row " + itoa(i),
							})},
						})
					},
				})
			},
		},
		{
			// Hover belongs to the caller-built rows, not the list
			// (#717); a disabled list under the pointer keeps
			// resting colors.
			name:   "virtual_list_disabled_hover",
			hoverX: 100, hoverY: 60,
			hoverInert: true,
			build: func(w *Window) View {
				const id = "vl"
				rowH := func(i int, _ float32) float32 {
					if i%3 == 0 {
						return 44
					}
					return 22
				}
				w.scrollY().Set(id, -300)
				return VirtualList(VirtualListCfg{
					ID:         id,
					ItemCount:  400,
					Height:     160,
					Sizing:     FillFixed,
					OverscanPx: 20,
					Disabled:   true,
					ItemHeight: rowH,
					ItemView: func(i int, _ float32) View {
						return Column(ContainerCfg{
							ID:         ScopeIDN(id, "row", i),
							Height:     rowH(i, 0),
							Sizing:     FillFixed,
							SizeBorder: NoBorder,
							Content: []View{Text(TextCfg{
								Text: "row " + itoa(i),
							})},
						})
					},
				})
			},
		},
		{
			// The resting menubar: only menubar_disabled exists today,
			// which cannot see a change to the resting colors.
			name: "menubar",
			build: func(w *Window) View {
				return Menubar(w, MenubarCfg{
					ID: "mb",
					Items: []MenuItemCfg{
						MenuItemText("f", "File"),
						MenuItemText("e", "Edit"),
					},
				})
			},
		},
		{
			// A Fit-width wrap resolves against its nearest definite
			// ancestor (issue #379): this records wrapped rows at the
			// window width, not one unwrapped row at the content sum.
			// 3 chips of 80 + 2 gaps of 4 fit in the 320 window; a
			// regression to the unconstrained sum would record a single
			// row of 12 chips at 1004px.
			name: "wrap_fit",
			build: func(_ *Window) View {
				chips := make([]View, 12)
				for i := range chips {
					chips[i] = Column(ContainerCfg{
						ID:         "chip-" + itoa(i),
						Sizing:     FixedFixed,
						Width:      80,
						Height:     40,
						SizeBorder: NoBorder,
						Color:      RGBA(180, 190, 200, 255),
					})
				}
				return Wrap(ContainerCfg{
					ID:      "chips",
					Sizing:  FitFit,
					Spacing: SpacingPx(4),
					Content: chips,
				})
			},
		},
		{
			// The four button variants side by side (visual-refresh
			// §10): one Row carrying the hierarchy, so a diff on any
			// variant's fill, label color or geometry lands on this
			// case and nothing else. The row has no ID, so the buttons
			// stay at window scope — the harness focuses by effective
			// ID, and a scoped row would silently miss it. Labels are
			// short: the golden window is 320 wide, and the renderer
			// culls a text that starts past the right edge.
			name:  "button_variants",
			build: buildButtonVariants,
		},
		{
			// The same row focused on the primary: the ring over the
			// accent fill is a state no other case records.
			name:    "button_variants_focused",
			focusID: "~button1",
			build:   buildButtonVariants,
		},
		{
			// The inset focus ring of a button (#1430).
			name:    "button_primary_focus",
			focusID: "btn",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID: "btn", Label: "Save", Variant: ButtonPrimary,
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			name:    "button_default_focus",
			focusID: "btn",
			build: func(_ *Window) View {
				return Button(ButtonCfg{
					ID: "btn", Label: "Save",
					OnClick: func(EventCtx) {},
				})
			},
		},
		{
			// Toggle buttons (#1483): ghost off, ghost on, icon and label
			// on, icon only off. Records the selected fill (the subtle
			// accent) and the icon slot ahead of the label.
			name:  "toggle_button_states",
			build: buildToggleButtonStates,
		},
		{
			// RadioButtonGroup with a title. Pins the group box and the
			// option row output across the ToggleGroup rework (#1483).
			name:    "radio_group_titled",
			focusID: "rg:opt:1",
			build:   buildRadioGroupTitled,
		},
		{
			// ToggleGroup of icon-only toggle buttons (#1483): single
			// select, middle selected, last disabled, Small gap.
			name:  "toggle_group_buttons",
			build: buildToggleGroupButtons,
		},
		{
			// Focus ring on the selected option of a toggle group.
			name:    "toggle_group_buttons_focus",
			focusID: "align:opt:1",
			build:   buildToggleGroupButtons,
		},
		{
			// Titled multi-select checkbox group (#1483).
			name:  "toggle_group_checkboxes",
			build: buildToggleGroupCheckboxes,
		},
		{
			// Focus ring over a selected toggle button.
			name:    "toggle_button_selected_focus",
			focusID: "tb_on",
			build:   buildToggleButtonStates,
		},
		{
			// Selected disc and focus border are both accent; the ring
			// outside the circle is what shows focus (#1430).
			name:    "radio_selected_focus",
			focusID: "rd",
			build:   buildStateRadioSelected,
		},
		{
			// Canvas gradient fills (issue #398). Records both the
			// linear and the radial path, because the two tessellate
			// differently: the linear splits at stop isolines and the
			// radial by edge length. The golden pins the vertex count
			// each pass settles on and both ends of each ramp, so a
			// change to the subdivision heuristics shows as a diff
			// rather than as a screenshot nobody re-takes.
			name:  "canvas_gradient",
			build: buildCanvasGradient,
		},
		{
			// The concentric radial fast path: a ramp centered on the
			// circle it fills, which is emitted as a ring mesh rather
			// than a subdivided fan. Multi-stop and off-[0,1] on
			// purpose — the ring list is where the pad regions inside
			// the first stop and outside the last are decided, and a
			// hard stop (two stops at one position) is the case that
			// must stay a color jump and not a zero-area band.
			name:  "canvas_gradient_rings",
			build: buildCanvasGradientRings,
		},
		{
			// A gradient-filled container with a solid border, and one
			// with a gradient border over a solid fill (issue #589).
			// The border is drawn after the fill, whatever the fill is:
			// the recording pins a Gradient followed by a StrokeRect,
			// and a Rect followed by a GradientBorder.
			name:  "container_fill_border",
			build: buildContainerFillBorder,
		},
		{
			// Caller-supplied per-vertex color (issue #400). The
			// counterpart to canvas_gradient: nothing here is
			// evaluated, so what the golden pins is that the caller's
			// geometry and colors reach the render command untouched
			// and in order, as one batch that never merges with the
			// flat fill drawn after it.
			name:  "canvas_vertex_colors",
			build: buildCanvasVertexColors,
		},
		{
			// The canvas transform stack (issue #474). The transform
			// rides on the command rather than on the vertices, so
			// the triangle fingerprint alone cannot see it — this
			// case is what makes serializeCmd's xform token earn its
			// place. It pins four things at once: that an
			// untransformed batch stays untransformed, that a
			// transform breaks the same-color batch merge, that text
			// and stroke widths take the scale, and that a concentric
			// radial under a non-uniform scale gives up the shader
			// quad for the ring mesh.
			name:  "canvas_transform",
			build: buildCanvasTransform,
		},
		{
			// Canvas image filter (issue #1065). The first and last
			// images draw linear, the middle one nearest inside a
			// Save/Restore, so the case pins both the filter token
			// and that Restore puts linear back.
			name:  "canvas_image_filter",
			build: buildCanvasImageFilter,
		},
		{
			// Image widget filter (issue #1066). The left image keeps
			// the zero Filter and the right sets nearest, so the case
			// pins that only the right command carries filter=nearest.
			name:  "image_filter",
			build: buildImageFilter,
		},
		{
			// ImageCfg.Radius (#1707): the radius rides the RenderImage
			// command, and one past half the shorter side is limited.
			name:  "image_radius",
			build: buildImageRadius,
		},
		{
			// A compact ToggleButton beside a compact Button (#1707):
			// with the same Padding, SizeBorder and Radius the two
			// boxes must match.
			name:  "toggle_button_compact",
			build: buildToggleButtonCompact,
		},
		{
			// ImageCfg.Surface (issue #1168): a surface image draws as a
			// RenderImage that carries the surface instead of a file, with
			// the same filter and opacity handling as any image.
			name:  "pixel_surface",
			build: buildPixelSurface,
		},
		{
			// Shader.Surface (issue #1168): the shader command carries the
			// surface whose planes the backend binds as iChannel0..3.
			name:  "shader_surface",
			build: buildShaderSurface,
		},
		{
			// The markdown block loop (issue #484). The render switch
			// in markdownBuildContent carries cross-block state --
			// pending list items, the blockquote closing spacer, and
			// the rune offsets selection keys on -- none of which any
			// other case reaches. The source ends on a list item so
			// the tail flush is recorded: that flush is what moves
			// when RenderBlock lands, and this recording is the proof
			// the move is behavior-preserving.
			name:  "markdown_blocks",
			build: buildMarkdownBlocks,
		},
		{
			// The same source under a RenderBlock hook (issue #484).
			// Diffed against markdown_blocks it shows exactly what a
			// hook can move: the blockquote becomes a tinted callout
			// container, and everything else -- the heading, the code
			// block, the rule, the list and its tail flush -- is
			// byte-identical, which is what "falls back to the default
			// renderer" has to mean.
			name:  "markdown_callout",
			build: buildMarkdownCallout,
		},
		{
			// A remote and a local image under the default policy
			// (#1105). Both are blocked, so each records the picture
			// icon and its alt text and no image command: the
			// recording proves a blocked image reaches no backend.
			name:  "markdown_blocked_image",
			build: buildMarkdownBlockedImage,
		},
		{
			// GFM task-list items, checked and unchecked (#1254). The
			// box follows the toggle style: edge, inner padding, and a
			// check at text size that keeps a margin inside the border.
			name:  "markdown_task_list",
			build: buildMarkdownTaskList,
		},

		// Interaction-state cases (#690). Every recording above this
		// point leaves the pointer at the origin, so layoutHover fires
		// in none of them and no golden pins a hovered, pressed-by-mouse
		// or disabled-and-hovered appearance. Those are exactly the
		// states one shared picker moves.
		//
		// These files pin the appearance AFTER #690, not before it. The
		// cases were added and recorded against the shipped behavior
		// first, so the precedence change had to land as a diff that was
		// read rather than as silence — button_focus_hover and
		// input_focus_hover were the two that moved, from the focus fill
		// to the hover fill — and were then re-recorded. The evidence was
		// that diff; what survives here is only the new state, so these
		// cases would not have reddened on the change that created them.
		//
		// Coordinates come from each widget's resting recording, not
		// from guesswork: button and input start at (15,15), the
		// boolean controls at (15,15) with a pill or box under 34x20.
		{
			name:   "button_hover",
			hoverX: 40, hoverY: 30,
			build: buildStateButton,
		},
		{
			// ContainerCfg.Hover (#977): gui paints the fill with no
			// OnHover. The box starts at (15,15) like the button.
			name:   "container_hover_style",
			hoverX: 40, hoverY: 30,
			build: func(*Window) View {
				return Row(ContainerCfg{
					ID: "box", Sizing: FixedFixed, Width: 80, Height: 30,
					Color: RGB(60, 60, 60),
					Hover: HoverStyle{
						Color:  RGB(200, 40, 40),
						Cursor: CursorPointingHand,
					},
				})
			},
		},
		{
			// Hover with the left button held: the pressed color wins
			// over the hover color.
			name:   "button_hover_pressed",
			hoverX: 40, hoverY: 30,
			mousePressed: true,
			build:        buildStateButton,
		},
		{
			// Focused and hovered at once. This is the case the
			// precedence decision lives in: the fill follows the
			// pointer while the ring and border keep saying "focused".
			name:    "button_focus_hover",
			focusID: "btn",
			hoverX:  40, hoverY: 30,
			build: buildStateButton,
		},
		{
			// A disabled button under the pointer keeps its resting
			// fill. Four commits fixed this one widget at a time
			// (e5ed61d9, cd9a8842, 6274186c, 89cbf85a) and nothing
			// recorded it.
			name:   "button_disabled_hover",
			hoverX: 40, hoverY: 30,
			hoverInert: true,
			build:      buildStateButtonDisabled,
		},
		{
			name:   "input_hover",
			hoverX: 60, hoverY: 30,
			build: buildStateInput,
		},
		{
			// Held mouse button: the click color replaces the hover
			// color while the button is down (#721).
			name:   "input_hover_pressed",
			hoverX: 60, hoverY: 30,
			mousePressed: true,
			build:        buildStateInput,
		},
		{
			// Input is the control group for the precedence decision:
			// its border carries focus, so the border must survive the
			// pointer even where the fill does not.
			name:    "input_focus_hover",
			focusID: "in",
			hoverX:  60, hoverY: 30,
			build: buildStateInput,
		},
		{
			name:   "input_disabled_hover",
			hoverX: 60, hoverY: 30,
			hoverInert: true,
			build:      buildStateInputDisabled,
		},
		{
			name:  "toggle",
			build: buildStateToggle,
		},
		{
			name:   "toggle_hover",
			hoverX: 25, hoverY: 25,
			build: buildStateToggle,
		},
		{
			name:   "toggle_hover_pressed",
			hoverX: 25, hoverY: 25,
			mousePressed: true,
			build:        buildStateToggle,
		},
		{
			name:    "toggle_focus_hover",
			focusID: "tg",
			hoverX:  25, hoverY: 25,
			build: buildStateToggle,
		},
		{
			name:   "toggle_disabled_hover",
			hoverX: 25, hoverY: 25,
			hoverInert: true,
			build:      buildStateToggleDisabled,
		},
		{
			name:  "switch",
			build: buildStateSwitch,
		},
		{
			name:   "switch_hover",
			hoverX: 25, hoverY: 25,
			build: buildStateSwitch,
		},
		{
			name:   "switch_hover_pressed",
			hoverX: 25, hoverY: 25,
			mousePressed: true,
			build:        buildStateSwitch,
		},
		{
			name:    "switch_focus_hover",
			focusID: "sw",
			hoverX:  25, hoverY: 25,
			build: buildStateSwitch,
		},
		{
			name:   "switch_disabled_hover",
			hoverX: 25, hoverY: 25,
			hoverInert: true,
			build:      buildStateSwitchDisabled,
		},
		{
			name:  "radio",
			build: buildStateRadio,
		},
		{
			// The selected dot is the only thing that tells a radio from
			// a status light, so its geometry and color are recorded.
			name:  "radio_selected",
			build: buildStateRadioSelected,
		},
		{
			// Radio paints every interaction state onto its border,
			// never its fill, so its recordings are the ones that would
			// catch a picker wired to the wrong channel.
			name:   "radio_hover",
			hoverX: 25, hoverY: 25,
			build: buildStateRadio,
		},
		{
			name:   "radio_hover_pressed",
			hoverX: 25, hoverY: 25,
			mousePressed: true,
			build:        buildStateRadio,
		},
		{
			name:    "radio_focus_hover",
			focusID: "rd",
			hoverX:  25, hoverY: 25,
			build: buildStateRadio,
		},
		{
			name:   "radio_disabled_hover",
			hoverX: 25, hoverY: 25,
			hoverInert: true,
			build:      buildStateRadioDisabled,
		},
		{
			// Paused, so the recording pins the still frame:
			// a live orb would record whatever tick the
			// clock happened to land on.
			name:  "thinking_orb_searching",
			build: goldenThinkingOrbSearching,
		},
		{
			name:  "thinking_orb_working_small",
			build: goldenThinkingOrbWorkingSmall,
		},
		{
			// The shimmer is seeded mid-cycle like the
			// text_anim cases; the orb is paused.
			name:  "thinking_orb_label",
			build: goldenThinkingOrbLabel,
		},
		{
			// Connecting is the one design with edge lines. A caller
			// color must tint them too, and its alpha must scale the
			// ink of dots and lines.
			name:  "thinking_orb_connecting_color",
			build: goldenThinkingOrbConnectingColor,
		},
		// The in-window file browser body (#831), without the dialog
		// around it: the dialog frame is the DialogCustom golden's.
		// The cases take a window as wide as the dialog body and tall
		// enough for the rows, the status line and the buttons. The
		// fake folder holds a subfolder, two files and a dotfile, with
		// fixed sizes and dates; home is the folder, so the places row
		// holds one active Home button.
		{
			// Open: ".." under the cursor with the focus ring on it.
			name:  "file_browser_open",
			width: fileBrowserWidth + 40, height: 640,
			build:   goldenFileBrowser(fileBrowserCfg{mode: fileBrowserOpen}),
			focusID: fileBrowserListID,
		},
		{
			// Save: the filter select (two filters), the name field and
			// the overwrite question.
			name:  "file_browser_save_overwrite",
			width: fileBrowserWidth + 40, height: 640,
			build: goldenFileBrowser(fileBrowserCfg{
				mode:             fileBrowserSave,
				defaultName:      "a.txt",
				confirmOverwrite: true,
				filters: []NativeFileFilter{
					{Name: "Text", Extensions: []string{"txt"}},
					{Name: "Markdown", Extensions: []string{"md"}},
				},
			}),
			focusID: fileBrowserNameID,
		},
		{
			// Folder: folders only, and no selected fill.
			name:  "file_browser_folder",
			width: fileBrowserWidth + 40, height: 640,
			build: goldenFileBrowser(fileBrowserCfg{mode: fileBrowserFolder}),
		},
		{
			// Hidden on and the date sort, newest first: the dotfile is
			// listed, and the toolbar shows the toggle and the order.
			name:  "file_browser_hidden_date",
			width: fileBrowserWidth + 40, height: 640,
			build: goldenFileBrowserWith(fileBrowserCfg{mode: fileBrowserOpen}, func(w *Window) {
				w.fileBrowser.showHidden = true
				fileBrowserSetSort(w, fileBrowserSortDate)
			}),
		},
		{
			// A filter that matches nothing: the list is empty and the
			// status line says why.
			name:  "file_browser_no_matches",
			width: fileBrowserWidth + 40, height: 640,
			build: goldenFileBrowserWith(fileBrowserCfg{mode: fileBrowserOpen}, func(w *Window) {
				fileBrowserSetQuery(w, "zzz")
			}),
		},
		{
			// The stock scrollbars: the vertical bar's gutter and
			// thumb, and the horizontal bar hidden with nothing to
			// scroll that way.
			name:  "scroll_column",
			build: goldenScrollColumn,
		},
		{
			// The same column right to left: the vertical bar sits on
			// the left edge, where RTL puts the Padding.Right a
			// container keeps for it.
			name: "scroll_column_rtl",
			build: func(w *Window) View {
				return goldenScrollColumnDir(nil, TextDirRTL)
			},
		},
		{
			// An RTL Row in an LTR app (#1515): the nested Column is
			// RTL too, so its text and button sit at its right edge.
			name: "textdir_inherit_rtl",
			build: func(w *Window) View {
				return goldenTextDirNested(TextDirRTL, TextDirAuto)
			},
		},
		{
			// The nearest explicit TextDir wins: an LTR Column inside
			// that RTL Row lays its content out from the left again.
			name: "textdir_inherit_ltr",
			build: func(w *Window) View {
				return goldenTextDirNested(TextDirRTL, TextDirLTR)
			},
		},
		{
			// A bar that shows its thumb only under the pointer, with
			// the pointer over it: the thumb is painted in the thumb
			// color by the bar's OnHover.
			name: "scroll_column_hover",
			build: func(w *Window) View {
				return goldenScrollColumnBar(&ScrollbarCfg{Overflow: ScrollbarOnHover})
			},
			hoverX: 128, hoverY: 40,
		},
		// View transforms (#1019). Each pins the TransformBegin matrix
		// for one component, resolved about the card's center, and the
		// card drawn inside the bracket.
		{name: "transform_translate", build: goldenTransformCard(Translate(12, -6))},
		{name: "transform_scale", build: goldenTransformCard(ScaleXY(1.25, 0.8))},
		{
			// A turn also pins the clip fallback: the clipping card's
			// scissor becomes its bounding box, and a stencil cuts
			// exactly.
			name:  "transform_rotate",
			build: goldenTransformCard(Rotate(15)),
		},
		{name: "transform_skew", build: goldenTransformCard(Skew(10, 0))},
		{
			// Perspective pins the w row, printed at five decimals.
			name:  "transform_rotate_y_perspective",
			build: goldenTransformCard(RotateY(40).Perspective(400)),
		},
	}
	cases = append(cases, goldenFlipPanelCases()...)
	cases = append(cases, goldenDropdownCases()...)
	cases = append(cases, goldenPopoverCases()...)
	cases = append(cases, goldenButtonLoadingCases()...)
	cases = append(cases, goldenIconCases()...)
	cases = append(cases, goldenDatePickerCases()...)
	cases = append(cases, goldenSvgTintCases()...)
	return append(cases, goldenHTMLCases()...)
}

// goldenFlipPanelCases pins FlipPanel (#1020) at five points of a turn
// on each axis. Up to 90° the front face draws and the back face is
// culled; past 90° it is the other way round, and at 90° both are edge
// on. Each build seeds the angle, so no animation runs.
func goldenFlipPanelCases() []goldenCase {
	var out []goldenCase
	for _, axis := range []struct {
		name string
		axis FlipAxis
	}{{"y", FlipAxisY}, {"x", FlipAxisX}} {
		for _, deg := range []float32{0, 45, 90, 135, 180} {
			out = append(out, goldenCase{
				name:  fmt.Sprintf("flip_panel_%s_%03.0f", axis.name, deg),
				build: goldenFlipPanel(axis.axis, deg),
			})
		}
	}
	return out
}

// goldenFlipPanel returns a build for a FlipPanel held at deg.
func goldenFlipPanel(axis FlipAxis, deg float32) func(*Window) View {
	return func(w *Window) View {
		StateMap[string, *flipPanelState](w, nsFlipPanel, capMany).
			Set("flip", &flipPanelState{angle: deg})
		face := func(c Color) View {
			return Column(ContainerCfg{
				Sizing: FixedFixed, Width: 120, Height: 60,
				Color: c, Radius: RadiusMedium,
			})
		}
		return Column(ContainerCfg{
			Padding: PadAll(24),
			Content: []View{FlipPanel(FlipPanelCfg{
				ID:    "flip",
				Axis:  axis,
				Front: face(RGB(60, 120, 200)),
				Back:  face(RGB(200, 90, 60)),
			})},
		})
	}
}

// goldenTransformCard returns a build for a fixed-size clipping card
// with a label, drawn with tr.
func goldenTransformCard(tr Transform) func(*Window) View {
	return func(*Window) View {
		return Column(ContainerCfg{
			Padding: PadAll(24),
			Content: []View{
				Column(ContainerCfg{
					Sizing:    FixedFixed,
					Width:     120,
					Height:    60,
					Clip:      true,
					Color:     RGB(60, 120, 200),
					Radius:    RadiusMedium,
					Transform: tr,
					Content: []View{
						Text(TextCfg{Text: "Card"}),
					},
				}),
			},
		})
	}
}

// goldenScrollColumn is a fixed-size column with more rows than fit,
// so the stock vertical scrollbar shows a thumb.
func goldenScrollColumn(*Window) View {
	return goldenScrollColumnBar(nil)
}

// goldenScrollColumnBar is goldenScrollColumn with a vertical scrollbar
// override.
func goldenScrollColumnBar(barY *ScrollbarCfg) View {
	return goldenScrollColumnDir(barY, TextDirAuto)
}

// goldenScrollColumnDir is goldenScrollColumnBar in a given text
// direction.
func goldenScrollColumnDir(barY *ScrollbarCfg, dir TextDirection) View {
	rows := make([]View, 12)
	for i := range rows {
		rows[i] = Column(ContainerCfg{Sizing: FillFixed, Height: 20})
	}
	return Column(ContainerCfg{
		ID:            "scroll",
		Sizing:        FixedFixed,
		Width:         120,
		Height:        100,
		Scrollable:    true,
		ScrollbarCfgY: barY,
		TextDir:       dir,
		Content:       rows,
	})
}

// goldenTextDirNested is a Row with TextDir rowDir holding a Column
// with TextDir colDir, which holds a text and a button narrower than
// the Column. Where they sit shows the direction the Column resolved.
func goldenTextDirNested(rowDir, colDir TextDirection) View {
	return Row(ContainerCfg{
		Sizing:     FixedFixed,
		Width:      240,
		Height:     100,
		SizeBorder: NoBorder,
		TextDir:    rowDir,
		Content: []View{
			Column(ContainerCfg{
				Sizing:  FixedFill,
				Width:   200,
				TextDir: colDir,
				Content: []View{
					Text(TextCfg{Text: "Hello"}),
					Button(ButtonCfg{ID: "ok", Content: []View{Text(TextCfg{Text: "OK"})}}),
				},
			}),
		},
	})
}

// goldenThinkingOrbSearching pins the searching still frame.
func goldenThinkingOrbSearching(_ *Window) View {
	return ThinkingOrb(ThinkingOrbCfg{
		ID:     "orb-searching",
		Design: ThinkingOrbSearching,
		Paused: true,
	})
}

// goldenThinkingOrbWorkingSmall pins the small busy still frame.
func goldenThinkingOrbWorkingSmall(_ *Window) View {
	return ThinkingOrb(ThinkingOrbCfg{
		ID:     "orb-working-small",
		Design: ThinkingOrbWorking,
		Size:   ThinkingOrbSmall,
		Paused: true,
	})
}

// goldenThinkingOrbLabel pins a status label: paused orb plus a
// seeded shimmer.
func goldenThinkingOrbLabel(w *Window) View {
	seedTextAnim(w, ScopeID("orb-label", "text"), 0.5)
	return ThinkingOrbLabel(ThinkingOrbLabelCfg{
		ID:     "orb-label",
		Text:   "Searching the web…",
		Design: ThinkingOrbSearching,
		Size:   ThinkingOrbSmall,
		Paused: true,
	})
}

// goldenThinkingOrbConnectingColor pins a custom half-transparent
// ink on the design that draws lines.
func goldenThinkingOrbConnectingColor(_ *Window) View {
	return ThinkingOrb(ThinkingOrbCfg{
		ID:     "orb-connecting",
		Design: ThinkingOrbConnecting,
		Color:  RGBA(46, 160, 67, 128),
		Paused: true,
	})
}

// The interaction-state builders (#690). One widget per case, alone
// under the filling root, so the hover point is simple to aim and the
// recorded diff names one widget.

func buildStateButton(_ *Window) View {
	return Button(ButtonCfg{
		ID:      "btn",
		Content: []View{Text(TextCfg{Text: "Save"})},
		OnClick: func(EventCtx) {},
	})
}

func buildStateButtonDisabled(_ *Window) View {
	return Button(ButtonCfg{
		ID:       "btn",
		Disabled: true,
		Content:  []View{Text(TextCfg{Text: "Save"})},
		OnClick:  func(EventCtx) {},
	})
}

func buildStateInput(_ *Window) View {
	return Input(InputCfg{ID: "in", Text: "typed value"})
}

func buildStateInputDisabled(_ *Window) View {
	return Input(InputCfg{ID: "in", Text: "typed value", Disabled: true})
}

func buildStateToggle(_ *Window) View {
	return Checkbox(CheckboxCfg{ID: "tg", Label: "Enabled",
		OnClick: func(EventCtx) {}})
}

func buildStateToggleDisabled(_ *Window) View {
	return Checkbox(CheckboxCfg{ID: "tg", Label: "Enabled", Disabled: true,
		OnClick: func(EventCtx) {}})
}

func buildStateSwitch(_ *Window) View {
	return Switch(SwitchCfg{ID: "sw", Label: "Enabled",
		OnClick: func(EventCtx) {}})
}

func buildStateSwitchDisabled(_ *Window) View {
	return Switch(SwitchCfg{ID: "sw", Label: "Enabled", Disabled: true,
		OnClick: func(EventCtx) {}})
}

func buildStateRadio(_ *Window) View {
	return Radio(RadioCfg{ID: "rd", Label: "Enabled",
		OnClick: func(EventCtx) {}})
}

func buildStateRadioSelected(_ *Window) View {
	return Radio(RadioCfg{ID: "rd", Label: "Enabled", Selected: true,
		OnClick: func(EventCtx) {}})
}

func buildStateRadioDisabled(_ *Window) View {
	return Radio(RadioCfg{ID: "rd", Label: "Enabled", Disabled: true,
		OnClick: func(EventCtx) {}})
}

// goldenMarkdownSource exercises one block of every kind the loop
// dispatches without a fetch: heading, paragraph, blockquote, fenced
// code, horizontal rule, and a list that runs to the end of the
// document. Math and mermaid are left out -- both go out to a fetcher
// and would record a loading placeholder rather than a block.
const goldenMarkdownSource = `# Heading

A paragraph of body text.

> A quoted line.

` + "```go" + `
x := 1
` + "```" + `

---

- first item
- second item
`

// buildMarkdownBlocks records the document focusable, so makeCtx takes
// the per-block branch and the rune offsets reach the recording
// through each block's stamped start.
func buildMarkdownBlocks(w *Window) View {
	return w.Markdown(MarkdownCfg{
		ID:        "md",
		Focusable: true,
		Source:    goldenMarkdownSource,
	})
}

// buildMarkdownBlockedImage renders one remote and one local image
// with the zero MarkdownCfg image policy, which blocks both (#1105).
func buildMarkdownBlockedImage(w *Window) View {
	return w.Markdown(MarkdownCfg{
		ID: "md",
		Source: "![tracking pixel](https://example.test/p.png)\n\n" +
			"![local file](notes/diagram.png)\n",
	})
}

// buildMarkdownTaskList renders one unchecked and one checked GFM task
// item (#1254).
func buildMarkdownTaskList(w *Window) View {
	return w.Markdown(MarkdownCfg{
		ID:     "md",
		Source: "- [ ] open item\n- [x] done item\n",
	})
}

// buildCanvasImageFilter draws one 2x2 in-memory image three times:
// linear, nearest inside Save/Restore, then linear again.
func buildCanvasImageFilter(_ *Window) View {
	src := UseImage("golden-image-filter", 2, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	})
	return DrawCanvas(DrawCanvasCfg{
		ID:      "canvas_image_filter",
		Sizing:  FixedFixed,
		Width:   120,
		Height:  40,
		Version: 1,
		OnDraw: func(dc *DrawContext) {
			dc.Image(0, 0, 32, 32, src, Opt[float32]{}, Color{})
			dc.Save()
			dc.SetImageFilter(ImageFilterNearest)
			dc.Image(40, 0, 32, 32, src, Opt[float32]{}, Color{})
			dc.Restore()
			dc.Image(80, 0, 32, 32, src, Opt[float32]{}, Color{})
		},
	})
}

// buildImageFilter draws one 2x2 in-memory image with two Image
// widgets: the zero Filter, then ImageFilterNearest.
func buildImageFilter(_ *Window) View {
	src := UseImage("golden-image-widget-filter", 2, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	})
	return Row(ContainerCfg{
		ID: "image_filter",
		Content: []View{
			Image(ImageCfg{Src: src, Width: 32, Height: 32}),
			Image(ImageCfg{
				Src: src, Width: 32, Height: 32,
				Filter: ImageFilterNearest,
			}),
		},
	})
}

// buildImageRadius draws a rounded image with a BgColor, and a wide one
// whose radius is larger than half its height.
func buildImageRadius(_ *Window) View {
	src := UseImage("golden-image-radius", 1, 1, []byte{255, 0, 0, 255})
	return Row(ContainerCfg{
		ID:         "image_radius",
		SizeBorder: NoBorder,
		Content: []View{
			Image(ImageCfg{
				Src: src, Width: 48, Height: 48,
				BgColor: RGB(255, 255, 255), Radius: RadiusLarge,
			}),
			Image(ImageCfg{
				Src: src, Width: 64, Height: 24, Radius: RadiusPx(100),
			}),
		},
	})
}

func buildToggleButtonCompact(_ *Window) View {
	return Row(ContainerCfg{
		ID:         "toggle_button_compact",
		SizeBorder: NoBorder,
		Content: []View{
			Button(ButtonCfg{
				ID: "plain", Label: "B", Padding: PadAll(2),
				SizeBorder: NoBorder, Radius: RadiusSmall,
			}),
			ToggleButton(ToggleButtonCfg{
				ID: "toggle", Label: "B", Padding: PadAll(2),
				SizeBorder: NoBorder, Radius: RadiusSmall, Selected: true,
			}),
		},
	})
}

// goldenPixelSurface is one 2x1 surface shared by every frame of the
// pixel_surface case; a surface is app-owned and outlives view rebuilds.
var goldenPixelSurface = func() *PixelSurface {
	s, err := NewPixelSurface(PixelSurfaceCfg{Width: 2, Height: 1})
	if err != nil {
		panic(err)
	}
	return s
}()

// buildPixelSurface draws the same surface twice: the zero Filter, then
// nearest at half opacity.
func buildPixelSurface(_ *Window) View {
	return Row(ContainerCfg{
		ID: "pixel_surface",
		Content: []View{
			Image(ImageCfg{Surface: goldenPixelSurface, Width: 32, Height: 32}),
			Image(ImageCfg{
				Surface: goldenPixelSurface, Width: 32, Height: 32,
				Filter: ImageFilterNearest, Opacity: Some(float32(0.5)),
				A11YCfg: A11YCfg{A11YLabel: "Streaming frame"},
			}),
		},
	})
}

// goldenPlaneSurface is one R8 + RG8 surface shared by every frame of the
// shader_surface case.
var goldenPlaneSurface = func() *PixelSurface {
	s, err := NewPixelSurface(PixelSurfaceCfg{Planes: []PixelPlaneCfg{
		{Format: PixelFormatR8, Width: 4, Height: 2},
		{Format: PixelFormatRG8, Width: 2, Height: 1},
	}})
	if err != nil {
		panic(err)
	}
	return s
}()

// buildShaderSurface draws one shader container that reads a surface.
func buildShaderSurface(_ *Window) View {
	return Column(ContainerCfg{
		ID: "shader_surface", Width: 64, Height: 32, Sizing: FixedFixed,
		Padding: PaddingNone, SizeBorder: NoBorder,
		Shader: &Shader{
			Metal:   "float4 frag_color = iChannel0.sample(iChannelSampler, in.uv * 0.5 + 0.5);",
			GLSL:    "vec4 frag_color = texture(iChannel0, uv * 0.5 + 0.5);",
			Surface: goldenPlaneSurface,
		},
	})
}

// buildCanvasTransform draws each primitive twice where it can: once
// at the identity and once under a Save/Translate/ScaleBy/Restore, so
// the diff between the two is the whole feature. Colors are fixed
// literals for the same reason buildCanvasGradient's are.
func buildCanvasTransform(_ *Window) View {
	return DrawCanvas(DrawCanvasCfg{
		ID:      "canvas_transform",
		Sizing:  FixedFixed,
		Width:   160,
		Height:  100,
		Version: 1,
		OnDraw: func(dc *DrawContext) {
			red := RGB(255, 0, 0)
			// Identity: the batch must record no transform at all.
			dc.FilledRect(4, 4, 20, 20, red)

			dc.Save()
			dc.Translate(40, 10)
			dc.ScaleBy(2, 2)
			// Same color as the rect above. A shared batch would fold
			// two matrices into one, so this must land in its own.
			dc.FilledRect(0, 0, 20, 20, red)
			// A stroke width is in local units and scales with the
			// batch, which is the point of not baking vertices.
			dc.Rect(0, 0, 20, 20, RGB(0, 0, 255), 2)
			dc.Text(2, 24, "T", TextStyle{Size: 8, Color: RGB(0, 0, 0)})
			dc.Restore()

			// Back at the identity, and merging with nothing above.
			dc.FilledRect(4, 40, 20, 20, RGB(0, 255, 0))

			// A non-uniform scale turns the circle into an ellipse,
			// which the single-quad shader cannot express: this must
			// come out as the ring mesh, in a transformed batch.
			dc.Save()
			dc.ScaleBy(1, 2)
			dc.FilledCircleGradient(120, 20, 15, &CanvasGradient{
				Radial: true,
				Stops: []GradientStop{
					{Color: RGBA(255, 255, 255, 255), Pos: 0},
					{Color: RGBA(255, 255, 255, 0), Pos: 1},
				},
			})
			dc.Restore()

			// Rotation rides the batch as a full six-float affine, and
			// turns the text with its anchor.
			dc.Save()
			dc.Translate(60, 60)
			dc.Rotate(0.5)
			dc.FilledRect(0, 0, 20, 10, red)
			dc.Text(0, 14, "R", TextStyle{Size: 8, Color: RGB(0, 0, 0)})
			dc.Restore()
		},
	})
}

// buildCanvasVertexColors draws a hand-colored two-triangle mesh, then
// a flat rect in the mesh's own mean color — the color a naive batch
// merge would fold the two together on. Colors are fixed literals for
// the same reason buildCanvasGradient's are.
func buildCanvasVertexColors(_ *Window) View {
	return DrawCanvas(DrawCanvasCfg{
		ID:      "canvas_vertex_colors",
		Sizing:  FixedFixed,
		Width:   120,
		Height:  60,
		Version: 1,
		OnDraw: func(dc *DrawContext) {
			red, green := RGB(255, 0, 0), RGB(0, 255, 0)
			blue, white := RGB(0, 0, 255), RGB(255, 255, 255)
			dc.FillTrianglesColors([]float32{
				0, 0, 60, 0, 60, 60,
				0, 0, 60, 60, 0, 60,
			}, []Color{
				red, green, blue,
				red, blue, white,
			})
			dc.FilledRect(70, 10, 40, 40, RGB(127, 85, 127))
		},
	})
}

// buildCanvasGradient draws one linear and one radial gradient fill.
// Colors are fixed literals rather than theme colors: this case exists
// to pin the gradient math, and a theme-derived color would make the
// dark and light recordings differ for a reason unrelated to it.
func buildCanvasGradient(_ *Window) View {
	return DrawCanvas(DrawCanvasCfg{
		ID:      "canvas_gradient",
		Sizing:  FixedFixed,
		Width:   120,
		Height:  60,
		Version: 1,
		OnDraw: func(dc *DrawContext) {
			dc.FilledRectGradient(0, 0, 60, 60, &CanvasGradient{
				Stops: []GradientStop{
					{Color: RGB(255, 0, 0), Pos: 0},
					{Color: RGB(0, 255, 0), Pos: 0.5},
					{Color: RGB(0, 0, 255), Pos: 1},
				},
			})
			dc.FilledCircleGradient(90, 30, 25, &CanvasGradient{
				Radial: true,
				Stops: []GradientStop{
					{Color: RGBA(255, 255, 255, 255), Pos: 0},
					{Color: RGBA(255, 255, 255, 0), Pos: 1},
				},
			})
		},
	})
}

// buildCanvasGradientRings exercises the concentric radial fill with a
// ramp the two-stop case cannot reach: flat regions at both ends, a
// hard stop in the middle, and stops that are neither sorted nor in
// range on the way in.
func buildCanvasGradientRings(_ *Window) View {
	return DrawCanvas(DrawCanvasCfg{
		ID:      "canvas_gradient_rings",
		Sizing:  FixedFixed,
		Width:   80,
		Height:  80,
		Version: 1,
		OnDraw: func(dc *DrawContext) {
			dc.FilledCircleGradient(40, 40, 35, &CanvasGradient{
				Radial: true,
				Stops: []GradientStop{
					{Color: RGB(0, 0, 255), Pos: 1.4},
					{Color: RGB(255, 0, 0), Pos: 0.2},
					{Color: RGB(0, 255, 0), Pos: 0.6},
					{Color: RGB(255, 255, 0), Pos: 0.6},
				},
			})
		},
	})
}

// buildButtonVariants is the shared build for the two variant golden
// cases; the focused variant only differs in the harness's focusID.
func buildButtonVariants(_ *Window) View {
	return Row(ContainerCfg{
		Sizing:  FitFit,
		Spacing: SpacingPx(8),
		Content: []View{
			TextButtonVariant("Sec", ButtonSecondary,
				func(EventCtx) {}),
			TextButtonVariant("Pri", ButtonPrimary,
				func(EventCtx) {}),
			TextButtonVariant("Ghost", ButtonGhost,
				func(EventCtx) {}),
			TextButtonVariant("Danger", ButtonDanger,
				func(EventCtx) {}),
		},
	})
}

// TestGoldenSerializerStable guards the harness itself: a golden is
// only evidence if serializing the same commands twice is identical,
// and if unset colors stay distinguishable from transparent black.
func TestGoldenSerializerStable(t *testing.T) {
	cmds := []RenderCmd{
		{Kind: RenderRect, X: 1, Y: 2, W: 3, H: 4,
			Color: RGBA(1, 2, 3, 4), Fill: true},
		{Kind: RenderText, Text: "x", FontSize: 16},
		{Kind: RenderRect}, // unset color
	}
	first := serializeCmds(cmds)
	if second := serializeCmds(cmds); first != second {
		t.Errorf("serializer not stable:\n%s\n%s", first, second)
	}
	if got := colorStr(Color{}); got != "unset" {
		t.Errorf("zero Color: got %q, want %q", got, "unset")
	}
	if colorStr(ColorTransparent) == "unset" {
		t.Error("ColorTransparent must not serialize as unset")
	}
}

// svgLine serializes one triangle batch, which is the unit the
// geometry fingerprint is asserted on.
func svgLine(tris []float32) string {
	return serializeCmd(RenderCmd{Kind: RenderSvg, Triangles: tris})
}

// TestGoldenTriFingerprint pins the properties the fingerprint exists
// for. A triangle count is blind to every case below except the first,
// which is how two geometry bugs shipped through a green TestGolden
// (issue #454).
func TestGoldenTriFingerprint(t *testing.T) {
	base := []float32{
		0, 0, 60, 0, 60, 60,
		0, 0, 60, 60, 0, 60,
	}
	want := svgLine(base)

	if got := svgLine(base); got != want {
		t.Errorf("fingerprint not stable:\n%s\n%s", want, got)
	}

	// A moved vertex. Same triangle count, different geometry: the
	// bbox and the digest must both notice.
	moved := append([]float32(nil), base...)
	moved[2] = 55
	got := svgLine(moved)
	if got == want {
		t.Errorf("moved vertex not recorded:\n%s", got)
	}
	if !strings.Contains(want, "bbox=0.00,0.00..60.00,60.00") ||
		!strings.Contains(got, "bbox=0.00,0.00..60.00,60.00") {
		t.Errorf("unexpected bbox:\nwant line: %s\n got line: %s",
			want, got)
	}

	// Interior rearrangement: the two triangles swapped, so every
	// vertex, the bbox and the centroid are unchanged. Only the digest
	// can see this, and it is the shape of the #450 bug.
	swapped := []float32{
		0, 0, 60, 60, 0, 60,
		0, 0, 60, 0, 60, 60,
	}
	if got = svgLine(swapped); got == want {
		t.Error("swapped triangles serialized identically; " +
			"the digest is not reading order")
	}

	// Sub-precision drift must NOT move the digest. Without this the
	// gate reds on unrelated float noise and gets re-recorded blind,
	// which is worse than recording nothing.
	jittered := append([]float32(nil), base...)
	jittered[2] += 1e-6
	if got = svgLine(jittered); got != want {
		t.Errorf("1e-6 of drift moved the fingerprint:\n%s\n%s",
			want, got)
	}

	// A batch with no geometry adds no fields.
	if got = svgLine(nil); strings.Contains(got, "digest=") {
		t.Errorf("empty batch got a fingerprint: %s", got)
	}
}

// TestGoldenGradientStops guards the other half of issue #454: the
// concentric radial fill is a shader quad, so its ramp reaches the
// golden only through the gradient pointer.
func TestGoldenGradientStops(t *testing.T) {
	def := GradientDef{
		Type: GradientRadial,
		Stops: []GradientStop{
			{Color: RGB(255, 0, 0), Pos: 0.2},
			{Color: RGB(0, 255, 0), Pos: 0.6},
		},
	}
	line := serializeCmd(RenderCmd{Kind: RenderGradient, Gradient: &def})
	for _, want := range []string{
		"radial", "stops=2", "0.20 #ff0000ff", "0.60 #00ff00ff",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("gradient line %q missing %q", line, want)
		}
	}

	moved := def
	moved.Stops = []GradientStop{def.Stops[0], {Color: RGB(0, 255, 0), Pos: 0.55}}
	other := serializeCmd(RenderCmd{Kind: RenderGradient, Gradient: &moved})
	if other == line {
		t.Error("a moved stop serialized identically")
	}
}

// TestGoldenNegativeZero pins the normalization that keeps a -0.00
// from diffing against 0.00 on one platform and not another.
func TestGoldenNegativeZero(t *testing.T) {
	var neg float32 = -0
	if got := f2(neg); got != "0.00" {
		t.Errorf("f2(-0): got %q, want %q", got, "0.00")
	}
}

// buildMarkdownCallout hooks the one blockquote in
// goldenMarkdownSource and returns a tinted container in its place --
// the callout shape the showcase dog-foods. Every other kind falls
// through to the default renderer.
func buildMarkdownCallout(w *Window) View {
	return w.Markdown(MarkdownCfg{
		ID:        "md",
		Focusable: true,
		Source:    goldenMarkdownSource,
		RenderBlock: func(win *Window, el MarkdownElement) (View, bool) {
			if el.Kind != MarkdownKindBlockquote {
				return nil, false
			}
			t := win.Theme()
			return Column(ContainerCfg{
				ID:          ScopeIDN(el.DocID, "callout", el.Index),
				Sizing:      FillFit,
				Padding:     PadAll(8),
				SizeBorder:  BorderThin,
				Color:       t.ColorAccentSubtle,
				ColorBorder: t.ColorAccent,
				A11YRole:    AccessRoleGroup,
				A11YCfg:     A11YCfg{A11YLabel: "Note"},
				Content: []View{
					Text(TextCfg{Text: el.PlainText}),
				},
			}), true
		},
	})
}

// buildContainerFillBorder is the golden for issue #589: a border drawn
// on top of a gradient fill, and a gradient border on top of a solid
// fill.
func buildContainerFillBorder(_ *Window) View {
	ramp := &GradientDef{Stops: []GradientStop{
		{Color: Hex(0xfefefe), Pos: 0},
		{Color: Hex(0xd6d0c5), Pos: 1},
	}}
	return Row(ContainerCfg{
		SizeBorder: NoBorder,
		Padding:    PaddingNone,
		Spacing:    SpacingPx(8),
		Content: []View{
			Column(ContainerCfg{
				Width: 120, Height: 40, Sizing: FixedFixed,
				Gradient:    ramp,
				ColorBorder: Hex(0x003c74),
				SizeBorder:  BorderThin,
			}),
			Column(ContainerCfg{
				Width: 120, Height: 40, Sizing: FixedFixed,
				Color:          Hex(0x3a6ea5),
				BorderGradient: ramp,
				SizeBorder:     BorderPx(2),
			}),
		},
	})
}

// goldenSelectedTabs is the tab control the selected-state goldens
// hover and focus (#741). Its first tab is selected.
func goldenSelectedTabs(_ *Window) View {
	return TabControl(TabControlCfg{
		ID:       "tabs",
		Selected: "a",
		Items: []TabItemCfg{
			{ID: "a", Label: "First"},
			{ID: "b", Label: "Second"},
		},
	})
}

// goldenTabBar is the tab bar of the tab_bar goldens (#1472).
func goldenTabBar(_ *Window) View {
	return goldenVariantTabs(TabUnderline)
}

func goldenVariantTabs(v TabVariant) View {
	return TabBar(TabBarCfg{
		ID:       "tabs",
		Variant:  v,
		Selected: "a",
		Items: []TabBarItem{
			{ID: "a", Label: "First"},
			{ID: "b", Label: "Second"},
			{ID: "c", Label: "Third", Disabled: true},
		},
	})
}

// goldenSideTabs has a view at each end of the bar.
func goldenSideTabs(v TabVariant) View {
	return TabBar(TabBarCfg{
		ID:       "tabs",
		Variant:  v,
		Selected: "a",
		Items: []TabBarItem{
			{ID: "a", Label: "First"},
			{ID: "b", Label: "Second"},
		},
		Leading: []View{Text(TextCfg{Text: "Lead"})},
		Trailing: []View{Button(ButtonCfg{
			ID:      "add",
			Content: []View{Text(TextCfg{Text: "+"})},
		})},
	})
}

// goldenWidthTabs has labels of different lengths, so the width mode shows.
func goldenWidthTabs(m TabWidth) View {
	return TabBar(TabBarCfg{
		ID:       "tabs",
		TabWidth: m,
		Selected: "a",
		Items: []TabBarItem{
			{ID: "a", Label: "One"},
			{ID: "b", Label: "Longer label"},
		},
	})
}

// goldenOverflowTabs has more tabs than its width holds. The selected tab
// is past the edge, so TabMenu must keep it in the strip.
func goldenOverflowTabs(o TabOverflow) View {
	return Column(ContainerCfg{
		Sizing: FixedFit, Width: 220, Padding: NoPadding, SizeBorder: NoBorder,
		Content: []View{TabBar(TabBarCfg{
			ID:       "tabs",
			Overflow: o,
			Selected: "d",
			Items: []TabBarItem{
				{ID: "a", Label: "First"},
				{ID: "b", Label: "Second"},
				{ID: "c", Label: "Third"},
				{ID: "d", Label: "Fourth"},
				{ID: "e", Label: "Fifth"},
			},
		})},
	})
}

// goldenSegmented is the resting SegmentedControl shared by the
// segmented cases: the middle segment is selected and the last is
// disabled.
func goldenSegmented(_ *Window) View {
	return SegmentedControl(SegmentedControlCfg{
		ID: "seg", Value: "week",
		Options: []SegmentOption{
			NewSegmentOption("Day", "day"),
			NewSegmentOption("Week", "week"),
			NewSegmentOption("Month", "month"),
			{Label: "Year", Value: "year", Disabled: true},
		},
	})
}

func goldenInputGroup(_ *Window) View {
	return InputGroup(InputGroupCfg{
		ID: "grp", Segments: goldenInputGroupSegments(),
	})
}

func goldenInputGroupSegments() []InputGroupSegment {
	return []InputGroupSegment{
		InputGroupText(InputGroupTextCfg{Text: "@"}),
		// Fixed widths keep the whole group inside the 320px golden
		// window; the theme floor would make each field 160px.
		InputGroupInput(InputCfg{
			ID: "user", Text: "name", Width: 70, Sizing: FixedFit,
		}),
		InputGroupSelect(SelectCfg{
			ID: "dom", Selected: []string{"a"}, MinWidth: 90,
			MaxWidth: 90, Sizing: FixedFit,
			Options: []SelectOption{NewSelectOption("site.org", "a")},
		}),
		InputGroupButton(ButtonCfg{
			ID: "go", Content: []View{Text(TextCfg{Text: "Go"})},
		}),
	}
}

// goldenFileBrowser returns a build that opens the browser state once,
// on a fake folder, and records its body. A save case with
// confirmOverwrite shows the overwrite question for its default name.
func goldenFileBrowser(cfg fileBrowserCfg) func(*Window) View {
	return goldenFileBrowserWith(cfg, nil)
}

// goldenFileBrowserWith is goldenFileBrowser with a hook that changes
// the browser state once, after the folder is read.
func goldenFileBrowserWith(cfg fileBrowserCfg, setup func(*Window)) func(*Window) View {
	// 2001, so the date column shows the full date whatever day the
	// golden runs. The date is formatted in the location of w.Now(),
	// which a golden pins to goldenInstant, in UTC: noon UTC stays the
	// same day on every machine, whatever its TZ.
	day := func(d int) time.Time { return time.Date(2001, time.March, d, 12, 0, 0, 0, time.UTC) }
	return func(w *Window) View {
		if w.fileBrowser == nil {
			w.fileBrowserFS = homeFS{
				mapDirFS: mapDirFS{fstest.MapFS{
					"proj/a.txt":     {Data: make([]byte, 2048), ModTime: day(1)},
					"proj/b.md":      {Data: make([]byte, 300), ModTime: day(3)},
					"proj/.env":      {Data: make([]byte, 12), ModTime: day(2)},
					"proj/sub/c.txt": {},
				}},
				home: fbRoot,
			}
			cfg.startDir = fbRoot
			fileBrowserInit(w, cfg)
			if cfg.confirmOverwrite {
				w.fileBrowser.confirmPath = filepath.Join(fbRoot, cfg.defaultName)
			}
			// fbRoot is C:\proj (or another drive) on Windows. Pin the
			// trail so the recording is the same on every OS.
			w.fileBrowser.crumbs = []fileBrowserCrumb{{"/", "/"}, {"proj", "/proj"}}
			if setup != nil {
				setup(w)
			}
		}
		return fileBrowserView(w)
	}
}

// goldenContentTransitionCase records "41" rolling to "42" at progress
// v. See seedContentTransition.
func goldenContentTransitionCase(name string, v float32) goldenCase {
	return goldenCase{
		name: name,
		build: func(w *Window) View {
			return seedContentTransition(w, "41", TextCfg{
				ID:   "count",
				Text: "42",
				Transition: ContentTransition{
					Kind: ContentTransitionNumeric,
				},
			}, v)
		},
	}
}

// goldenTooltipCase records a button in the middle of the window with its
// tooltip open. The state is seeded: no hover runs, so the case needs no delay.
func goldenTooltipCase(name string, cfg WithTooltipCfg) goldenCase {
	return goldenCase{
		name: name,
		build: func(w *Window) View {
			c := cfg
			c.ID = "tip"
			c.Content = []View{Button(ButtonCfg{ID: "btn", Label: "Save"})}
			// The wrapper sits in the root's scope, which has no ID.
			w.viewState.tooltip.id = "tip"
			w.viewState.tooltip.popupID = ScopeID("tip", "popup")
			return Column(ContainerCfg{
				Sizing: FillFill, HAlign: HAlignCenter, VAlign: VAlignMiddle,
				SizeBorder: NoBorder,
				Content:    []View{WithTooltip(w, c)},
			})
		},
	}
}
