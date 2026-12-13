package gui

import "slices"

// tabStrip is the resolved input of the strip that TabBar and TabControl
// share. item is a func so neither caller copies its item slice.
type tabStrip struct {
	item      func(int) TabBarItem
	onSelect  func(string, EventCtx)
	onReorder func(string, string, EventCtx)

	// id is the effective ID that scopes tab IDs and drag state. focusID
	// is what a press focuses; empty focuses nothing.
	id       string
	focusID  string
	selected string

	textStyle         TextStyle
	textStyleSelected TextStyle
	textStyleDisabled TextStyle
	colors            ColorSet
	padding           Padding

	count int
	// inStrip, when not 0, limits a drag to the first inStrip-1 tabs and the
	// selected one: TabMenu hides the rest.
	inStrip int
	// selectedChild is set by build: the index of the selected tab's view,
	// or -1. Drag gaps can sit before it.
	selectedChild int

	sizeBorder float32
	radius     float32
	sound      SoundCue

	minTabWidth float32
	// cap is the narrowed tab that a drag holds.
	cap tabCap

	soundDisabled bool
	// holdStrip is set while a TabMenu drag runs: build leaves out the tabs
	// that are not in the strip.
	holdStrip bool
	shrink    bool
	// cutLabels ends a narrowed label with an ellipsis.
	cutLabels         bool
	disabled          bool
	reorderable       bool
	tabsFocusDisabled bool

	variant TabVariant
	width   TabWidth
}

// build returns the tab views, the index of the selected item (-1 when no
// tab is enabled) and the strip's key handler.
//
//nolint:gocyclo // complex widget layout
func (ts *tabStrip) build(w *Window) ([]View, int, func(EventCtx)) {
	// Build tab navigation arrays.
	tabNavIDs := make([]string, ts.count)
	tabNavDisabled := make([]bool, ts.count)
	for i := range ts.count {
		item := ts.item(i)
		tabNavIDs[i] = item.ID
		tabNavDisabled[i] = item.Disabled
	}
	selectedIdx := tabSelectedIndex(tabNavIDs, tabNavDisabled, ts.selected)

	// keepIdx is the tab that is in a TabMenu strip wherever it is. The
	// press that starts a drag selects its tab, so the drag holds the one
	// from before: the strip, and the drag's list of tabs, must not change
	// under it.
	keepIdx := selectedIdx
	if ts.reorderable && ts.inStrip > 0 {
		kept := StateMap[string, int](w, nsTabKeep, capModerate)
		if !ts.holdStrip {
			kept.Set(ts.id, selectedIdx)
		} else if i, ok := kept.Get(ts.id); ok {
			keepIdx = i
		}
	}
	inStrip := func(i int) bool {
		return ts.inStrip == 0 || i < ts.inStrip-1 || i == keepIdx
	}

	// Reorderable-specific state.
	var tabIDs, tabLayoutIDs []string
	// moveIDs are the tabs that the Alt+arrow keys reorder.
	var moveIDs []string
	var tabDragIdx map[int]int
	var drag dragReorderState
	var dragging bool
	onReorderStrip := ts.onReorder

	if ts.reorderable {
		tabIDs = make([]string, 0, ts.count)
		tabLayoutIDs = make([]string, 0, ts.count)
		tabDragIdx = make(map[int]int)
		di := 0
		for i, id := range tabNavIDs {
			if !tabNavDisabled[i] && !ts.disabled {
				moveIDs = append(moveIDs, id)
				if !inStrip(i) {
					continue
				}
				tabIDs = append(tabIDs, id)
				tabLayoutIDs = append(tabLayoutIDs, tabButtonID(ts.id, id))
				tabDragIdx[i] = di
				di++
			}
		}
		drag, onReorderStrip = ts.dragState(w, tabNavIDs, tabIDs)
		dragging = drag.active && !drag.cancelled
	}

	viewCap := ts.count + 1
	if ts.reorderable {
		viewCap += 3
	}
	views := make([]View, 0, viewCap)
	var ghostView View
	ts.selectedChild = -1

	var equalWidth float32
	if ts.width == TabWidthEqual {
		equalWidth = ts.widestTab(w)
	}

	for i := range ts.count {
		if ts.holdStrip && !inStrip(i) {
			continue
		}
		item := ts.item(i)
		isSelected := i == selectedIdx
		isDisabled := ts.disabled || item.Disabled

		dragIdx, drags := tabDragIdx[i]

		// Reorderable: insert gap before current drag position.
		if dragging && drags && dragIdx == drag.currentIndex {
			views = append(views,
				dragReorderGapView(drag, dragReorderHorizontal))
		}

		style := ts.textStyle
		if isDisabled {
			style = ts.textStyleDisabled
		} else if isSelected {
			style = ts.textStyleSelected
		}

		a11yState := AccessStateNone
		if isSelected {
			a11yState = AccessStateSelected
		}

		// A disabled tab gets no handler, so it gets no cue either;
		// picking a tab is choosing one of several, which is the
		// selection role (issue #467).
		tabSound := SoundNone
		if !isDisabled {
			tabSound = resolveSoundCue(
				guiTheme.Sounds.Selection, ts.sound, ts.soundDisabled)
		}

		var onClick func(EventCtx)
		if drags {
			onClick = makeTabDragClick(ts.id, dragIdx,
				item.ID, tabIDs, onReorderStrip, tabLayoutIDs,
				ts.onSelect, ts.focusID, tabSound)
		} else if !isDisabled {
			onClick = makeTabOnClick(ts.onSelect, item.ID, ts.focusID)
		}

		bc := ButtonCfg{
			ID:        tabButtonID(ts.id, item.ID),
			A11YRole:  AccessRoleTabItem,
			A11YState: a11yState,
			A11YCfg:   A11YCfg{A11YLabel: item.Label},
			Color:     ts.colors.Base,
			// Fully resolved by the caller's defaults; Button fills
			// anything still unset from its own theme. The selected and
			// disabled fills come from the same set through pick (#741):
			// a selected tab reacts to hover and press, derived from
			// Selected.
			Colors:        ts.colors,
			selected:      isSelected,
			Padding:       ts.padding,
			SizeBorder:    BorderPx(ts.sizeBorder),
			Radius:        RadiusPx(ts.radius),
			Disabled:      isDisabled,
			FocusDisabled: ts.tabsFocusDisabled,
			OnClick:       onClick,
			// SoundDisabled as well as Sound: ButtonCfg resolves its
			// own precedence, and a resolved SoundNone reads there as
			// "unset" and falls back to the theme. Saying both makes
			// silence stick.
			Sound:         tabSound,
			SoundDisabled: tabSound == SoundNone,
			MinWidth:      equalWidth,
		}
		if ts.width == TabWidthStretch {
			bc.Sizing = FillFit
		}
		// A drag does not measure, so the narrowed tab keeps its width here.
		// The cap holds the effective ID, which is what tabButtonID gives.
		if ts.holdStrip && ts.cap.width > 0 && ts.cap.id == bc.ID {
			bc.MaxWidth = ts.cap.width
		}
		if ts.shrink {
			ts.shrinkTab(w, &bc, item.Label, equalWidth)
		}
		label := Text(TextCfg{
			Text: item.Label, TextStyle: style, ellipsis: ts.cutLabels,
		})
		if ts.variant == TabBoxed {
			bc.Content = []View{label}
		} else {
			ts.lineTab(&bc, label, isSelected)
		}
		tabBtn := Button(bc)

		// Reorderable: skip source item (becomes ghost).
		if dragging && drags && dragIdx == drag.sourceIndex {
			ghostView = tabBtn
			continue
		}

		if isSelected {
			ts.selectedChild = len(views)
		}
		views = append(views, tabBtn)
	}

	// Trailing reorderable elements.
	if ts.reorderable && dragging {
		if drag.currentIndex >= len(tabIDs) {
			views = append(views,
				dragReorderGapView(drag, dragReorderHorizontal))
		}
		if ghostView != nil {
			views = append(views, dragReorderGhostView(drag, ghostView))
		}
	}

	// The baseline runs on past the last tab. Stretched tabs leave no room
	// there, and a filler would take a share of the width from them.
	if ts.hasFiller() {
		views = append(views, Column(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			VAlign:     VAlignBottom,
			Content:    []View{tabLine(ts.lineSize(), ts.colors.Border)},
		}))
	}

	// Closure captures: copy out of ts so the handler does not keep it.
	controlID, focusID, selected := ts.id, ts.focusID, ts.selected
	// The reorder keys move the tab shown as selected, which is not
	// ts.selected when that is empty, unknown or disabled.
	shownID := ""
	if selectedIdx >= 0 {
		shownID = tabNavIDs[selectedIdx]
	}
	disabled, reorderable := ts.disabled, ts.reorderable
	onSelect, onReorder := ts.onSelect, ts.onReorder
	// Resolved at generation time: the Alt+arrow reorder commits with
	// a nil Layout, so it carries its cue by value (issue #468).
	dropCue := resolveSoundCue(
		guiTheme.Sounds.Selection, ts.sound, ts.soundDisabled)

	onKeyDown := func(ctx EventCtx) {
		if reorderable {
			if dragReorderEscape(controlID, ctx.Event.KeyCode, ctx.Window) {
				ctx.Consume()
				return
			}
			for idx, id := range moveIDs {
				if id == shownID {
					if dragReorderKeyboardMove(
						tabArrowKey(ctx.Event.KeyCode, ctxRTL(ctx)), ctx.Event.Modifiers,
						dragReorderHorizontal,
						idx, moveIDs, onReorder, dropCue, ctx.Window) {
						ctx.Consume()
						return
					}
					break
				}
			}
		}
		tabControlOnKeydown(disabled, tabNavIDs, tabNavDisabled, selected,
			onSelect, focusID, ctxRTL(ctx), ctx.Event, ctx.Window)
	}
	return views, selectedIdx, onKeyDown
}

// fullListReorder turns a drop among the strip tabs into one in the full
// list: the gap after a strip tab is before the tab that follows it there,
// hidden or not.
func fullListReorder(
	id string, onReorder func(string, string, EventCtx), atPress, strip []string,
) func(string, string, EventCtx) {
	if onReorder == nil {
		return nil
	}
	return func(movedID, beforeID string, ctx EventCtx) {
		all := atPress
		if ctx.Window != nil {
			if now, ok := StateMap[string, []string](
				ctx.Window, nsTabOrder, capModerate).Get(id); ok {
				all = now
			}
		}
		prev := ""
		for _, id := range strip {
			if id == beforeID {
				break
			}
			if id != movedID {
				prev = id
			}
		}
		if prev != "" && slices.Contains(all, prev) {
			beforeID = ""
			for _, id := range all[slices.Index(all, prev)+1:] {
				if id != movedID {
					beforeID = id
					break
				}
			}
		}
		onReorder(movedID, beforeID, ctx)
	}
}

// dragState reads the drag of a reorderable strip and returns the handler
// that a press on this frame gives to it.
func (ts *tabStrip) dragState(
	w *Window, all, strip []string,
) (dragReorderState, func(string, string, EventCtx)) {
	onReorder := ts.onReorder
	// A drop after the last tab of a cut strip belongs before the first
	// hidden one.
	if ts.inStrip > 0 && ts.inStrip-1 < ts.count {
		onReorder = fullListReorder(ts.id, ts.onReorder, all, strip)
	}
	drag := dragReorderGet(w, ts.id)
	if drag.started || drag.active {
		// The drop handler is from the press. It reads the order of the
		// latest frame here.
		if ts.inStrip > 0 {
			StateMap[string, []string](w, nsTabOrder, capModerate).
				Set(ts.id, all)
		}
		dragReorderIDsMetaSet(w, ts.id, strip)
	} else if m := StateMapRead[string, []string](w, nsTabOrder); m != nil {
		// No drag: drop the record of an earlier one. The app may change
		// the tabs between drags, and a release that comes before the next
		// frame must read the order the press saw, not this old one.
		m.Delete(ts.id)
	}
	return drag, onReorder
}

// hasFiller reports whether a view after the tabs carries the baseline on.
// Stretched tabs leave no room there.
func (ts *tabStrip) hasFiller() bool {
	return ts.variant != TabBoxed && ts.width != TabWidthStretch
}

// shrinkTab lets a tab give up width down to minTabWidth. The label has no
// minimum of its own (TextCfg.ellipsis), so it gets an ellipsis.
func (ts *tabStrip) shrinkTab(
	w *Window, bc *ButtonCfg, label string, equalWidth float32,
) {
	floor := ts.minTabWidth
	if !f32IsFinite(floor) || floor <= 0 {
		floor = defaultMinTabWidth
	}
	natural := equalWidth
	if natural == 0 {
		natural = ts.tabWidth(w, label)
	}
	bc.Sizing = FillFit
	bc.MinWidth = min(floor, natural)
	// A Fill tab would take a share of the strip's free width. Only a
	// stretched tab may.
	if ts.width != TabWidthStretch {
		bc.Width = natural
		bc.MaxWidth = natural
	}
}

// widestTab returns the width of the widest tab.
func (ts *tabStrip) widestTab(w *Window) float32 {
	var widest float32
	for i := range ts.count {
		widest = f32Max(widest, ts.tabWidth(w, ts.item(i).Label))
	}
	return widest
}

// tabWidth returns the width of one tab. The label is measured in all three
// text styles, so selection or disabling a tab moves nothing.
func (ts *tabStrip) tabWidth(w *Window, label string) float32 {
	text := singleLineDisplayText(label)
	width := w.TextWidth(text, ts.textStyle)
	width = f32Max(width, w.TextWidth(text, ts.textStyleSelected))
	width = f32Max(width, w.TextWidth(text, ts.textStyleDisabled))
	// An underline tab has no border. A lifted tab has the border's room on
	// every tab, selected or not.
	border := ts.sizeBorder
	if ts.variant == TabUnderline {
		border = 0
	}
	return width + ts.padding.Width() + 2*border
}

// lineSize is the height of the baseline of a line or folder strip.
func (ts *tabStrip) lineSize() float32 {
	if ts.variant == TabLifted {
		return ts.sizeBorder
	}
	return underlineSize
}

func tabLine(height float32, c Color) View {
	return container(ContainerCfg{
		Sizing:    FillFixed,
		Height:    height,
		MinHeight: height,
		Color:     c,
		// The baseline is one line. A disabled tab must not dim its part.
		colorDisabled: c,
		Padding:       NoPadding,
		SizeBorder:    NoBorder,
		Radius:        NoRadius,
		SnapAsRule:    SnapRuleBoth,
	})
}

// lineTab turns a boxed tab button into an underline or lifted tab: the
// button loses its box, and its content becomes the label over a piece of
// the baseline. All tabs keep one size, so selection moves nothing.
func (ts *tabStrip) lineTab(bc *ButtonCfg, label View, selected bool) {
	line := ts.lineSize()
	pad := ts.padding
	lineColor := ts.colors.Border

	// The strip draws the selection, not the button's selected fill.
	bc.selected = false
	bc.Padding = NoPadding
	bc.SizeBorder = NoBorder
	bc.Colors.Border = ColorTransparent
	if ts.variant == TabUnderline {
		bc.Radius = NoRadius
		if selected {
			lineColor = ts.colors.Selected
		}
	}

	var amend func(EventCtx)
	showLine := true
	if ts.variant == TabLifted {
		if selected {
			// A folder tab: filled, bordered, and with no line under it.
			showLine = false
			bc.Color = ts.colors.Selected
			bc.Colors = Flat(ts.colors.Selected)
			bc.Colors.Border = ts.colors.Border
			// A caller's disabled fill wins over the selection.
			if ts.colors.Disabled.A == 0 {
				bc.Colors.Disabled = ts.colors.Selected
			} else {
				bc.Colors.Disabled = ts.colors.Disabled
			}
			bc.SizeBorder = BorderPx(ts.sizeBorder)
			// The renderer has one radius for a rect. So the tab reaches
			// past the strip by its radius and border, and the strip
			// clips that part. This runs on the content, because a
			// disabled button runs no caller hook. It sets the height
			// from the content, so a second run changes nothing.
			extra := ts.radius + 2*ts.sizeBorder
			amend = func(ctx EventCtx) {
				ctx.Layout.Parent.Shape.Height = ctx.Layout.Shape.Height + extra
			}
		} else {
			// The room that the selected tab gives to its border.
			pad = NewPadding(pad.Top+line, pad.Right+line,
				pad.Bottom, pad.Left+line)
		}
	}

	content := make([]View, 0, 2)
	content = append(content, Row(ContainerCfg{
		Sizing:      FillFit,
		Padding:     pad,
		SizeBorder:  NoBorder,
		HAlign:      HAlignCenter,
		AmendLayout: opticalCenterLabelText,
		Content:     []View{label},
	}))
	if showLine {
		content = append(content, tabLine(line, lineColor))
	}
	bc.Content = []View{Column(ContainerCfg{
		// A tab can be wider than its label (TabWidth). The label stays
		// centered and the line runs the whole width.
		Sizing:      FillFit,
		Padding:     NoPadding,
		SizeBorder:  NoBorder,
		Spacing:     NoSpacing,
		AmendLayout: amend,
		Content:     content,
	})}
}
