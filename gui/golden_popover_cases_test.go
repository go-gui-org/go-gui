package gui

// goldenPopoverCases records open popovers. Kept out of
// golden_cases_test.go, which is past the file-size limit.
func goldenPopoverCases() []goldenCase {
	panel := func(id string, p Placement) func(*Window) View {
		return func(w *Window) View {
			PopoverShow(id, w)
			return goldenWideColumn(Popover(w, PopoverCfg{
				ID:         id,
				OverlayCfg: OverlayCfg{Placement: p},
				Trigger: func(func(EventCtx)) View {
					return Text(TextCfg{Text: "Trigger"})
				},
				Content: []View{Text(TextCfg{Text: "Panel body"})},
			}))
		}
	}
	menuButton := func(w *Window) View {
		MenuButtonShow("mb", w)
		return goldenWideColumn(MenuButton(w, MenuButtonCfg{
			ID:    "mb",
			Label: "Actions",
			Items: []MenuItemCfg{
				{ID: "open", Text: "Open"},
				{ID: "save", Text: "Save"},
				{ID: "close", Text: "Close"},
			},
		}))
	}
	return []goldenCase{
		{
			// A menu button with its menu open (#1575).
			name:    "menu_button_open",
			build:   menuButton,
			focusID: "mb:popup",
		},
		{
			// Open under its trigger, the default placement (#1575).
			name:    "popover_open",
			build:   panel("pop", PlacementBottomStart),
			focusID: "pop:popup",
		},
		{
			// Open to the right of its trigger, centered on it.
			name:    "popover_open_right_center",
			build:   panel("pop", PlacementRightCenter),
			focusID: "pop:popup",
		},
	}
}
