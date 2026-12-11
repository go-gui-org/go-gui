package gui

// tabOverflowState is what a TabMenu strip and its overflow pass share.
type tabOverflowState struct {
	// hidden is the children the pass hid, so that a second sizing pass can
	// bring them back first.
	hidden []int
	// keep is the child index of the selected tab, or -1.
	keep int
	// visible is the child index where hiding starts. The strip's
	// AmendLayout stores it, so a second sizing pass does not store two
	// values per frame.
	visible  int
	measured bool
	// filler is set when a baseline filler follows the tabs.
	filler bool
	// capID is the tab the pass narrowed, and capWidth its width.
	capID    string
	capWidth float32
}

// tabCap is a narrowed tab, held for a drag, which does not measure.
type tabCap struct {
	id    string
	width float32
}

// layoutTabOverflow is the TabMenu form of layoutOverflow (#1472). It differs
// in two ways: the selected tab is never hidden, and the strip fills again
// after the hide, so the baseline filler or the stretched tabs take the room
// that the hidden tabs and trigger leave.
//
// The children are the tabs, then the filler when shape.tab.filler is set, then
// the trigger.
func layoutTabOverflow(layout *Layout, w *Window) {
	st := layout.Shape.tab
	// A Splitter sizes its panes twice, over the same shapes.
	restoreTabChildren(layout, st)
	trigger := prevFlowChild(layout, len(layout.Children))
	end := trigger // one past the last tab
	if st.filler {
		end = prevFlowChild(layout, trigger)
	}
	if end <= 0 {
		// No tabs: no menu to open.
		if trigger >= 0 {
			hideTabChild(layout, st, trigger)
			w.scratch.beginFillPass()
			layoutFillWidths(layout, &w.scratch)
		}
		// A stored count of 0 drops a stale count and a menu left open by
		// earlier items.
		st.visible, st.measured = 0, true
		return
	}
	keep := st.keep
	if keep >= end {
		keep = -1
	}

	available := layout.Shape.Width - layout.Shape.paddingWidth()
	spacing := layout.Shape.Spacing

	// The filler is in the row too, so it has a gap of its own.
	var fillerGap float32
	if st.filler {
		fillerGap = spacing
	}

	// The width of all tabs, without the trigger.
	var total float32
	for i := range end {
		if s := layout.Children[i].Shape; !skipLayoutChild(s) {
			total += s.Width + spacing
		}
	}
	total += fillerGap - spacing

	// visible is the child index where hiding starts.
	visible := end
	if total <= available+f32Tolerance {
		hideTabChild(layout, st, trigger)
	} else {
		budget := available - layout.Children[trigger].Shape.Width - fillerGap
		// A selected tab that is too wide gives the trigger its room, and
		// its label gets an ellipsis.
		if keep >= 0 {
			tab := &layout.Children[keep]
			if capTabWidth(tab, budget-spacing, w) {
				st.capID, st.capWidth = tab.Shape.idKey(), budget-spacing
			}
		}
		// The selected tab keeps its room until the walk reaches it.
		var reserved float32
		if keep >= 0 {
			reserved = layout.Children[keep].Shape.Width + spacing
		}
		used := float32(0)
		for i := range end {
			s := layout.Children[i].Shape
			if skipLayoutChild(s) {
				continue
			}
			if i == keep {
				reserved = 0
			}
			// Each tab in the row is followed by one gap.
			used += s.Width + spacing
			if i != keep && used+reserved > budget+f32Tolerance {
				visible = i
				break
			}
		}
		for i := visible; i < end; i++ {
			if i != keep && !skipLayoutChild(layout.Children[i].Shape) {
				hideTabChild(layout, st, i)
			}
		}
	}

	w.scratch.beginFillPass()
	layoutFillWidths(layout, &w.scratch)
	layout.Shape.contentW = computeContentWidth(layout)

	st.visible, st.measured = visible, true
}

// commitTabOverflow stores what the overflow pass found. It runs from the
// strip's AmendLayout, after the last sizing pass.
func commitTabOverflow(ctx EventCtx) {
	shape := ctx.Layout.Shape
	if shape.tab == nil || !shape.tab.measured {
		return
	}
	visible := shape.tab.visible
	w := ctx.Window
	caps := StateMap[string, tabCap](w, nsTabCap, capModerate)
	caps.Set(shape.idKey(), tabCap{shape.tab.capID, shape.tab.capWidth})
	om := w.overflow()
	id := shape.idKey()
	if old, ok := om.Get(id); !ok || old != visible {
		om.Set(id, visible)
		// The menu closes. If it has focus, the strip takes it back, or
		// focus repair would give it to the first control of the window.
		if w.IsFocus(ScopeID(id, "menu")) {
			w.QueueCommand(func(w *Window) { w.SetFocus(id) })
		}
		StateMap[string, bool](w, nsSelect, capModerate).Delete(id)
		w.markLayoutRefresh(refreshOverflow)
	}
}

func hideTabChild(layout *Layout, st *tabOverflowState, i int) {
	hideOverflowChild(&layout.Children[i])
	st.hidden = append(st.hidden, i)
}

// restoreTabChildren undoes hideTabChild. The width pass before this one has
// measured the child again, and a second measure would add to that. Strip tabs and the trigger take no
// focus and do not clip, so there is nothing more to put back.
func restoreTabChildren(layout *Layout, st *tabOverflowState) {
	for _, i := range st.hidden {
		child := &layout.Children[i]
		child.Shape.shapeType = shapeRectangle
		child.Shape.Clip = false
	}
	st.hidden = st.hidden[:0]
	st.capID, st.capWidth = "", 0
}

// capTabWidth narrows a tab to limit and sizes its content again.
func capTabWidth(tab *Layout, limit float32, w *Window) bool {
	if limit <= 0 || tab.Shape.Width <= limit+f32Tolerance {
		return false
	}
	tab.Shape.Width = limit
	tab.Shape.MinWidth = min(tab.Shape.MinWidth, limit)
	w.scratch.beginFillPass()
	layoutFillWidths(tab, &w.scratch)
	return true
}

// prevFlowChild returns the index of the last child before i that takes room
// in the row, or -1.
func prevFlowChild(layout *Layout, i int) int {
	for i--; i >= 0; i-- {
		if !skipLayoutChild(layout.Children[i].Shape) {
			return i
		}
	}
	return -1
}
