package gui

// layoutTabOverflow is the TabMenu form of layoutOverflow (#1472). It differs
// in two ways: the selected tab is never hidden, and the strip fills again
// after the hide, so the baseline filler or the stretched tabs take the room
// that the hidden tabs and trigger leave.
//
// The children are the tabs, then the filler when shape.tabFiller is set, then
// the trigger. shape.tabKeep is one past the child index of the selected tab,
// or 0.
func layoutTabOverflow(layout *Layout, w *Window) {
	trigger := prevFlowChild(layout, len(layout.Children))
	end := trigger // one past the last tab
	if layout.Shape.tabFiller {
		end = prevFlowChild(layout, trigger)
	}
	if end <= 0 {
		// No tabs: no menu to open.
		if trigger >= 0 {
			hideOverflowChild(&layout.Children[trigger])
			w.scratch.beginFillPass()
			layoutFillWidths(layout, &w.scratch)
		}
		// Drop a stale count and a menu left open by earlier items, so
		// restoring items starts closed at the fresh count.
		om := w.overflow()
		id := layout.Shape.idKey()
		if old, ok := om.Get(id); !ok || old != 0 {
			om.Set(id, 0)
			StateMap[string, bool](w, nsSelect, capModerate).Delete(id)
			w.markLayoutRefresh(refreshOverflow)
		}
		return
	}
	keep := int(layout.Shape.tabKeep) - 1
	if keep >= end {
		keep = -1
	}

	available := layout.Shape.Width - layout.Shape.paddingWidth()
	spacing := layout.Shape.Spacing

	// The width of all tabs, without the trigger.
	var total float32
	for i := range end {
		if s := layout.Children[i].Shape; !skipLayoutChild(s) {
			total += s.Width + spacing
		}
	}
	total -= spacing

	// visible is the child index where hiding starts.
	visible := end
	if total <= available+f32Tolerance {
		hideOverflowChild(&layout.Children[trigger])
	} else {
		budget := available - layout.Children[trigger].Shape.Width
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
				hideOverflowChild(&layout.Children[i])
			}
		}
	}

	w.scratch.beginFillPass()
	layoutFillWidths(layout, &w.scratch)
	layout.Shape.contentW = computeContentWidth(layout)

	om := w.overflow()
	id := layout.Shape.idKey()
	if old, ok := om.Get(id); !ok || old != visible {
		om.Set(id, visible)
		StateMap[string, bool](w, nsSelect, capModerate).Delete(id)
		w.markLayoutRefresh(refreshOverflow)
	}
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
