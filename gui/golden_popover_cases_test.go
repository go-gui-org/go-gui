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
	menuChecks := func(w *Window) View {
		MenuButtonShow("mc", w)
		return goldenWideColumn(MenuButton(w, MenuButtonCfg{
			ID:    "mc",
			Label: "View",
			Items: []MenuItemCfg{
				MenuItemCheck("wrap", "Word wrap", true),
				MenuItemCheck("ruler", "Ruler", false),
				MenuSeparator(),
				MenuItemRadio("small", "Small", false),
				MenuItemRadio("large", "Large", true),
			},
		}))
	}
	return []goldenCase{
		{
			// Check and radio items in a menu (#1575).
			name:    "menu_check_items",
			build:   menuChecks,
			focusID: "mc:popup",
		},
		{
			// A menu button with its menu open (#1575).
			name:    "menu_button_open",
			build:   menuButton,
			focusID: "mb:popup",
		},
		{
			// A warning alert over a dimmed window (#1575).
			name:  "alert_warning",
			build: alertCase(AlertWarning),
		},
		{
			// A critical alert: the icon takes the error color.
			name:  "alert_critical",
			build: alertCase(AlertCritical),
		},
		{
			// A drawer on the start edge over a dimmed window (#1575).
			name:  "drawer_start",
			build: drawerCase(DrawerStart),
		},
		{
			// A drawer on the bottom edge.
			name:  "drawer_bottom",
			build: drawerCase(DrawerBottom),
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

// alertCase opens an alert on the first build. The harness has no event
// loop to call w.Alert, so the build does it once.
func alertCase(level NativeAlertLevel) func(*Window) View {
	return func(w *Window) View {
		if !w.DialogIsVisible() {
			w.Alert(AlertCfg{Title: "Disk almost full", Body: "Free space before you save.", Level: level})
		}
		return Column(ContainerCfg{Padding: NoPadding, SizeBorder: NoBorder})
	}
}

// drawerCase opens a drawer on the first build, as alertCase does.
func drawerCase(edge DrawerEdge) func(*Window) View {
	return func(w *Window) View {
		if !w.DialogIsVisible() {
			w.Drawer(DrawerCfg{
				Title: "Filters",
				Edge:  edge,
				Size:  200,
				Content: func(*Window) View {
					return Text(TextCfg{Text: "Pick a filter"})
				},
			})
			// The slide-in is not stepped here: record the panel at rest.
			w.dialogCfg.drawerHidden = 0
			// The tween would otherwise tick on the animation goroutine and race
			// the recorded frame.
			w.AnimationRemove(drawerSlideAnimID)
		}
		return Column(ContainerCfg{Padding: NoPadding, SizeBorder: NoBorder})
	}
}
