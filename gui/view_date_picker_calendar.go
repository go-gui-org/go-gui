package gui

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// datePickerBody wraps the calendar grid. Closed, it is just the
// grid. Open, the grid stays in flow at its natural size and the
// month/year roller floats over it on a card: a backdrop catches
// clicks outside the card (dismissing) and keeps the grid inert,
// and the card centers over the grid at its own intrinsic size,
// smaller than the picker. The backdrop covers the grid only; a
// press outside the picker is handled by datePickerPressOutside.
func datePickerBody(
	cfg *DatePickerCfg, state datePickerState, w *Window,
) View {
	if !state.ShowYearMonthPicker {
		return datePickerCalendar(cfg, state, w)
	}
	dn := &defaultDatePickerStyle
	radiusBorder := cfg.RadiusBorder.Or(dn.radiusBorder)
	cfgID := cfg.ID
	content := make([]View, 0, 3)
	content = append(content, datePickerCalendar(cfg, state, w))
	content = append(content, Column(ContainerCfg{
		ID:         ScopeID(cfgID, "backdrop"),
		Float:      true,
		Sizing:     FillFill,
		Color:      ColorTransparent,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		// Below the card: stable extraction order keeps equal-Z
		// floats in declaration order, but the explicit step
		// holds even if a sibling float ever lands between them.
		FloatZIndex: 1,
		AmendLayout: func(ctx EventCtx) {
			// A Fill float inside a fit-sized wrapper has no
			// definite size to fill and arranges 0x0, leaving
			// the grid clickable under the overlay. Take the
			// body's arranged size instead, so the backdrop
			// covers the grid exactly.
			if ctx.Layout.Parent == nil {
				return
			}
			ctx.Layout.Shape.Width = ctx.Layout.Parent.Shape.Width
			ctx.Layout.Shape.Height = ctx.Layout.Parent.Shape.Height
		},
		OnClick: func(ctx EventCtx) {
			datePickerRollerDismissFor(cfg, ctx.Window)
			ctx.Consume()
		},
		// The days under the backdrop show no hover either.
		hoverStatic: true,
		OnHover:     popupPanelOnHover,
	}))
	content = append(content, Column(ContainerCfg{
		ID:          ScopeID(cfgID, "card"),
		Float:       true,
		FloatAnchor: FloatMiddleCenter,
		FloatTieOff: FloatMiddleCenter,
		FloatZIndex: 2,
		// The card is a popover, not the picker face: it takes
		// the solid base, border and shadow, while the roller
		// inside stays transparent and borderless.
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      RadiusPx(radiusBorder),
		Shadow:      dn.Shadow,
		Padding:     NoPadding,
		// The panel owns the pointer over it; see popupPanelOnHover.
		hoverStatic: true,
		OnHover:     popupPanelOnHover,
		OnClick: func(ctx EventCtx) {
			// Absorb clicks inside the card so they never
			// reach the backdrop, which would dismiss the
			// roller the user is clicking into.
			ctx.Consume()
		},
		Content: []View{datePickerYearMonthPicker(cfg, state)},
	}))
	return Column(ContainerCfg{
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		Content:    content,
	})
}

// datePickerCalendar builds the weekday headers and the day grid.
func datePickerCalendar(
	cfg *DatePickerCfg, state datePickerState, w *Window,
) View {
	dn := &defaultDatePickerStyle
	cellSpacing := cfg.CellSpacing.Or(dn.cellSpacing)
	content := make([]View, 0, 7)
	firstDay := datePickerFirstWeekday(cfg)
	content = append(content, datePickerWeekdays(cfg, firstDay))
	content = append(content, datePickerMonth(cfg, state, firstDay, w)...)
	return Column(ContainerCfg{
		Spacing:    SpacingPx(cellSpacing),
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content:    content,
	})
}

// datePickerWeekdays builds the weekday header row (e.g., "Mon", "Tue").
func datePickerWeekdays(cfg *DatePickerCfg, firstDay time.Weekday) View {
	dn := &defaultDatePickerStyle
	cellSpacing := cfg.CellSpacing.Or(dn.cellSpacing)
	cellSize := datePickerCellSize(cfg)
	// A weekday header names the column; the dates are what is read.
	wdTS := themedRole(cfg.TextStyle, guiTheme.TextStyleSecondary)
	labels := make([]View, 0, 7)
	for i := range 7 {
		dow := datePickerWeekdayIndex(i, firstDay)
		label := datePickerWeekdayLabel(dow, cfg.WeekdaysLen)
		labels = append(labels, Column(ContainerCfg{
			MinWidth:   cellSize,
			MaxWidth:   cellSize,
			HAlign:     HAlignCenter,
			SizeBorder: NoBorder,
			Padding:    paddingThree,
			Content:    []View{Text(TextCfg{Text: label, TextStyle: wdTS})},
		}))
	}
	return Row(ContainerCfg{
		Spacing:    SpacingPx(cellSpacing),
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content:    labels,
	})
}

// datePickerMonth builds 6 rows of 7 day cells for the current view month.
func datePickerMonth(
	cfg *DatePickerCfg, state datePickerState, weekStart time.Weekday, w *Window,
) []View {

	dn := &defaultDatePickerStyle
	radius := cfg.Radius.Or(dn.Radius)
	cellSpacing := cfg.CellSpacing.Or(dn.cellSpacing)
	cellSize := datePickerCellSize(cfg)
	viewTime := datePickerViewTime(state)
	year, month := viewTime.Year(), viewTime.Month()
	firstDay := datePickerCivilDay(year, month, 1)
	daysInMonth := datePickerDaysInMonth(int(month), year)
	// The column of day 1: how many days it comes after the week start.
	startDOW := int(firstDay.Weekday()-weekStart+7) % 7

	// The window's clock, not the wall clock: a time-travel scrub pins a
	// virtual instant, and a calendar that read time.Now() would ring a
	// different cell than the snapshot it is rendering. w.Now() is
	// nil-safe and falls back to the wall clock.
	today := w.Now()
	onSelect := cfg.OnSelect
	selectMultiple := cfg.SelectMultiple

	rows := make([]View, 0, 6)
	day := 1 - startDOW
	for row := range 6 {
		cells := make([]View, 0, 7)
		for col := range 7 {
			d := day + row*7 + col
			if d < 1 || d > daysInMonth {
				if cfg.ShowAdjacentMonths {
					cells = append(cells, datePickerAdjacentCell(
						cfg, state, d, daysInMonth, cellSize))
				} else {
					// Blank spacer for a day outside the month: no
					// label, no handler, nothing to focus. This is the
					// decorative case FocusDisabled exists for, so opt
					// out rather than invent an ID for empty space.
					cells = append(cells, Button(ButtonCfg{
						// Same band as the cells it stands among, so
						// the whole grid is corrected once and the
						// recording does not carry an odd one out.
						opticalDigitLabel: true,
						FocusDisabled:     true,
						// Empty space is no button to a screen reader,
						// which would read it as one with no name (#1657).
						A11YRole:  AccessRoleGroup,
						Variant:   ButtonGhost,
						Disabled:  true,
						MinWidth:  cellSize,
						MaxWidth:  cellSize,
						MaxHeight: cellSize,
						// Transparent, but the same 2px the in-month
						// cells reserve: a row of spacers measures 4px
						// shorter without it, so a month that fills
						// only five rows would size the whole picker
						// shorter than a six-row one.
						SizeBorder: BorderPx(2), // ergonomics-audit:spacing — the 2px ring marks today, not an outline
						Padding:    paddingThree,
						Content:    []View{Text(TextCfg{Text: " "})},
					}))
				}
				continue
			}
			cellDate := datePickerCivilDay(year, month, d)
			// A day the zone skipped whole comes back as the day
			// after. It cannot be picked, and it must not repeat the
			// next day's today ring or selected fill.
			exists := cellDate.Day() == d
			isToday := exists && isSameDay(cellDate, today)
			selected := exists && datePickerIsSelected(cellDate, cfg.Dates)
			disabled := !exists || datePickerIsDisabled(cellDate, cfg)
			weekend := exists && datePickerIsWeekend(cellDate)
			isFocused := d == state.FocusDay
			dayStr := strconv.Itoa(d)

			// The app's per-day colors. A skipped day is not a day
			// of this month, so it is not offered.
			var ds DatePickerDayStyle
			if cfg.DayStyle != nil && exists {
				ds = cfg.DayStyle(cellDate, DatePickerDayState{
					Today: isToday, Selected: selected,
					Weekend: weekend, Disabled: disabled,
				})
			}

			cellColor := ColorTransparent
			colorHover := cfg.Colors.Hover
			colorClick := cfg.ColorSelect
			if selected {
				cellColor = cfg.ColorSelect
				colorHover = cfg.ColorSelect
			}
			if ds.Fill.IsSet() {
				cellColor = ds.Fill
				// A selected day does not change on hover or press;
				// keep that with the app's fill too.
				if selected {
					colorHover = ds.Fill
					colorClick = ds.Fill
				}
			}
			borderColor := ColorTransparent
			if isToday && !cfg.HideTodayIndicator {
				borderColor = cfg.TextStyle.Color
			}
			if ds.Border.IsSet() {
				borderColor = ds.Border
			}
			// Last: the focus ring is the keyboard user's only cue.
			if isFocused && w.focusCue(cfg.ID) {
				borderColor = cfg.Colors.BorderFocus
			}

			// The selected fill and the day number on it travel
			// together (issue #373), so a selected weekend day keeps
			// the text-on-select color.
			ts := textOnFill(cfg.TextStyle, selected, cfg.ColorTextOnSelect)
			// A disabled weekend reads as any disabled day.
			if weekend && !selected && !disabled {
				ts = datePickerWeekendText(ts)
			}
			if ds.Text.IsSet() {
				ts.Color = ds.Text
			}
			if disabled {
				ts = datePickerDisabledText(ts, selected || ds.Text.IsSet())
			}

			dayVal := d
			cfgID := cfg.ID
			daySound := resolveSoundCue(guiTheme.Sounds.Selection,
				cfg.Sound, cfg.SoundDisabled)
			cells = append(cells, Button(ButtonCfg{
				ID: ScopeIDN(cfg.ID, "day", d),
				// A FocusDisabled picker opts out as a whole: a day
				// that took focus would hold it inside a control that
				// declined it (#1212).
				FocusDisabled: cfg.FocusDisabled,
				// Picking a day is choosing one of a month's worth,
				// so the selection role rather than Button's own
				// click default. SoundDisabled goes through too: a
				// resolved SoundNone reads as "unset" inside
				// ButtonCfg and would fall back to the theme
				// (issue #467).
				Sound:         daySound,
				SoundDisabled: daySound == SoundNone,
				// A day number is digits by construction, and figures
				// measure shorter than caps: on the cap band every cell
				// would land low (issue #346).
				opticalDigitLabel: true,
				MinWidth:          cellSize,
				MaxWidth:          cellSize,
				MaxHeight:         cellSize,
				Color:             cellColor,
				Colors:            ColorSet{Hover: colorHover, Click: colorClick, Border: borderColor}.resolved(cellColor, defaultButtonStyle.Colors),
				SizeBorder:        BorderPx(2), // ergonomics-audit:spacing — the 2px ring marks today, not an outline
				Radius:            RadiusPx(radius),
				Padding:           paddingThree,
				Disabled:          disabled,
				Content: []View{Text(TextCfg{
					Text: dayStr, TextStyle: ts,
				})},
				OnClick: func(ctx EventCtx) {
					sm := StateMap[string, datePickerState](ctx.Window, nsDatePicker, capModerate)
					s, ok := sm.Get(cfgID)
					if !ok {
						// No picker state: not ours
						return
					}
					// While the roller floats above the grid, the grid
					// is inert: a press that reaches a day dismisses
					// instead of selecting, on every dispatch path.
					if s.ShowYearMonthPicker {
						datePickerRollerDismissFor(cfg, ctx.Window)
						ctx.Consume()
						return
					}
					s.FocusDay = dayVal
					sm.Set(cfgID, s)

					if !cfg.FocusDisabled {
						ctx.Window.SetFocus(cfg.ID)
					}

					dates := datePickerUpdateSelections(
						dayVal, s, cfg.Dates,
						selectMultiple)
					if onSelect != nil {
						onSelect(dates, EventCtx{nil, ctx.Event, ctx.Window})
					}
					// Picking a day is the click. The calendar sits
					// inside the picker and, when popped over a field,
					// inside that field too.
					ctx.Consume()
				},
			}))
		}
		rows = append(rows, Row(ContainerCfg{
			Spacing:    SpacingPx(cellSpacing),
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content:    cells,
		}))
	}
	return rows
}

// datePickerAdjacentCell builds a faded cell for prev/next month.
func datePickerAdjacentCell(
	cfg *DatePickerCfg, state datePickerState,
	day, daysInMonth int, cellSize float32,
) View {
	var adjDay int
	var delta int
	if day < 1 {
		// Previous month.
		prevMonth := state.ViewMonth - 1
		prevYear := state.ViewYear
		if prevMonth < 1 {
			prevMonth = 12
			prevYear--
		}
		adjDay = datePickerDaysInMonth(prevMonth, prevYear) + day
		delta = -1
	} else {
		// Next month.
		adjDay = day - daysInMonth
		delta = 1
	}
	// Month 0 and 13 normalize into the next year over.
	adjDate := datePickerCivilDay(state.ViewYear, time.Month(state.ViewMonth+delta), adjDay)
	// A click here navigates and selects, so a day the rules disable
	// must refuse it, as the in-month cells do (#1497).
	disabled := adjDate.Day() != adjDay || datePickerIsDisabled(adjDate, cfg)
	// An adjacent-month day is context, not an unavailable date: it
	// takes the secondary role, not the disabled one.
	ts := themedRole(cfg.TextStyle, guiTheme.TextStyleSecondary)
	cfgID := cfg.ID
	onSelect := cfg.OnSelect
	selectMultiple := cfg.SelectMultiple

	var idSuffix string
	if delta < 0 {
		idSuffix = "prev"
	} else {
		idSuffix = "next"
	}

	adjSound := resolveSoundCue(guiTheme.Sounds.Selection,
		cfg.Sound, cfg.SoundDisabled)

	return Button(ButtonCfg{
		ID:            ScopeIDN(ScopeID(cfg.ID, "day", idSuffix), "", adjDay),
		FocusDisabled: cfg.FocusDisabled,
		// Digits, like the in-month cells beside it, and it has to sit
		// level with them.
		opticalDigitLabel: true,
		Variant:           ButtonGhost,
		// An adjacent-month cell selects a day too — it just navigates
		// first — so it takes the same cue as an in-month one.
		Sound:         adjSound,
		SoundDisabled: adjSound == SoundNone,
		MinWidth:      cellSize,
		MaxWidth:      cellSize,
		MaxHeight:     cellSize,
		// Matches the in-month cells' reserve so every row measures
		// the same height — see the spacer cell above.
		SizeBorder: BorderPx(2), // ergonomics-audit:spacing — the 2px ring marks today, not an outline
		Padding:    paddingThree,
		Disabled:   disabled,
		Content: []View{Text(TextCfg{
			Text:      strconv.Itoa(adjDay),
			TextStyle: ts,
		})},
		OnClick: func(ctx EventCtx) {
			if !cfg.FocusDisabled {
				ctx.Window.SetFocus(cfg.ID)
			}
			// As for an in-month day: while the roller is open the
			// grid is inert, so dismiss instead of navigating and
			// selecting.
			if datePickerRollerOpen(cfgID, ctx.Window) {
				datePickerRollerDismissFor(cfg, ctx.Window)
				ctx.Consume()
				return
			}
			if !datePickerNavMonth(cfg, delta, ctx.Window) {
				ctx.Consume()
				return
			}
			// After navigation, select the day in the new month.
			// Retrieve updated state to get correct year/month.
			sm := StateMap[string, datePickerState](ctx.Window, nsDatePicker, capModerate)
			s, ok := sm.Get(cfgID)
			if !ok {
				// No picker state: not ours
				return
			}
			dates := datePickerUpdateSelections(
				adjDay, s, cfg.Dates,
				selectMultiple)
			if onSelect != nil {
				onSelect(dates, EventCtx{nil, ctx.Event, ctx.Window})
			}
			// As for an in-month day: navigating and selecting is the
			// whole click.
			ctx.Consume()
		},
	})
}

// datePickerYearMonthPicker builds a roller picker for fast month/year selection.
func datePickerYearMonthPicker(
	cfg *DatePickerCfg, state datePickerState,
) View {
	cfgID := cfg.ID
	// The year drum spans only the years MinDate/MaxDate allow.
	minYear, maxYear := datePickerRollerYears(cfg)
	return DatePickerRoller(DatePickerRollerCfg{
		ID:           ScopeID(cfg.ID, "roller"),
		SelectedDate: datePickerViewTime(state),
		MinYear:      minYear,
		MaxYear:      maxYear,
		DisplayMode:  RollerMonthYear,
		VisibleItems: 5,
		// Edge-to-edge rows keep the five-row overlay card short.
		RowSpacing:  NoSpacing,
		Color:       ColorTransparent,
		ColorBorder: ColorTransparent,
		SizeBorder:  NoBorder,
		OnChange: func(t time.Time, ctx EventCtx) {
			if !cfg.FocusDisabled {
				ctx.Window.SetFocus(cfg.ID)
			}
			sm := StateMap[string, datePickerState](
				ctx.Window, nsDatePicker, capModerate)
			s, ok := sm.Get(cfgID)
			if !ok {
				return
			}
			s.ViewMonth = int(t.Month())
			s.ViewYear = t.Year()
			// The month drum still lists all twelve months, so a
			// month outside the bounds in the bound year clamps.
			s = datePickerClampState(cfg, s)
			sm.Set(cfgID, s)
			ctx.Window.InvalidateLayout()
		},
	})
}

// datePickerRollerOpen reports whether the month/year roller floats
// above the grid for the picker.
func datePickerRollerOpen(cfgID string, w *Window) bool {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, ok := sm.Get(cfgID)
	return ok && s.ShowYearMonthPicker
}

// datePickerRollerDismiss closes the month/year roller, returning
// focus to the picker so keyboard navigation continues there.
func datePickerRollerDismiss(cfgID string, w *Window) {
	if datePickerRollerHide(cfgID, w) && cfgID != "" {
		w.SetFocus(cfgID)
	}
}

// datePickerRollerDismissFor dismisses the roller of the picker cfg
// describes. A FocusDisabled picker takes no focus, so the roller only
// hides: focusing the picker would park focus on a shape that cannot
// hold it, and the window's focus repair would move it to the first
// tab stop (#1212).
func datePickerRollerDismissFor(cfg *DatePickerCfg, w *Window) {
	// The backdrop, the OK button, a day and the arrows all close it on the
	// press. From a key this takes no press.
	if st, ok := StateMap[string, datePickerState](w, nsDatePicker,
		capModerate).Get(cfg.ID); ok && st.ShowYearMonthPicker {
		w.dropDismissPress()
	}
	if cfg.FocusDisabled {
		datePickerRollerHide(cfg.ID, w)
		return
	}
	datePickerRollerDismiss(cfg.ID, w)
}

// datePickerPressOutside closes every open month/year roller whose
// picker does not contain the press target. The backdrop covers only
// the grid, so a press elsewhere in the window needs this (#1467).
// A blur dismiss is not enough: a FocusDisabled picker never holds
// focus, and a press consumed by a FocusDisabled button leaves focus
// in the picker. The press itself decides focus, with one exception:
// focus on the done button, which leaves the tree with the roller,
// moves to the picker so the focus repair does not take it elsewhere.
// Runs before the press walk, and at touch-down, like
// inputDatePressOutside. x and y are window coordinates. Event path
// only.
func datePickerPressOutside(w *Window, x, y float32) {
	sm := StateMapRead[string, datePickerState](w, nsDatePicker)
	if sm == nil || sm.Len() == 0 {
		return
	}
	// Collect first: the closes write the map, and Range forbids that.
	// The array keeps the usual press free of heap allocations.
	var buf [4]string
	open := buf[:0]
	sm.Range(func(id string, s datePickerState) bool {
		if s.ShowYearMonthPicker {
			open = append(open, id)
		}
		return true
	})
	// Most presses find no open roller, so hit-test only after one is
	// seen.
	if len(open) == 0 {
		return
	}
	target := interactionTargetAt(w.layout.Children, x, y, w)
	for _, id := range open {
		if targetWithin(target, id) {
			continue
		}
		// Cut, not ScopeID: no string is built on the press path.
		if rest, ok := strings.CutPrefix(w.FocusID(), id); ok &&
			rest == IDSep+"done" {
			w.SetFocus(id)
		}
		datePickerRollerHide(id, w)
	}
}

// datePickerRollerHide closes the year/month roller without touching
// focus. It reports whether the picker had state to change.
func datePickerRollerHide(cfgID string, w *Window) bool {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, ok := sm.Get(cfgID)
	if !ok {
		return false
	}
	s.ShowYearMonthPicker = false
	sm.Set(cfgID, s)
	w.InvalidateLayout()
	return true
}

// datePickerRollerKeyDown handles keyboard for the embedded
// month/year roller. Up/Down = month, Shift+Up/Down = year. The
// view stays inside MinDate/MaxDate.
func datePickerRollerKeyDown(
	sm *BoundedMap[string, datePickerState],
	cfg *DatePickerCfg, s datePickerState,
	e *Event, w *Window,
) {
	cfgID := cfg.ID
	update := func(month, year int) {
		s.ViewMonth = month
		s.ViewYear = year
		// A step past MinDate/MaxDate stops at the bound month.
		s = datePickerClampState(cfg, s)
		sm.Set(cfgID, s)
		w.InvalidateLayout()
		e.IsHandled = true
	}
	switch {
	case e.Modifiers == ModNone && e.KeyCode == KeyEscape:
		s.ShowYearMonthPicker = false
		sm.Set(cfgID, s)
		w.InvalidateLayout()
		e.IsHandled = true
	case e.Modifiers == ModNone && e.KeyCode == KeyUp:
		m, y := s.ViewMonth-1, s.ViewYear
		if m < 1 {
			m, y = 12, y-1
		}
		update(m, y)
	case e.Modifiers == ModNone && e.KeyCode == KeyDown:
		m, y := s.ViewMonth+1, s.ViewYear
		if m > 12 {
			m, y = 1, y+1
		}
		update(m, y)
	case e.Modifiers == ModShift && e.KeyCode == KeyUp:
		update(s.ViewMonth, s.ViewYear-1)
	case e.Modifiers == ModShift && e.KeyCode == KeyDown:
		update(s.ViewMonth, s.ViewYear+1)
	}
}

// datePickerNavMonth shifts the view month by delta. It refuses, and
// reports false, a move to a month with no day inside MinDate/MaxDate.
func datePickerNavMonth(cfg *DatePickerCfg, delta int, w *Window) bool {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, ok := sm.Get(cfg.ID)
	if !ok {
		return false
	}
	mk := datePickerMonthKey(s.ViewYear, s.ViewMonth) + delta
	year, month := mk/12, mk%12+1
	if !datePickerMonthInRange(cfg, year, month) {
		return false
	}
	s.ViewYear, s.ViewMonth = year, month
	sm.Set(cfg.ID, s)
	w.InvalidateLayout()
	return true
}

// datePickerIsSelected checks if a date is in the selection.
func datePickerIsSelected(d time.Time, dates []time.Time) bool {
	for _, sel := range dates {
		if isSameDay(sel, d) {
			return true
		}
	}
	return false
}

// datePickerIsDisabled checks if a date is disallowed. A day is
// disabled when any rule disables it: the Allowed* lists, the
// MinDate/MaxDate bounds, or the DateDisabled predicate.
func datePickerIsDisabled(d time.Time, cfg *DatePickerCfg) bool {
	if len(cfg.AllowedDates) > 0 &&
		!slices.ContainsFunc(cfg.AllowedDates, func(ad time.Time) bool {
			return isSameDay(ad, d)
		}) {
		return true
	}
	if len(cfg.AllowedWeekdays) > 0 {
		dpDOW := DatePickerWeekdays((int(d.Weekday())+6)%7 + 1)
		if !slices.Contains(cfg.AllowedWeekdays, dpDOW) {
			return true
		}
	}
	if len(cfg.AllowedMonths) > 0 &&
		!slices.Contains(cfg.AllowedMonths, DatePickerMonths(d.Month())) {
		return true
	}
	if len(cfg.AllowedYears) > 0 &&
		!slices.Contains(cfg.AllowedYears, d.Year()) {
		return true
	}
	if datePickerOutOfRange(d, cfg) {
		return true
	}
	// Last: the app's predicate may cost more than the checks above.
	return cfg.DateDisabled != nil && cfg.DateDisabled(d)
}

// isSameDay compares two times ignoring time-of-day.
func isSameDay(a, b time.Time) bool {
	return a.Year() == b.Year() &&
		a.Month() == b.Month() &&
		a.Day() == b.Day()
}

// datePickerViewTime returns a time for the current view month/year.
func datePickerViewTime(state datePickerState) time.Time {
	return datePickerCivilDay(state.ViewYear, time.Month(state.ViewMonth), 1)
}

// datePickerFirstWeekday returns the weekday of the calendar's first
// column: the picker's own, else the locale's. A value outside Sunday
// to Saturday wraps around.
func datePickerFirstWeekday(cfg *DatePickerCfg) time.Weekday {
	day := cfg.FirstDayOfWeek.Get(CurrentLocale().Date.FirstDayOfWeek)
	return (day%7 + 7) % 7
}

// datePickerWeekdayIndex returns the weekday of column i.
func datePickerWeekdayIndex(i int, firstDay time.Weekday) int {
	return (i + int(firstDay)) % 7
}

// datePickerWeekdayLabel returns the locale weekday label.
func datePickerWeekdayLabel(dow int, wdLen DatePickerWeekdayLen) string {
	switch wdLen {
	case WeekdayThreeLetter:
		return CurrentLocale().WeekdaysMed[dow]
	case WeekdayFull:
		return CurrentLocale().WeekdaysFull[dow]
	default:
		return CurrentLocale().WeekdaysShort[dow]
	}
}
