package datagrid

import (
	"fmt"
	"strconv"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Quick filter ---

// dataGridQuickPending snapshots the sorts/filters a debounced
// quick-filter commit replays. The commit callback reads it at
// fire time instead of the keystroke-time values: a sort or filter
// change inside the debounce window would otherwise be reverted by
// the stale capture.
type dataGridQuickPending struct {
	Sorts   []GridSort
	Filters []GridFilter
}

// dataGridQuickFilterParts are the quick filter's controls in the
// toolbar: the input, the match count and the Clear button.
func dataGridQuickFilterParts(cfg *DataGridCfg, w *gg.Window) []gg.View {
	queryCallback := cfg.OnQueryChange
	query := cfg.Query
	gridID := cfg.ID
	value := query.QuickFilter
	// While a debounced commit is pending, the committed query lags
	// what the user typed by the debounce delay. Render the pending
	// draft instead, so keystrokes echo immediately and the next
	// keystroke reads current text back out of the layout — without
	// this, every keystroke rebuilds from the stale committed value
	// and fast typing collapses to the last character.
	draftMap := gg.StateMap[string, string](w, nsDgQuickDraft, capModerate)
	if draft, ok := draftMap.Get(gridID); ok {
		value = draft
		// A sort/filter change rebuilds the grid while a commit is
		// still pending: refresh the snapshot so the delayed
		// callback replays current values, not keystroke-time ones.
		gg.StateMap[string, dataGridQuickPending](w, nsDgQuickPending,
			capModerate).Set(gridID, dataGridQuickPending{
			Sorts:   append([]GridSort(nil), query.Sorts...),
			Filters: append([]GridFilter(nil), query.Filters...),
		})
	}
	inputID := gg.ScopeID(cfg.ID, "quick_filter")
	matchesText := dataGridQuickFilterMatchesText(cfg)
	clearDisabled := value == "" || queryCallback == nil
	debounce := cfg.QuickFilterDebounce

	// The placeholder role's alpha on the caller's filter color: the
	// hue stays the caller's, the amount of quiet is the theme's.
	placeholderStyle := cfg.TextStyleFilter
	c := cfg.TextStyleFilter.Color
	placeholderStyle.Color = gg.RGBA(c.R, c.G, c.B,
		gg.CurrentTheme().TextStylePlaceholder.Color.A)

	return []gg.View{
		gg.Input(gg.InputCfg{
			ID:          inputID,
			Text:        value,
			Placeholder: cfg.QuickFilterPlaceholder,
			Sizing:      gg.FillFill,
			MinWidth:    dataGridQuickFilterMinWidth,
			MaxWidth:    dataGridQuickFilterWidth,
			Padding:     dataGridBarControlPadding(gg.CurrentTheme().PaddingField),
			// The fill stays when the pointer is over the input.
			Color:            cfg.ColorQuickFilter,
			Colors:           gg.ColorSet{Hover: cfg.ColorQuickFilter},
			TextStyle:        cfg.TextStyleFilter,
			PlaceholderStyle: placeholderStyle,
			OnTextChanged: dataGridQuickFilterOnTextChanged(
				gridID, inputID, query, queryCallback, debounce),
		}),
		gg.Text(gg.TextCfg{
			Text:      matchesText,
			Mode:      gg.TextModeSingleLine,
			TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
		}),
		dataGridBarButton(gg.ScopeID(gridID, "filter_clear"), gg.CurrentLocale().StrClear, cfg.TextStyleFilter,
			clearDisabled, cfg.sounds.click, func(ctx gg.EventCtx) {
				if queryCallback == nil {
					return
				}
				ctx.Window.AnimationRemove(gg.ScopeID(inputID, "debounce"))
				gg.StateMap[string, string](ctx.Window, nsDgQuickDraft,
					capModerate).Delete(gridID)
				gg.StateMap[string, dataGridQuickPending](ctx.Window, nsDgQuickPending,
					capModerate).Delete(gridID)
				next := query.Clone()
				next.QuickFilter = ""
				queryCallback(next, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
				ctx.Window.SetFocus(inputID)
			}),
	}
}

// dataGridQuickFilterOnTextChanged builds the quick filter input's
// text-changed handler. With no debounce the query commits
// immediately. With a debounce the commit is deferred, so the typed
// text is parked in nsDgQuickDraft: dataGridQuickFilterParts renders
// the draft while it is pending, which keeps the input echoing
// keystrokes even though the committed query lags by the debounce
// delay. Re-typing replaces both the draft and the pending
// animation (same AnimID); the commit callback clears the draft to
// hand display back to the controlled query value.
func dataGridQuickFilterOnTextChanged(
	gridID, inputID string,
	query GridQueryState,
	queryCallback func(GridQueryState, gg.EventCtx),
	debounce time.Duration,
) func(string, gg.EventCtx) {
	return func(text string, ctx gg.EventCtx) {
		if queryCallback == nil {
			return
		}
		// Bound unbounded input (e.g. a pasted megabyte) before it
		// fans out into per-keystroke re-filters and state growth.
		text = dataGridTruncateRunes(text, dataGridMaxQuickFilterLen)
		if debounce <= 0 {
			next := query.Clone()
			next.QuickFilter = text
			e := &gg.Event{}
			queryCallback(next, gg.EventCtx{Layout: nil, Event: e, Window: ctx.Window})
			return
		}
		pending := dataGridQuickPending{
			Sorts:   append([]GridSort(nil), query.Sorts...),
			Filters: append([]GridFilter(nil), query.Filters...),
		}
		gg.StateMap[string, string](ctx.Window, nsDgQuickDraft,
			capModerate).Set(gridID, text)
		gg.StateMap[string, dataGridQuickPending](ctx.Window, nsDgQuickPending,
			capModerate).Set(gridID, pending)
		ctx.Window.AnimationAdd(&gg.Animate{
			AnimID: gg.ScopeID(inputID, "debounce"),
			Delay:  debounce,
			Callback: func(_ *gg.Animate, w *gg.Window) {
				commit := pending
				if fresh, ok := gg.StateMap[string, dataGridQuickPending](w, nsDgQuickPending,
					capModerate).Get(gridID); ok {
					commit = fresh
				}
				next := GridQueryState{
					Sorts:       commit.Sorts,
					Filters:     commit.Filters,
					QuickFilter: text,
				}
				e := &gg.Event{}
				queryCallback(next, gg.EventCtx{Layout: nil, Event: e, Window: w})
				gg.StateMap[string, string](w, nsDgQuickDraft,
					capModerate).Delete(gridID)
				gg.StateMap[string, dataGridQuickPending](w, nsDgQuickPending,
					capModerate).Delete(gridID)
			},
		})
	}
}

func dataGridQuickFilterMatchesText(cfg *DataGridCfg) string {
	if cfg.RowCount != nil {
		return gg.LocaleMatchesFmt(len(cfg.Rows), strconv.Itoa(*cfg.RowCount))
	}
	if dataGridHasSource(cfg) {
		return gg.LocaleMatchesFmt(len(cfg.Rows), "?")
	}
	return fmt.Sprintf("%s %d", gg.CurrentLocale().StrMatches, len(cfg.Rows))
}

// --- Column chooser ---

func dataGridMakeColumnChooserOnClick(onHiddenColumnsChange func(map[string]bool, gg.EventCtx), hiddenColumnIDs map[string]bool, columns []GridColumnCfg, colID string, focusID string) func(gg.EventCtx) {
	return func(ctx gg.EventCtx) {
		if onHiddenColumnsChange == nil {
			// No handler configured: pass the click on
			return
		}
		nextHidden := dataGridNextHiddenColumns(hiddenColumnIDs, colID, columns)
		onHiddenColumnsChange(nextHidden, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		ctx.Consume()
	}
}

// dataGridToggleColumnChooserOpen opens or closes the column chooser
// of grid gridID and reports whether it is open now.
func dataGridToggleColumnChooserOpen(gridID string, w *gg.Window) bool {
	dgCO := gg.StateMap[string, bool](w, nsDgChooserOpen, capModerate)
	// Default false: absent entry means column chooser is closed.
	isOpen := !dgCO.GetOr(gridID, false)
	dgCO.Set(gridID, isOpen)
	return isOpen
}
