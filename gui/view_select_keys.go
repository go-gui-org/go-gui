package gui

func makeSelectOnKeyDown(
	cfg *SelectCfg, id, scrollID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		selectOnKeyDown(cfg, id, scrollID, ctx.Event, ctx.Window)
		if cfg.OnKeyDown != nil && !ctx.Event.IsHandled {
			cfg.OnKeyDown(ctx)
		}
	}
}

func selectOnKeyDown(
	cfg *SelectCfg, id, scrollID string, e *Event, w *Window,
) {
	ss := StateMap[string, bool](w, nsSelect, capModerate)
	// Default false: absent entry means dropdown not open.
	isOpen := ss.GetOr(id, false)

	// Close on escape or tab. First, so that a list with no items,
	// which a click can still open, closes before Escape goes on to
	// cfg.OnKeyDown.
	if (e.KeyCode == KeyEscape || e.KeyCode == KeyTab) && isOpen {
		ss.Clear()
		e.IsHandled = true
		return
	}

	n := cfg.optionCount()
	if n == 0 {
		return
	}
	sh := StateMap[string, int](w, nsSelectHL, capModerate)

	// Open on space/enter.
	if (e.KeyCode == KeySpace || e.KeyCode == KeyEnter) && !isOpen {
		ss.Set(id, true)
		sh.Set(id, selectInitialHighlight(cfg))
		e.IsHandled = true
		return
	}

	if !isOpen {
		return
	}

	// Default 0: first item highlighted; bounds-checked before use.
	currentIdx := sh.GetOr(id, 0)
	action := listCoreNavigate(e.KeyCode, n)

	if action == listCoreSelectItem {
		if currentIdx >= 0 && currentIdx < n {
			option := cfg.optionAt(currentIdx)
			if !option.isSubheading {
				var s []string
				if cfg.SelectMultiple {
					s = listboxNextSelectedIDs(
						cfg.Selected, option.Value, true)
				} else {
					ss.Clear()
					s = []string{option.Value}
				}
				if cfg.OnSelect != nil {
					cfg.OnSelect(s, EventCtx{nil, e, w})
				}
			}
		}
		e.IsHandled = true
		return
	}

	if action == listCoreFirst || action == listCoreLast {
		var nextIdx int
		if action == listCoreFirst {
			nextIdx = selectNextSelectable(cfg, 0, 1)
		} else {
			nextIdx = selectNextSelectable(cfg, n-1, -1)
		}
		if nextIdx >= 0 {
			sh.Set(id, nextIdx)
			selectScrollTo(cfg, scrollID, nextIdx, w)
			e.IsHandled = true
		}
		return
	}

	if action == listCoreMoveUp || action == listCoreMoveDown {
		dir := 1
		if action == listCoreMoveUp {
			dir = -1
		}
		nextIdx := selectNextSelectable(cfg, currentIdx+dir, dir)
		if nextIdx >= 0 {
			sh.Set(id, nextIdx)
			selectScrollTo(cfg, scrollID, nextIdx, w)
			e.IsHandled = true
		}
	}
}

// selectNextSelectable finds the next non-subheader option starting
// at start, stepping by dir (+1 or -1). Returns -1 if none found.
func selectNextSelectable(cfg *SelectCfg, start, dir int) int {
	for i := start; i >= 0 && i < cfg.optionCount(); i += dir {
		if !cfg.optionAt(i).isSubheading {
			return i
		}
	}
	return -1
}
