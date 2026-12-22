package gui

import (
	"time"
)

// DatePickerWeekdays identifies days of the week (1=Monday..7=Sunday).
type DatePickerWeekdays uint8

// DatePickerWeekdays values.
const (
	DatePickerMonday    DatePickerWeekdays = 1
	DatePickerTuesday   DatePickerWeekdays = 2
	DatePickerWednesday DatePickerWeekdays = 3
	DatePickerThursday  DatePickerWeekdays = 4
	DatePickerFriday    DatePickerWeekdays = 5
	DatePickerSaturday  DatePickerWeekdays = 6
	DatePickerSunday    DatePickerWeekdays = 7
)

// DatePickerMonths identifies months (1=January..12=December).
type DatePickerMonths uint16

// DatePickerMonths values.
const (
	DatePickerJanuary   DatePickerMonths = 1
	DatePickerFebruary  DatePickerMonths = 2
	DatePickerMarch     DatePickerMonths = 3
	DatePickerApril     DatePickerMonths = 4
	DatePickerMay       DatePickerMonths = 5
	DatePickerJune      DatePickerMonths = 6
	DatePickerJuly      DatePickerMonths = 7
	DatePickerAugust    DatePickerMonths = 8
	DatePickerSeptember DatePickerMonths = 9
	DatePickerOctober   DatePickerMonths = 10
	DatePickerNovember  DatePickerMonths = 11
	DatePickerDecember  DatePickerMonths = 12
)

// DatePickerWeekdayLen controls weekday header label length.
type DatePickerWeekdayLen uint8

// DatePickerWeekdayLen values.
const (
	WeekdayOneLetter   DatePickerWeekdayLen = iota // "S"
	WeekdayThreeLetter                             // "Sun"
	WeekdayFull                                    // "Sunday"
)

// datePickerState holds per-instance state for the date picker.
type datePickerState struct {
	ViewMonth           int
	ViewYear            int
	FocusDay            int
	ShowYearMonthPicker bool
}

// DatePickerCfg configures a date picker calendar view.
type DatePickerCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// TextStyle styles the day numbers and the weekday header. Zero
	// takes the theme default.
	TextStyle TextStyle
	// OnSelect runs with the new list of selected days when a day is
	// clicked, or on Enter or Space for the focused day. The picker
	// does not store the list: keep it and pass it back as Dates. A
	// single-select picker reports one day. With SelectMultiple a
	// click on a selected day removes it. The slice may share its
	// backing array with Dates, so copy it before you keep it. The
	// EventCtx has no Layout.
	OnSelect func([]time.Time, EventCtx)
	ID       string `gui:"auto"`
	A11YCfg
	// Dates are the selected days. Only the calendar day counts. The
	// calendar first shows the month of Dates[0], else the current
	// month; after that the user's navigation moves it.
	Dates []time.Time
	// AllowedWeekdays, AllowedMonths, AllowedYears and AllowedDates each
	// limit the days that can be picked, when not empty. A day outside a
	// non-empty list is disabled. The lists add to each other, to the
	// bounds and to DateDisabled.
	AllowedWeekdays []DatePickerWeekdays
	AllowedMonths   []DatePickerMonths
	AllowedYears    []int
	AllowedDates    []time.Time
	// MinDate and MaxDate bound the days that can be picked. Both are
	// inclusive, only the calendar day counts (the time of day is
	// ignored), and a zero value leaves that side open. The arrows,
	// the month/year roller and the arrow keys stop at the bounds.
	// MinDate after MaxDate disables every day (#1497).
	// exportaudit:keep — caller-facing config (issue #1497)
	MinDate time.Time
	// exportaudit:keep — caller-facing config (issue #1497)
	MaxDate time.Time
	// DateDisabled disables each day for which it returns true, such
	// as holidays or booked days. It gets the day at local midnight,
	// or at the first hour that exists on a day a clock change skips
	// midnight. It runs once per visible cell each frame, so keep it
	// cheap.
	// It runs during layout under the frame lock: do not call Window
	// APIs from it, and do not block.
	// It adds to the Allowed* lists and the bounds: a day is disabled
	// when any rule disables it (#1497).
	// exportaudit:keep — caller-facing config (issue #1497)
	DateDisabled func(time.Time) bool
	// DayStyle restyles single days, such as holidays or a booked
	// range. It gets each existing day of the view month at its local
	// start (as DateDisabled does) and the state the picker computed
	// for it, and returns the colors to use. A day the zone skipped
	// whole is not offered. An unset color keeps the
	// default, so a style that sets only Fill changes nothing else.
	// A disabled day's text still dims, and the focus ring still wins over
	// Border. Days of the adjacent months are not passed. It runs
	// once per day each frame during layout, under the frame lock:
	// keep it cheap, do not call Window APIs from it, and do not
	// block (#1497).
	// exportaudit:keep — caller-facing config (issue #1497)
	DayStyle func(day time.Time, st DatePickerDayState) DatePickerDayStyle
	// Padding insets the calendar from its border. Unset takes the theme
	// default.
	Padding Padding
	// SizeBorder is the calendar's border width. Unset takes the theme
	// default.
	SizeBorder Border
	// CellSpacing gaps the day cells. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	CellSpacing Spacing
	// Radius rounds the day cells. Unset takes the theme default.
	Radius Radius
	// RadiusBorder rounds the calendar frame. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is the calendar's resting fill. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// ColorSelect is the fill of the selected days. Unset takes the
	// theme's.
	ColorSelect Color
	// ColorTextOnSelect is the text color drawn over the selected
	// day's fill. Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTextOnSelect Color
	// WeekdaysLen is the length of the weekday header labels. The zero
	// value is one letter.
	WeekdaysLen DatePickerWeekdayLen
	// Disabled stops all input.
	Disabled bool
	// Invisible drops the picker: it takes no space and draws nothing.
	Invisible bool
	// SelectMultiple lets the user pick more than one day. A click then
	// toggles the day instead of replacing the selection.
	SelectMultiple bool
	// HideTodayIndicator turns off the border drawn around today's cell,
	// which is otherwise on. Named for the opt-out because the indicator is
	// the default: a calendar that does not mark today is the rare choice
	// (issue #504).
	HideTodayIndicator bool
	// FirstDayOfWeek is the weekday of the first column, such as
	// Some(time.Monday). Unset takes the locale's.
	FirstDayOfWeek Opt[time.Weekday]
	// ShowAdjacentMonths fills the grid's leading and trailing cells with
	// the neighboring months' days, which is otherwise off. Named for the
	// opt-in because the plain grid is the default (issue #504).
	ShowAdjacentMonths bool

	// Sound overrides the theme's selection cue for a day cell.
	// SoundNone (the zero value) takes Theme.Sounds.Selection, which
	// is itself silent unless the app opted in (issue #446). The
	// field itself stays silent: clicking it only takes focus, and a
	// cue there would fire on every tab-through of a form
	// (issue #467).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every day cell's sound regardless of
	// the theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

type datePickerView struct {
	cfg DatePickerCfg
}

// DatePicker creates a calendar date picker view.
func DatePicker(cfg DatePickerCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("datepicker")
			return DatePicker(autoCfg)
		})
	}
	// Invisible maps to the singleton before the label wraps:
	// labelledField does not read Invisible, so a hidden field would
	// still draw its label above an empty slot (#1549).
	// The check sits after the auto-ID branch on purpose: a hidden
	// field with no ID must still take its count, or hiding it would
	// renumber every later field of its kind and move their state.
	if cfg.Invisible {
		return invisibleContainerView()
	}
	applyDatePickerDefaults(&cfg)
	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	// FitFit, not a caller sizing: DatePickerCfg has no Sizing field,
	// and the calendar grid sizes itself from its own cell metrics.
	return labelledField(
		cfg.Label, cfg.TextStyle, HAlignLeft, FitFit,
		&datePickerView{cfg: cfg})
}

func (dv *datePickerView) GenerateLayout(w *Window) Layout {
	cfg := &dv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)
	dn := &defaultDatePickerStyle
	cellSpacing := cfg.CellSpacing.Or(dn.cellSpacing)
	radiusBorder := cfg.RadiusBorder.Or(dn.radiusBorder)

	// Get/init state.
	state := datePickerGetState(w, cfg)

	// Build view tree: controls + body. The calendar grid always
	// stays in flow, so opening the month/year roller cannot move
	// the outer box: the roller floats over the grid on a card
	// smaller than the picker instead of swapping the body out.
	content := make([]View, 0, 2)
	content = append(content, datePickerControls(cfg, state, w))
	content = append(content, datePickerBody(cfg, state, w))

	// Stable width: 7 columns wide + gaps, plus padding and border so
	// the min covers the full outer box. The roller floats, so it
	// sizes itself and never pulls the box narrower.
	//
	// Height is deliberately NOT pinned. A cell's height comes from
	// its measured text, which is well short of cellSize (that value
	// is a column width), so a 6*cellSize floor left a blank band
	// under the last week row. The grid always emits six rows, so the
	// natural height is already stable month to month.
	cellSize := datePickerCellSize(cfg)
	pad := cfg.Padding.Or(dn.Padding)
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	padW := float32(pad.Left+pad.Right) + 2*sizeBorder
	minWidth := 7*cellSize + 6*cellSpacing + padW

	cfgID := cfg.ID
	col := Column(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		A11YRole:  AccessRoleGrid,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, CurrentLocale().StrDatePicker),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      RadiusPx(radiusBorder),
		Padding:     cfg.Padding,
		Spacing:     SpacingPx(cellSpacing),
		MinWidth:    minWidth,
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Content:     content,
		AmendLayout: focusRingAmend(Color{}, cfg.Colors.BorderFocus),
		OnClick: func(ctx EventCtx) {
			if !cfg.Disabled && !cfg.FocusDisabled {
				ctx.Window.SetFocus(cfg.ID)
			}
		},
		OnKeyDown: func(ctx EventCtx) {
			sm := StateMap[string, datePickerState](
				ctx.Window, nsDatePicker, capModerate)
			s, ok := sm.Get(cfgID)
			if !ok {
				return
			}
			if s.ShowYearMonthPicker {
				datePickerRollerKeyDown(
					sm, cfg, s, ctx.Event, ctx.Window)
			} else {
				datePickerOnKeyDown(cfg, ctx.Event, ctx.Window)
			}
		},
	})
	return generateViewLayout(col, w)
}

// datePickerGetState retrieves or initializes per-instance state.
func datePickerGetState(w *Window, cfg *DatePickerCfg) datePickerState {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, ok := sm.Get(cfg.ID)
	if !ok {
		// The window clock, as the calendar's today mark reads it:
		// follows the scrub pin and the TestStep manual clock.
		now := w.Now()
		if len(cfg.Dates) > 0 {
			now = cfg.Dates[0]
		}
		s = datePickerState{
			ViewMonth: int(now.Month()),
			ViewYear:  now.Year(),
			FocusDay:  now.Day(),
		}
	}
	// Clamped on every read, not only at the seed: InputDate writes
	// the state on open with no cfg in reach, and an app may move
	// MinDate/MaxDate while the picker shows. Free when unbounded.
	if c := datePickerClampState(cfg, s); !ok || c != s {
		s = c
		sm.Set(cfg.ID, s)
	}
	return s
}

// DatePickerReset clears the state for a date picker instance.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) DatePickerReset(effectiveID string) {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	sm.Delete(effectiveID)
	w.InvalidateLayout()
}

// datePickerControls builds the header row: month/year + prev/next.
func datePickerControls(
	cfg *DatePickerCfg, state datePickerState, _ *Window,
) View {
	cfgID := cfg.ID
	loc := CurrentLocale()
	monthLabel := loc.FormatDate(datePickerViewTime(state), loc.Date.MonthYear)

	// A FocusDisabled picker takes no focus: the handlers below skip
	// their SetFocus on an empty focusID (#1212).
	focusID := cfg.ID
	if cfg.FocusDisabled {
		focusID = ""
	}
	onToggle := func(ctx EventCtx) {
		sm := StateMap[string, datePickerState](ctx.Window, nsDatePicker, capModerate)
		s, ok := sm.Get(cfgID)
		if !ok {
			return
		}
		s.ShowYearMonthPicker = !s.ShowYearMonthPicker
		sm.Set(cfgID, s)
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		ctx.Window.InvalidateLayout()
		ctx.Consume()
	}

	onPrev := func(ctx EventCtx) {
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		datePickerNavMonth(cfg, -1, ctx.Window)
		ctx.Consume()
	}

	onNext := func(ctx EventCtx) {
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		datePickerNavMonth(cfg, 1, ctx.Window)
		ctx.Consume()
	}

	header := []View{
		Button(ButtonCfg{
			// Namespaced by the picker's ID so two date pickers in
			// one window keep separate focus and state identities.
			ID:            ScopeID(cfgID, "month"),
			FocusDisabled: cfg.FocusDisabled,
			Variant:       ButtonGhost,
			OnClick:       onToggle,
			Content: []View{Text(TextCfg{
				Text: monthLabel, TextStyle: cfg.TextStyle,
			})},
		}),
		Rectangle(RectangleCfg{Sizing: FillFit}),
	}
	if state.ShowYearMonthPicker {
		// The prev/next arrows would be dead — navigation applies
		// to the grid, which is not showing — so a confirm button
		// takes their place instead. Escape is no longer the only
		// way out, and the month label is undiscoverable as a
		// toggle on its own.
		header = append(header, Button(ButtonCfg{
			// Namespaced by the picker's ID, next to the
			// roller it dismisses.
			ID:            ScopeID(cfgID, "done"),
			FocusDisabled: cfg.FocusDisabled,
			// A filled primary button with a localized OK label reads as
			// the submit control. The ghost check glyph it replaces had no
			// fill and read as decoration (#1497).
			Variant: ButtonPrimary,
			OnClick: func(ctx EventCtx) {
				datePickerRollerDismissFor(cfg, ctx.Window)
				ctx.Consume()
			},
			// No TextStyle: an unstyled label takes the default color,
			// which the primary variant recolors to the on-accent color.
			Content: []View{Text(TextCfg{
				Text: CurrentLocale().StrOK,
			})},
		}))
	} else {
		// An arrow disables at a MinDate/MaxDate edge, so the bound
		// shows instead of a button that does nothing (#1497).
		viewKey := datePickerMonthKey(state.ViewYear, state.ViewMonth)
		prevKey, nextKey := viewKey-1, viewKey+1
		header = append(header,
			Button(ButtonCfg{
				ID:            ScopeID(cfgID, "prev"),
				A11YCfg:       A11YCfg{A11YLabel: CurrentLocale().StrPrevMonth},
				FocusDisabled: cfg.FocusDisabled,
				Variant:       ButtonGhost,
				Disabled:      !datePickerMonthInRange(cfg, prevKey/12, prevKey%12+1),
				OnClick:       onPrev,
				Content: []View{Text(TextCfg{
					Text:      IconArrowLeft,
					TextStyle: CurrentTheme().TextStyleIconMedium,
				})},
			}),
			Button(ButtonCfg{
				ID:            ScopeID(cfgID, "next"),
				A11YCfg:       A11YCfg{A11YLabel: CurrentLocale().StrNextMonth},
				FocusDisabled: cfg.FocusDisabled,
				Variant:       ButtonGhost,
				Disabled:      !datePickerMonthInRange(cfg, nextKey/12, nextKey%12+1),
				OnClick:       onNext,
				Content: []View{Text(TextCfg{
					Text:      IconArrowRight,
					TextStyle: CurrentTheme().TextStyleIconMedium,
				})},
			}),
		)
	}

	return Row(ContainerCfg{
		VAlign:     VAlignMiddle,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Sizing:     FillFit,
		Content:    header,
	})
}

// datePickerOnKeyDown handles arrow key navigation.
func datePickerOnKeyDown(cfg *DatePickerCfg, e *Event, w *Window) {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, ok := sm.Get(cfg.ID)
	if !ok {
		return
	}
	days := datePickerDaysInMonth(s.ViewMonth, s.ViewYear)

	update := func() {
		sm.Set(cfg.ID, s)
		w.InvalidateLayout()
		e.IsHandled = true
	}
	// moveTo puts focus on day, clamped into MinDate/MaxDate, and
	// moves the view month with it. datePickerCivilDay normalizes a
	// day past either end of the month into the neighbor month. A day
	// the zone skipped whole comes back as the day after; step over it
	// in the direction of travel (dir), or Left would land on the day
	// it started from and focus would never get past the gap.
	moveTo := func(day, dir int) {
		vy, vm := s.ViewYear, time.Month(s.ViewMonth)
		d := datePickerCivilDay(vy, vm, day)
		if d.Day() != time.Date(vy, vm, day, 0, 0, 0, 0, time.UTC).Day() {
			d = datePickerCivilDay(vy, vm, day+dir)
		}
		d = datePickerClampDay(cfg, d)
		s.ViewYear, s.ViewMonth, s.FocusDay = d.Year(), int(d.Month()), d.Day()
		update()
	}

	switch e.KeyCode {
	case KeyLeft:
		moveTo(s.FocusDay-1, -1)
	case KeyRight:
		moveTo(s.FocusDay+1, 1)
	case KeyUp:
		moveTo(s.FocusDay-7, -1)
	case KeyDown:
		moveTo(s.FocusDay+7, 1)
	case KeyHome:
		moveTo(1, 1)
	case KeyEnd:
		moveTo(days, -1)
	case KeyEnter, KeySpace:
		// The day buttons refuse a disallowed date, so the grid's own
		// keys must too. The key is still the grid's.
		// A FocusDay the zone skipped whole builds as the day after,
		// which the grid shows disabled; refuse it as the cell does.
		day := datePickerCivilDay(s.ViewYear, time.Month(s.ViewMonth), s.FocusDay)
		if day.Day() != s.FocusDay || datePickerIsDisabled(day, cfg) {
			e.IsHandled = true
			return
		}
		dates := datePickerUpdateSelections(
			s.FocusDay, s, cfg.Dates,
			cfg.SelectMultiple)
		if cfg.OnSelect != nil {
			cfg.OnSelect(dates, EventCtx{nil, e, w})
		}
		e.IsHandled = true
	}
}

// datePickerUpdateSelections toggles the selected day.
func datePickerUpdateSelections(
	day int, state datePickerState,
	current []time.Time, multi bool,
) []time.Time {
	sel := datePickerCivilDay(state.ViewYear, time.Month(state.ViewMonth), day)
	if !multi {
		return []time.Time{sel}
	}
	// Toggle in multi-select mode.
	for i, d := range current {
		if isSameDay(d, sel) {
			result := make([]time.Time, 0, len(current)-1)
			result = append(result, current[:i]...)
			return append(result, current[i+1:]...)
		}
	}
	return append(current, sel)
}

// datePickerDaysInMonth returns the number of days in a month.
func datePickerDaysInMonth(month, year int) int {
	t := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	return t.Day()
}

// datePickerCellSize returns the width/height for a single day cell.
// V calculates dynamically via text measurement; approximate here.
func datePickerCellSize(cfg *DatePickerCfg) float32 {
	switch cfg.WeekdaysLen {
	case WeekdayFull:
		return 76
	case WeekdayThreeLetter:
		return 44
	default:
		return 36
	}
}

func applyDatePickerDefaults(cfg *DatePickerCfg) {
	d := &defaultDatePickerStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.ColorTextOnSelect.IsSet() {
		cfg.ColorTextOnSelect = d.ColorTextOnSelect
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if !cfg.CellSpacing.IsSet() {
		cfg.CellSpacing = SpacingPx(d.cellSpacing)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(d.Radius)
	}
}
