package main

import (
	"fmt"
	"slices"

	"github.com/go-gui-org/go-gui/gui"
)

func demoCheckbox(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Checkbox(gui.CheckboxCfg{
				ID:           "toggle-a",
				Label:        "Starred",
				TextSelect:   "★",
				TextUnselect: "☆",
				Selected:     app.ToggleA,
				OnClick: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.ToggleA = !a.ToggleA
				},
			}),
			gui.Checkbox(gui.CheckboxCfg{
				ID:       "checkbox-a",
				Label:    "Checkbox",
				Selected: app.CheckboxA,
				OnClick: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.CheckboxA = !a.CheckboxA
				},
			}),
		},
	})
}

// demoToggleButton shows toggle buttons: an icon-only toolbar where each
// button keeps its own state, and a toggle button with icon and label.
func demoToggleButton(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				ID:         "toggle-button-toolbar",
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.SpacingSmall,
				Content: []gui.View{
					gui.ToggleButton(gui.ToggleButtonCfg{
						ID:       "bold",
						Icon:     gui.IconCfg{Glyph: gui.IconBold},
						Variant:  gui.ButtonGhost,
						Selected: app.ToggleBold,
						A11YCfg:  gui.A11YCfg{A11YLabel: "Bold"},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							a.ToggleBold = !a.ToggleBold
							ctx.Consume()
						},
					}),
					gui.ToggleButton(gui.ToggleButtonCfg{
						ID:       "italic",
						Icon:     gui.IconCfg{Glyph: gui.IconItalic},
						Variant:  gui.ButtonGhost,
						Selected: app.ToggleItalic,
						A11YCfg:  gui.A11YCfg{A11YLabel: "Italic"},
						OnClick: func(ctx gui.EventCtx) {
							a := appState(ctx.Window)
							a.ToggleItalic = !a.ToggleItalic
							ctx.Consume()
						},
					}),
				},
			}),
			gui.ToggleButton(gui.ToggleButtonCfg{
				ID:       "toggle-button-wrap",
				Label:    "Wrap lines",
				Icon:     gui.IconCfg{Glyph: gui.IconAlignLeft},
				Selected: app.ToggleWrap,
				OnClick: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.ToggleWrap = !a.ToggleWrap
					ctx.Consume()
				},
			}),
		},
	})
}

// demoToggleGroup shows ToggleGroup: a single-select toolbar of icon
// toggle buttons, and a multi-select group of switches. The app owns
// the selection; OnSelect reports the clicked value.
func demoToggleGroup(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.ToggleGroupRow(gui.ToggleGroupCfg{
				ID:         "toggle-group-align",
				Kind:       gui.ToggleGroupButton,
				Variant:    gui.ButtonGhost,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Value:      app.GroupAlign,
				Options: []gui.ToggleOption{
					{Value: "left", Icon: gui.IconCfg{Glyph: gui.IconAlignLeft},
						A11YCfg: gui.A11YCfg{A11YLabel: "Align left"}},
					{Value: "center", Icon: gui.IconCfg{Glyph: gui.IconAlignCenter},
						A11YCfg: gui.A11YCfg{A11YLabel: "Align center"}},
					{Value: "right", Icon: gui.IconCfg{Glyph: gui.IconAlignRight},
						A11YCfg: gui.A11YCfg{A11YLabel: "Align right"}},
				},
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).GroupAlign = v
					ctx.Consume()
				},
			}),
			gui.ToggleGroupColumn(gui.ToggleGroupCfg{
				ID:       "toggle-group-notify",
				Title:    "Notifications",
				TitleBG:  t.ColorBackground,
				Kind:     gui.ToggleGroupSwitch,
				Multiple: true,
				Values:   app.GroupNotify,
				Items:    []string{"Email", "Push", "SMS"},
				OnSelect: func(v string, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					if i := slices.Index(a.GroupNotify, v); i >= 0 {
						a.GroupNotify = slices.Delete(a.GroupNotify, i, i+1)
					} else {
						a.GroupNotify = append(a.GroupNotify, v)
					}
					ctx.Consume()
				},
			}),
		},
	})
}

func demoSwitch(w *gui.Window) gui.View {
	app := appState(w)
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		VAlign:  gui.VAlignMiddle,
		Content: []gui.View{
			gui.Switch(gui.SwitchCfg{
				ID:       "switch-a",
				Label:    "Enable feature",
				Selected: app.SwitchA,
				OnClick: func(ctx gui.EventCtx) {
					a := appState(ctx.Window)
					a.SwitchA = !a.SwitchA
				},
			}),
		},
	})
}

func demoRadio(w *gui.Window) gui.View {
	app := appState(w)
	options := []struct{ label, value string }{
		{"Go", "go"},
		{"Rust", "rust"},
		{"Zig", "zig"},
	}
	views := make([]gui.View, len(options))
	for i, opt := range options {
		v := opt.value
		views[i] = gui.Radio(gui.RadioCfg{
			ID:       "radio-" + v,
			Label:    opt.label,
			Selected: app.RadioValue == v,
			OnClick: func(ctx gui.EventCtx) {
				appState(ctx.Window).RadioValue = v
			},
		})
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: views,
	})
}

func demoRadioGroup(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Column layout", TextStyle: t.TextStyleTitleSmall}),
			gui.RadioButtonGroupColumn(gui.RadioButtonGroupCfg{
				ID:      "demo_selection_demo_radio_group",
				Value:   app.RadioValue,
				Title:   "Language",
				TitleBG: t.ColorBackground,
				Options: []gui.RadioOption{
					gui.NewRadioOption("Go", "go"),
					gui.NewRadioOption("Rust", "rust"),
					gui.NewRadioOption("Zig", "zig"),
				},
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).RadioValue = v
				},
			}),
			gui.Text(gui.TextCfg{Text: "Row layout", TextStyle: t.TextStyleTitleSmall}),
			gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
				ID:      "demo_selection_demo_radio_group_2",
				Value:   app.RadioValue,
				Title:   "Language",
				TitleBG: t.ColorBackground,
				Options: []gui.RadioOption{
					gui.NewRadioOption("Go", "go"),
					gui.NewRadioOption("Rust", "rust"),
					gui.NewRadioOption("Zig", "zig"),
				},
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).RadioValue = v
				},
			}),
		},
	})
}

func demoSegmentedControl(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	onRange := func(v string, ctx gui.EventCtx) {
		appState(ctx.Window).SegmentValue = v
		ctx.Consume()
	}
	ranges := []gui.SegmentOption{
		gui.NewSegmentOption("Day", "day"),
		gui.NewSegmentOption("Week", "week"),
		gui.NewSegmentOption("Month", "month"),
		{Label: "Year", Value: "year", Disabled: true},
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Fit to content", TextStyle: t.TextStyleTitleSmall}),
			gui.SegmentedControl(gui.SegmentedControlCfg{
				ID:       "demo_segmented_range",
				Value:    app.SegmentValue,
				Options:  ranges,
				OnSelect: onRange,
			}),
			gui.Text(gui.TextCfg{Text: "Fill width, equal segments", TextStyle: t.TextStyleTitleSmall}),
			gui.SegmentedControl(gui.SegmentedControlCfg{
				ID:       "demo_segmented_fill",
				Value:    app.SegmentValue,
				Options:  ranges,
				Sizing:   gui.FillFit,
				OnSelect: onRange,
			}),
			gui.Text(gui.TextCfg{Text: "Icons", TextStyle: t.TextStyleTitleSmall}),
			gui.SegmentedControl(gui.SegmentedControlCfg{
				ID:    "demo_segmented_icons",
				Value: app.SegmentView,
				A11YCfg: gui.A11YCfg{
					A11YLabel: "View mode",
				},
				Options: []gui.SegmentOption{
					{Icon: gui.IconListBullet, Value: "list"},
					{Icon: gui.IconTable, Value: "table"},
					{Icon: gui.IconCalendar, Value: "calendar"},
				},
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).SegmentView = v
					ctx.Consume()
				},
			}),
			gui.Text(gui.TextCfg{Text: "Disabled", TextStyle: t.TextStyleTitleSmall}),
			gui.SegmentedControl(gui.SegmentedControlCfg{
				ID:       "demo_segmented_disabled",
				Value:    app.SegmentValue,
				Items:    []string{"day", "week", "month"},
				Disabled: true,
			}),
		},
	})
}

// selectLanguageOptions pairs a display label with a stable value. The
// field shows the label; the line above the selects prints the values
// the app state holds.
var selectLanguageOptions = []gui.SelectOption{
	gui.NewSelectOption("Go", "go"),
	gui.NewSelectOption("Rust", "rust"),
	gui.NewSelectOption("Zig", "zig"),
	gui.NewSelectOption("C", "c"),
	gui.NewSelectOption("Python", "python"),
	gui.NewSelectSubheading("TypeScript"),
	gui.NewSelectOption("TypeScript (Node.js)", "typescript_node"),
	gui.NewSelectOption("TypeScript (Bun)", "typescript_bun"),
}

// selectDetailOptions carry a hint that draws at the far end of each row.
var selectDetailOptions = []gui.SelectOption{
	{Label: "Go", Value: "go", Detail: "compiled"},
	{Label: "Python", Value: "python", Detail: "interpreted"},
	{Label: "TypeScript", Value: "typescript", Detail: "transpiled"},
}

func demoSelect(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: fmt.Sprintf("Single: %v   Multi: %v",
					app.SelectValue, app.SelectMultiValue),
				TextStyle: t.TextStyleBody,
			}),
			sectionLabel(t, "Single Select"),
			gui.Select(gui.SelectCfg{
				ID:          "select-single",
				Placeholder: "Pick a language",
				Selected:    app.SelectValue,
				Options:     selectLanguageOptions,
				OnSelect: func(sel []string, ctx gui.EventCtx) {
					appState(ctx.Window).SelectValue = sel
				},
			}),
			sectionLabel(t, "Multi-Select"),
			gui.Select(gui.SelectCfg{
				ID:             "select-multi",
				Placeholder:    "Pick languages",
				Selected:       app.SelectMultiValue,
				SelectMultiple: true,
				Options:        selectLanguageOptions,
				OnSelect: func(sel []string, ctx gui.EventCtx) {
					appState(ctx.Window).SelectMultiValue = sel
				},
			}),
			sectionLabel(t, "Option Details"),
			gui.Select(gui.SelectCfg{
				ID:          "select-detail",
				Placeholder: "Pick a language",
				Selected:    app.SelectDetailValue,
				Options:     selectDetailOptions,
				OnSelect: func(sel []string, ctx gui.EventCtx) {
					appState(ctx.Window).SelectDetailValue = sel
				},
			}),
		},
	})
}

func demoListbox(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Selected: %v", app.ListboxSelected),
				TextStyle: t.TextStyleBody,
			}),
			gui.Text(gui.TextCfg{Text: "Virtualized list (scroll)", TextStyle: t.TextStyleTitleSmall}),
			gui.Listbox(gui.ListboxCfg{
				ID:          "listbox-demo",
				Sizing:      gui.FillFit,
				MaxHeight:   200,
				Multiple:    true,
				SelectedIDs: app.ListboxSelected,
				Data: []gui.ListboxOption{
					gui.NewListboxSubheading("h-compiled", "Compiled"),
					gui.NewListboxOption("go", "Go", "go"),
					gui.NewListboxOption("rust", "Rust", "rust"),
					gui.NewListboxOption("zig", "Zig", "zig"),
					gui.NewListboxOption("c", "C", "c"),
					gui.NewListboxOption("cpp", "C++", "cpp"),
					gui.NewListboxOption("swift", "Swift", "swift"),
					gui.NewListboxSubheading("h-interp", "Interpreted"),
					gui.NewListboxOption("python", "Python", "python"),
					gui.NewListboxOption("js", "JavaScript", "js"),
					gui.NewListboxOption("ts", "TypeScript", "ts"),
					gui.NewListboxOption("ruby", "Ruby", "ruby"),
					gui.NewListboxOption("elixir", "Elixir", "elixir"),
					gui.NewListboxOption("lua", "Lua", "lua"),
				},
				OnSelect: func(ids []string, ctx gui.EventCtx) {
					appState(ctx.Window).ListboxSelected = ids
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Custom rows (ItemView)",
				TextStyle: t.TextStyleTitleSmall,
			}),
			gui.Text(gui.TextCfg{
				Text: "The list keeps selection, keys and drag. " +
					"The rows are measured, so no height is set.",
				TextStyle: t.TextStyleSecondary,
			}),
			gui.Listbox(gui.ListboxCfg{
				ID:          "listbox-cards",
				Sizing:      gui.FillFit,
				MaxHeight:   260,
				Multiple:    true,
				Reorderable: true,
				SelectedIDs: app.ListboxCardsSelected,
				Data:        app.ListboxCards,
				ItemView:    listboxCardRow,
				OnSelect: func(ids []string, ctx gui.EventCtx) {
					appState(ctx.Window).ListboxCardsSelected = ids
				},
				OnReorder: func(movedID, beforeID string, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					from, to := gui.ReorderIndices(
						dragListIDs(a.ListboxCards), movedID, beforeID)
					if from >= 0 {
						dragSliceMove(&a.ListboxCards, from, to)
					}
				},
			}),
		},
	})
}

// listboxCardRow is the ItemView of the custom-row Listbox demo: an icon,
// a title and a second line in the secondary text role. The list draws the
// fill, hover and focus ring around it.
func listboxCardRow(opt gui.ListboxOption, _ gui.ListboxRowState) gui.View {
	t := gui.CurrentTheme()
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingMedium,
		VAlign:     gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      gui.IconFolder,
				TextStyle: t.TextStyleIconMedium,
			}),
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.NoSpacing,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      opt.Name,
						Mode:      gui.TextModeSingleLine,
						TextStyle: t.TextStyleBody,
					}),
					gui.Text(gui.TextCfg{
						Text:      opt.Value,
						Mode:      gui.TextModeSingleLine,
						TextStyle: t.TextStyleSecondary,
					}),
				},
			}),
		},
	})
}

func demoCombobox(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + app.ComboboxValue,
				TextStyle: t.TextStyleBody,
			}),
			gui.Combobox(gui.ComboboxCfg{
				ID:          "combobox-demo",
				Placeholder: "Type to search...",
				Value:       app.ComboboxValue,
				Items:       []string{"Go", "Rust", "Zig", "C", "C++", "Python", "TypeScript", "JavaScript", "Ruby", "Elixir"},
				Sizing:      gui.FillFit,
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).ComboboxValue = v
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Options with icons",
				TextStyle: t.TextStyleTitleSmall,
			}),
			gui.Combobox(gui.ComboboxCfg{
				ID:          "combobox-icons-demo",
				Placeholder: "Pick a place...",
				Value:       app.ComboboxIconValue,
				Options: []gui.SelectOption{
					{Label: "Home", Value: "home", Icon: gui.IconCfg{Glyph: gui.IconHome}},
					{Label: "Office", Value: "office", Icon: gui.IconCfg{Glyph: gui.IconBuilding}},
					{Label: "Cloud", Value: "cloud", Icon: gui.IconCfg{Glyph: gui.IconCloud}},
					{Label: "Laptop", Value: "laptop", Icon: gui.IconCfg{Glyph: gui.IconLaptop}},
				},
				Sizing: gui.FillFit,
				OnSelect: func(v string, ctx gui.EventCtx) {
					appState(ctx.Window).ComboboxIconValue = v
				},
			}),
		},
	})
}

func demoDragReorder(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		Spacing: gui.SpacingMedium,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "Drag items to reorder, or use Alt+Arrow keys. Escape cancels.",
				TextStyle: t.TextStyleBody,
			}),

			gui.Text(gui.TextCfg{Text: "Listbox", TextStyle: t.TextStyleTitleSmall}),
			gui.Listbox(gui.ListboxCfg{
				ID:          "drag-listbox",
				Sizing:      gui.FillFit,
				MaxHeight:   200,
				Data:        app.DragListItems,
				Reorderable: true,
				OnReorder: func(movedID string, beforeID string, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					from, to := gui.ReorderIndices(
						dragListIDs(a.DragListItems), movedID, beforeID)
					if from >= 0 {
						dragSliceMove(&a.DragListItems, from, to)
					}
				},
				OnSelect: func(_ []string, ctx gui.EventCtx) {},
			}),

			gui.Text(gui.TextCfg{Text: "Tab Bar", TextStyle: t.TextStyleTitleSmall}),
			gui.TabBar(gui.TabBarCfg{
				ID:          "drag-tabs",
				Items:       app.DragTabItems,
				Selected:    app.DragTabSel,
				Reorderable: true,
				OnReorder: func(movedID string, beforeID string, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					from, to := gui.ReorderIndices(
						dragTabIDs(a.DragTabItems), movedID, beforeID)
					if from >= 0 {
						dragSliceMove(&a.DragTabItems, from, to)
					}
				},
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).DragTabSel = id
				},
			}),

			gui.Text(gui.TextCfg{Text: "Tree View", TextStyle: t.TextStyleTitleSmall}),
			gui.Tree(gui.TreeCfg{
				ID:          "drag-tree",
				Nodes:       app.DragTreeNodes,
				Sizing:      gui.FillFit,
				MaxHeight:   250,
				Reorderable: true,
				OnReorder: func(movedID string, beforeID string, ctx gui.EventCtx) {
					a := appState(ctx.Window)
					dragTreeReorder(a, movedID, beforeID)
				},
			}),
		},
	})
}

func dragListIDs(items []gui.ListboxOption) []string {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	return ids
}

func dragTabIDs(items []gui.TabBarItem) []string {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	return ids
}

func dragSliceMove[T any](s *[]T, from, to int) {
	item := (*s)[from]
	*s = append((*s)[:from], (*s)[from+1:]...)
	*s = append((*s)[:to], append([]T{item}, (*s)[to:]...)...)
}

// dragTreeReorder reorders siblings under the same parent.
func dragTreeReorder(app *ShowcaseApp, movedID, beforeID string) {
	dragTreeReorderNodes(&app.DragTreeNodes, movedID, beforeID)
}

func dragTreeReorderNodes(
	nodes *[]gui.TreeNodeCfg, movedID, beforeID string,
) bool {
	ids := make([]string, len(*nodes))
	for i := range *nodes {
		ids[i] = (*nodes)[i].ID
	}
	from, to := gui.ReorderIndices(ids, movedID, beforeID)
	if from >= 0 {
		dragSliceMove(nodes, from, to)
		return true
	}
	for i := range *nodes {
		if len((*nodes)[i].Nodes) > 0 {
			if dragTreeReorderNodes(&(*nodes)[i].Nodes, movedID, beforeID) {
				return true
			}
		}
	}
	return false
}

func demoSlider(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      fmt.Sprintf("Value: %.0f", app.RangeValue),
				TextStyle: t.TextStyleBody,
			}),
			gui.Slider(gui.SliderCfg{
				ID:     "slider-demo",
				Value:  app.RangeValue,
				Min:    0,
				Max:    100,
				Sizing: gui.FillFit,
				OnChange: func(v float32, ctx gui.EventCtx) {
					appState(ctx.Window).RangeValue = v
					// The write acted on the event, so it is
					// consumed (#1594 review).
					ctx.Consume()
				},
			}),
			// The same value through a custom thumb: both sliders
			// write one state slot, so either drag moves both.
			labeledRow(t, "Custom thumb",
				sliderThumbStylingDemo(t, app)),
		},
	})
}

// sliderThumbStylingDemo is the custom-thumb slider of the slider
// demo page (#1577). Quoted in widget_slider.md under "Thumb Styling".
//
// doc:snippet-begin slider-thumb-styling
// The three thumb styling fields: a border color, a border width and
// a corner radius. An unset field keeps the theme's thumb.

func sliderThumbStylingDemo(t gui.Theme, app *ShowcaseApp) gui.View {
	return gui.Slider(gui.SliderCfg{
		ID:               "slider-thumb-styling",
		Value:            app.RangeValue,
		Min:              0,
		Max:              100,
		Sizing:           gui.FillFit,
		ColorThumbBorder: t.ColorAccent,
		// The literals are the demo: explicit pixels are what these
		// fields exist to take.
		SizeBorderThumb: gui.BorderPx(2), // ergonomics-audit:spacing — demo of an explicit border width
		RadiusThumb:     gui.RadiusSmall,
		OnChange: func(v float32, ctx gui.EventCtx) {
			appState(ctx.Window).RangeValue = v
			// The write acted on the event, so it is consumed
			// (#1594 review).
			ctx.Consume()
		},
	})
}

// doc:snippet-end slider-thumb-styling
