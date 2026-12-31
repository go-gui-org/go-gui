package datagrid

import (
	gg "github.com/go-gui-org/go-gui/gui"
)

// The toolbar is the band above the header: the quick filter and the
// Columns button on the left, the CRUD buttons and status after them
// (#1451). It is one line when both groups fit side by side, and two
// when they do not: then the CRUD group moves to the second line.
//
// A Wrap container would break the line by itself, but it does not
// stretch a Fill child after the break, so the search input could not
// take the room of its line. Each line is a plain row instead, and the
// grid picks one or two lines from the widths the last frame measured
// (dataGridToolbarAmend). The first frame has no measure and shows two.
// Since the build knows the line count, the scroll math knows the
// toolbar's height without measuring it.

// dataGridQuickFilterWidth is the width the quick filter's input grows
// to when its line has room. It shrinks to dataGridQuickFilterMinWidth
// in a narrow grid.
const dataGridQuickFilterWidth = float32(240)

// dataGridDefaultColumnChooserMaxHeight is the tallest the column
// chooser popup grows when DataGridCfg.ColumnChooserMaxHeight is 0. A
// grid with more columns than fit scrolls the popup.
const dataGridDefaultColumnChooserMaxHeight = float32(320)

// dataGridColumnChooserMinRoom is the least height the popup keeps when
// the room beside the Columns button is smaller. The float then moves
// into the window and may cover the button.
const dataGridColumnChooserMinRoom = float32(80)

// dataGridToolbarMeasure is what the last frame measured of a toolbar:
// the room inside a line, and the room one line needs for both groups,
// with the input at dataGridQuickFilterWidth.
type dataGridToolbarMeasure struct {
	room float32
	need float32
}

// dataGridToolbarHasSearch reports whether the toolbar has its first
// group: the quick filter, the Columns button, or both.
func dataGridToolbarHasSearch(cfg *DataGridCfg) bool {
	return cfg.ShowQuickFilter || cfg.ShowColumnChooser
}

// dataGridToolbarLines is the number of lines the toolbar takes this
// frame: 0 without a toolbar, 2 when both groups are shown and did not
// fit on one line in the last frame, else 1.
func dataGridToolbarLines(w *gg.Window, cfg *DataGridCfg, crudEnabled bool) int {
	search := dataGridToolbarHasSearch(cfg)
	switch {
	case !search && !crudEnabled:
		return 0
	case !search || !crudEnabled:
		return 1
	}
	dataGridToolbarCountOf(w).add()
	m, ok := gg.StateMap[string, dataGridToolbarMeasure](w, nsDgToolbar, capModerate).Get(cfg.ID)
	if ok && m.need <= m.room {
		return 1
	}
	return 2
}

// dataGridToolbarLineHeight is the height of one toolbar line: one
// header, and at least what its controls need (issue #1456). The
// controls in it fill it less dataGridBarInset at the top and the
// bottom, so all of them have one height.
func dataGridToolbarLineHeight(cfg *DataGridCfg) float32 {
	return f32Max(dataGridHeaderHeight(cfg), cfg.toolbarMin)
}

// dataGridToolbar builds the toolbar in lines lines (1 or 2). crud is
// the CRUD group or nil.
func dataGridToolbar(cfg *DataGridCfg, w *gg.Window, lines int, crud gg.View, focusID string) gg.View {
	toolbarID := gg.ScopeID(cfg.ID, "toolbar")
	var search gg.View
	if dataGridToolbarHasSearch(cfg) {
		search = dataGridToolbarSearch(cfg, w, focusID)
	}
	content := make([]gg.View, 0, 2)
	switch {
	case lines == 2:
		content = append(content,
			dataGridToolbarLine(cfg, gg.ScopeIDN(toolbarID, "line", 0), []gg.View{search}),
			dataGridToolbarLine(cfg, gg.ScopeIDN(toolbarID, "line", 1), []gg.View{crud}))
	case search != nil && crud != nil:
		content = append(content,
			dataGridToolbarLine(cfg, gg.ScopeIDN(toolbarID, "line", 0), []gg.View{search, crud}))
	case search != nil:
		content = append(content,
			dataGridToolbarLine(cfg, gg.ScopeIDN(toolbarID, "line", 0), []gg.View{search}))
	default:
		content = append(content,
			dataGridToolbarLine(cfg, gg.ScopeIDN(toolbarID, "line", 0), []gg.View{crud}))
	}
	var amend func(gg.EventCtx)
	if search != nil && crud != nil {
		amend = dataGridToolbarAmend(cfg.ID, cfg.ShowQuickFilter, lines, dataGridToolbarCountOf(w))
	}
	return gg.Column(gg.ContainerCfg{
		ID:          toolbarID,
		Sizing:      gg.FillFit,
		Color:       gg.ColorTransparent,
		SizeBorder:  gg.NoBorder,
		Padding:     gg.NoPadding,
		Spacing:     gg.NoSpacing,
		AmendLayout: amend,
		Content:     content,
	})
}

// dataGridToolbarLine is one line of the toolbar. Like a bar row it
// scrolls sideways when even its smallest content is wider than the
// grid, so the toolbar never makes the grid wider than a narrow parent
// (#1368). A wheel over it scrolls nothing: the line moves sideways
// only, and the rows are not its to scroll (#1451).
func dataGridToolbarLine(cfg *DataGridCfg, id string, content []gg.View) gg.View {
	return gg.Row(gg.ContainerCfg{
		ID:            id,
		Scrollable:    true,
		ScrollMode:    gg.ScrollHorizontalOnly,
		ScrollbarCfgX: &dataGridBarScrollbarX,
		ScrollbarCfgY: &dataGridBarScrollbarY,
		Height:        dataGridToolbarLineHeight(cfg),
		Sizing:        gg.FillFixed,
		Color:         gg.ColorTransparent,
		SizeBorder:    gg.NoBorder,
		Padding:       dataGridBarPadding(cfg),
		Spacing:       gg.SpacingMedium,
		VAlign:        gg.VAlignMiddle,
		Content:       content,
	})
}

// dataGridToolbarAmend measures the toolbar of grid gridID after
// arrange and stores what the next frame picks its line count from.
// When the count it would pick is not the one this frame used, it asks
// for one more frame. Neither figure depends on the line count, so the
// next frame keeps it. The hook runs under the frame lock:
// InvalidateLayout only sets a flag, so it is safe here.
//
// When a pass has more such toolbars than the measure map holds, a grid
// with no entry in the full map asks for no frame, as in
// dataGridViewportAmend: each frame would evict the entry of another
// grid, and the requests would not end. Such a grid keeps two lines
// until a frame finds its entry.
func dataGridToolbarAmend(gridID string, quick bool, lines int,
	count *dataGridViewportCount) func(gg.EventCtx) {
	searchID := gg.ScopeID(gridID, "toolbar", "search")
	inputID := gg.ScopeID(gridID, "quick_filter")
	crudID := gg.ScopeID(gridID, "crud")
	return func(ctx gg.EventCtx) {
		if len(ctx.Layout.Children) == 0 {
			return
		}
		line := ctx.Layout.Children[0].Shape
		search, ok := ctx.Layout.FindByID(searchID)
		if !ok {
			return
		}
		crud, ok := ctx.Layout.FindByID(crudID)
		if !ok {
			return
		}
		need := line.Spacing + crud.Shape.Width + search.Shape.Padding.Width()
		n := 0
		for i := range search.Children {
			c := search.Children[i].Shape
			if c.Float {
				continue
			}
			n++
			if c.ID == inputID {
				continue
			}
			need += c.Width
		}
		if n > 1 {
			need += search.Shape.Spacing * float32(n-1)
		}
		if quick {
			need += dataGridQuickFilterWidth
		}
		m := dataGridToolbarMeasure{
			room: line.Width - line.Padding.Width(),
			need: need,
		}
		count.amended = true
		measures := gg.StateMap[string, dataGridToolbarMeasure](ctx.Window, nsDgToolbar, capModerate)
		crowded := count.grids > capModerate &&
			measures.Len() >= capModerate && !measures.Contains(gridID)
		measures.Set(gridID, m)
		if crowded {
			return
		}
		want := 2
		if m.need <= m.room {
			want = 1
		}
		if want != lines {
			ctx.Window.InvalidateLayout()
		}
	}
}

// dataGridToolbarCountOf returns the window's count of the toolbars in
// one view pass that pick their line count from a measure: those with
// both groups. It works as dataGridViewportCountOf does.
func dataGridToolbarCountOf(w *gg.Window) *dataGridViewportCount {
	sm := gg.StateMap[string, *dataGridViewportCount](w, nsDgToolbarCount, 1)
	count, ok := sm.Get("")
	if !ok {
		count = &dataGridViewportCount{}
		sm.Set("", count)
	}
	return count
}

// dataGridToolbarSearch is the first group of the toolbar: the quick
// filter's input, match count and Clear button, then the Columns
// button. It takes the room its line leaves, so the input grows up to
// dataGridQuickFilterWidth.
//
// A click on its empty room goes on to the grid, which takes the focus
// as it does for a click on the header's empty room. The old quick
// filter band handed such a click to its input; this group stretches
// to the CRUD buttons, so that put the caret in a field far from the
// click (#1451).
func dataGridToolbarSearch(cfg *DataGridCfg, w *gg.Window, focusID string) gg.View {
	content := make([]gg.View, 0, 4)
	if cfg.ShowQuickFilter {
		content = append(content, dataGridQuickFilterParts(cfg, w)...)
	}
	if cfg.ShowColumnChooser {
		content = append(content, dataGridColumnChooser(cfg, w, focusID))
	}
	return gg.Row(gg.ContainerCfg{
		ID:         gg.ScopeID(cfg.ID, "toolbar", "search"),
		Sizing:     gg.FillFill,
		Color:      gg.ColorTransparent,
		SizeBorder: gg.NoBorder,
		Padding:    gg.NoPadding,
		Spacing:    gg.SpacingSmall,
		VAlign:     gg.VAlignMiddle,
		Content:    content,
	})
}

// --- Column chooser ---

// dataGridColumnChooser is the Columns button and, while it is open,
// the popup under it with one switch per column (#1451). The popup
// takes the theme's popover look: ColorPanel, ColorBorder, RadiusMedium
// and ShadowPopover. Escape closes it, and so does focus moving
// anywhere but the popup and the button.
func dataGridColumnChooser(cfg *DataGridCfg, w *gg.Window, focusID string) gg.View {
	gridID := cfg.ID
	buttonID := gg.ScopeID(gridID, "column_chooser")
	popupID := gg.ScopeID(gridID, "col-chooser")
	open := gg.StateMap[string, bool](w, nsDgChooserOpen, capModerate).GetOr(gridID, false)
	content := make([]gg.View, 0, 2)
	content = append(content, dataGridBarButton(buttonID,
		gg.CurrentLocale().StrColumns+" ▾", cfg.TextStyleFilter, false, cfg.sounds.click,
		func(ctx gg.EventCtx) {
			if dataGridToggleColumnChooserOpen(gridID, ctx.Window) {
				// Open at the top: the highlight starts on the first
				// switch, and a scroll left from the last opening would
				// hide it.
				gg.StateMap[string, int](ctx.Window, nsDgChooserActive, capModerate).Delete(gridID)
				ctx.Window.ScrollVerticalTo(popupID, 0)
				gg.StateMap[string, float32](ctx.Window, nsDgChooserRoom, capModerate).
					Set(gridID, dataGridColumnChooserRoom(ctx))
				ctx.Window.SetFocus(popupID)
			} else if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
		}))
	if open {
		content = append(content, dataGridColumnChooserPopup(cfg, w, buttonID, popupID))
	}
	return gg.Column(gg.ContainerCfg{
		Sizing:     gg.FitFill,
		Color:      gg.ColorTransparent,
		SizeBorder: gg.NoBorder,
		Padding:    gg.NoPadding,
		Spacing:    gg.NoSpacing,
		Content:    content,
	})
}

// dataGridColumnChooserRoom is the room for the popup beside the Columns
// button, below it or above it, whichever is more. ctx is the button's
// click: its layout is the button as the last frame placed it, and the
// popup hangs off the button's parent.
func dataGridColumnChooserRoom(ctx gg.EventCtx) float32 {
	if ctx.Layout == nil {
		return 0
	}
	box := ctx.Layout.Shape
	if ctx.Layout.Parent != nil {
		box = ctx.Layout.Parent.Shape
	}
	_, winH := ctx.Window.WindowSize()
	below := float32(winH) - (box.Y + box.Height) - dataGridBarInset
	above := box.Y - dataGridBarInset
	return max(below, above)
}

// dataGridColumnChooserMaxHeight is the popup's height cap: the grid's
// ColumnChooserMaxHeight, no more than the room beside the button when
// it opened (dataGridColumnChooserMinRoom at least) and no more than the
// window. A popup taller than the window would run past its edge, and
// the switches there could not be scrolled into view.
func dataGridColumnChooserMaxHeight(cfg *DataGridCfg, w *gg.Window) float32 {
	h := cfg.ColumnChooserMaxHeight
	if room, ok := gg.StateMap[string, float32](w, nsDgChooserRoom, capModerate).Get(cfg.ID); ok {
		h = min(h, max(room, dataGridColumnChooserMinRoom))
	}
	if _, winH := w.WindowSize(); winH > 0 {
		h = min(h, float32(winH))
	}
	return h
}

// dataGridColumnChooserMaxWidth keeps the popup inside the window. A
// title wider than that is cut off at the popup's edge: a Toggle draws
// its own label on one line. 0, no cap, for a window with no size.
func dataGridColumnChooserMaxWidth(w *gg.Window) float32 {
	winW, _ := w.WindowSize()
	return float32(max(winW, 0))
}

// dataGridColumnChooserPopup is the open chooser: a float under the
// Columns button that flips above it when there is no room below.
//
// It works like a menu: the popup keeps the focus, and its switches
// take none. A switch that held the focus would get the Escape key, and
// a key goes to the focused shape only. Up and Down move the
// highlighted switch, Space and Enter flip it, Escape closes the popup
// and hands the focus back to the button. A click flips a switch and
// moves the highlight there.
//
// It grows to dataGridColumnChooserMaxHeight and scrolls past that. Up
// and Down scroll the highlighted switch into view.
func dataGridColumnChooserPopup(cfg *DataGridCfg, w *gg.Window, buttonID, popupID string) gg.View {
	t := gg.CurrentTheme()
	gridID := cfg.ID
	cols := make([]GridColumnCfg, 0, len(cfg.Columns))
	for _, col := range cfg.Columns {
		if col.ID != "" {
			cols = append(cols, col)
		}
	}
	activeMap := gg.StateMap[string, int](w, nsDgChooserActive, capModerate)
	// Default 0: absent entry highlights the first switch.
	active := min(activeMap.GetOr(gridID, 0), len(cols)-1)
	onHidden := cfg.OnHiddenColumnsChange
	flip := func(i int) func(gg.EventCtx) {
		inner := dataGridMakeColumnChooserOnClick(onHidden,
			cfg.HiddenColumnIDs, cfg.Columns, cols[i].ID, popupID)
		return func(ctx gg.EventCtx) {
			gg.StateMap[string, int](ctx.Window, nsDgChooserActive, capModerate).Set(gridID, i)
			inner(ctx)
		}
	}
	options := make([]gg.View, 0, len(cols))
	for i, col := range cols {
		fill := gg.ColorTransparent
		if i == active {
			fill = t.ColorHover
		}
		options = append(options, gg.Row(gg.ContainerCfg{
			Sizing:     gg.FillFit,
			Color:      fill,
			Hover:      gg.HoverStyle{Color: t.ColorHover},
			Radius:     gg.RadiusSmall,
			SizeBorder: gg.NoBorder,
			Padding:    t.PaddingSmall,
			Content: []gg.View{gg.Checkbox(gg.CheckboxCfg{
				ID:            gg.ScopeID(popupID, col.ID),
				FocusDisabled: true,
				Label:         col.Title,
				Selected:      !cfg.HiddenColumnIDs[col.ID],
				Disabled:      onHidden == nil,
				// Forwarded, not resolved: Toggle picks the on/off
				// role from its own state (issue #467).
				Sound:         cfg.Sound,
				SoundDisabled: cfg.SoundDisabled,
				OnClick:       flip(i),
			})},
		}))
	}
	// Each row has the small padding too. Together they leave room for the
	// scrollbar, which draws over the right side of the popup.
	pad := t.PaddingSmall
	pad.Right = max(pad.Right, t.ScrollbarStyle.Size+t.ScrollbarStyle.GapEdge-pad.Right)
	return gg.Column(gg.ContainerCfg{
		ID:            popupID,
		Focusable:     true,
		FocusSkip:     true,
		Float:         true,
		FloatAnchor:   gg.FloatBottomLeft,
		FloatTieOff:   gg.FloatTopLeft,
		FloatOffsetY:  dataGridBarInset,
		FloatAutoFlip: true,
		Sizing:        gg.FitFit,
		MaxHeight:     dataGridColumnChooserMaxHeight(cfg, w),
		MaxWidth:      dataGridColumnChooserMaxWidth(w),
		Scrollable:    true,
		ScrollMode:    gg.ScrollVerticalOnly,
		Color:         t.ColorPanel,
		ColorBorder:   t.ColorBorder,
		Radius:        gg.RadiusMedium,
		Shadow:        t.Cfg.ShadowPopover,
		Padding:       pad,
		Spacing:       gg.NoSpacing,
		A11YRole:      gg.AccessRoleGroup,
		A11YCfg:       gg.A11YCfg{A11YLabel: gg.CurrentLocale().StrColumns},
		// The popup stops the hover, so the grid under it gets none (#1724).
		// The color is the resting fill, so nothing changes on screen, and a
		// HoverStyle keeps a move inside the popup free of a rebuild.
		Hover: gg.HoverStyle{Color: t.ColorPanel},
		OnKeyDown: func(ctx gg.EventCtx) {
			switch ctx.Event.KeyCode {
			case gg.KeyEscape:
				gg.StateMap[string, bool](ctx.Window, nsDgChooserOpen, capModerate).Set(gridID, false)
				ctx.Window.SetFocus(buttonID)
			case gg.KeyTab:
				// The popup is not a tab stop, so traversal from it
				// would start over at the window's first or last stop.
				// Close it and leave the key unconsumed: traversal goes
				// on from the Columns button.
				gg.StateMap[string, bool](ctx.Window, nsDgChooserOpen, capModerate).Set(gridID, false)
				ctx.Window.SetFocus(buttonID)
				return
			case gg.KeyUp, gg.KeyDown:
				next := active + 1
				if ctx.Event.KeyCode == gg.KeyUp {
					next = active - 1
				}
				next = max(0, min(next, len(cols)-1))
				gg.StateMap[string, int](ctx.Window, nsDgChooserActive, capModerate).Set(gridID, next)
				dataGridChooserReveal(ctx, popupID, next)
			case gg.KeySpace, gg.KeyEnter:
				if active >= 0 {
					flip(active)(ctx)
				}
			default:
				return
			}
			ctx.Consume()
		},
		AmendLayout: func(ctx gg.EventCtx) {
			if f := ctx.Window.FocusID(); f == popupID || f == buttonID {
				return
			}
			// Focus left: close, and build the frame without the popup.
			// The hook runs under the frame lock: InvalidateLayout only
			// sets a flag, so it is safe here.
			gg.StateMap[string, bool](ctx.Window, nsDgChooserOpen, capModerate).Set(gridID, false)
			ctx.Window.InvalidateLayout()
		},
		Content: options,
	})
}

// dataGridChooserReveal scrolls the open chooser popup popupID by the
// least amount that shows its switch row i whole. It reads the popup
// as the last frame placed it: ctx.Layout is the popup, which has the
// focus, and its first children are the switch rows.
func dataGridChooserReveal(ctx gg.EventCtx, popupID string, i int) {
	popup := ctx.Layout
	if popup == nil || i < 0 || i >= len(popup.Children) {
		return
	}
	row := popup.Children[i].Shape
	top := popup.Shape.Y + popup.Shape.Padding.Top
	bottom := popup.Shape.Y + popup.Shape.Height - popup.Shape.Padding.Bottom
	switch {
	case row.Y < top:
		ctx.Window.ScrollVerticalBy(popupID, top-row.Y)
	case row.Y+row.Height > bottom:
		ctx.Window.ScrollVerticalBy(popupID, bottom-(row.Y+row.Height))
	}
}
