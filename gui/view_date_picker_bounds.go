package gui

import "time"

// Date bounds for DatePicker (#1497, item 35). MinDate and MaxDate are
// compared by calendar day only, so each side packs into an int key
// that orders like the day. No time.Time arithmetic on the hot path:
// datePickerIsDisabled runs once per cell, 42 times a frame.

// datePickerDayKey packs a calendar day into an int that orders like
// the day.
func datePickerDayKey(t time.Time) int {
	y, m, d := t.Date()
	return y*10000 + int(m)*100 + d
}

// datePickerMonthKey counts months from year 0, so adjacent months
// differ by one across a year boundary.
func datePickerMonthKey(year, month int) int {
	return year*12 + month - 1
}

// datePickerOutOfRange reports whether d falls before MinDate or after
// MaxDate. A zero bound is open on that side.
func datePickerOutOfRange(d time.Time, cfg *DatePickerCfg) bool {
	k := datePickerDayKey(d)
	if !cfg.MinDate.IsZero() && k < datePickerDayKey(cfg.MinDate) {
		return true
	}
	return !cfg.MaxDate.IsZero() && k > datePickerDayKey(cfg.MaxDate)
}

// datePickerMonthInRange reports whether the month holds at least one
// day inside the bounds. The arrows and month navigation use it.
func datePickerMonthInRange(cfg *DatePickerCfg, year, month int) bool {
	mk := datePickerMonthKey(year, month)
	if !cfg.MinDate.IsZero() &&
		mk < datePickerMonthKey(cfg.MinDate.Year(), int(cfg.MinDate.Month())) {
		return false
	}
	return cfg.MaxDate.IsZero() ||
		mk <= datePickerMonthKey(cfg.MaxDate.Year(), int(cfg.MaxDate.Month()))
}

// datePickerCivilDay returns the calendar day y-m-d as a local time,
// the form the grid's cells use. A day past either end of the month
// normalizes into the neighbor month first, in UTC, which has no clock
// changes. Local midnight does not exist on a day whose clocks jump
// forward at 00:00 (America/Santiago, 8 September 2024): time.Date
// then answers 23:00 the day before, and a day read back from it is
// one short. The first hour of the day that exists is taken instead,
// so the year, month and day survive. The loop runs only on such a
// day. A day a zone skipped whole (Pacific/Apia, 30 December 2011) has
// no hour at all and comes back as the start of the day after: callers
// that need the day itself compare Day() with the day they asked for.
func datePickerCivilDay(y int, m time.Month, d int) time.Time {
	y, m, d = time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Date()
	if t, ok := datePickerDayStart(y, m, d); ok {
		return t
	}
	// No zone skips two days running, so the next day exists.
	ny, nm, nd := time.Date(y, m, d+1, 0, 0, 0, 0, time.UTC).Date()
	t, _ := datePickerDayStart(ny, nm, nd)
	return t
}

// datePickerDayStart returns the first whole local hour of y-m-d, and
// false when the day has none.
func datePickerDayStart(y int, m time.Month, d int) (time.Time, bool) {
	for h := range 24 {
		t := time.Date(y, m, d, h, 0, 0, 0, time.Local) //nolint:gosmopolitan // calendar widget uses local timezone
		if t.Day() == d {
			return t, true
		}
	}
	return time.Time{}, false
}

// datePickerLocalDay returns the calendar day of t as a local time,
// the form the grid's cells use.
func datePickerLocalDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return datePickerCivilDay(y, m, d)
}

// datePickerClampDay moves d into [MinDate, MaxDate]. MinDate is
// applied first, so with MinDate after MaxDate the result is MaxDate:
// every day is disabled then, and any fixed answer will do.
func datePickerClampDay(cfg *DatePickerCfg, d time.Time) time.Time {
	if !cfg.MinDate.IsZero() &&
		datePickerDayKey(d) < datePickerDayKey(cfg.MinDate) {
		d = datePickerLocalDay(cfg.MinDate)
	}
	if !cfg.MaxDate.IsZero() &&
		datePickerDayKey(d) > datePickerDayKey(cfg.MaxDate) {
		d = datePickerLocalDay(cfg.MaxDate)
		// A MaxDate the zone skipped whole builds as the day after,
		// past the bound; the last day inside it is the day before.
		// A skipped MinDate already resolves forward, which is inside.
		if d.Day() != cfg.MaxDate.Day() {
			y, m, day := cfg.MaxDate.Date()
			d = datePickerCivilDay(y, m, day-1)
		}
	}
	return d
}

// datePickerClampState moves the view month into the bounds and the
// focused day onto an in-range day of that month. Every path that
// writes the view month calls it: the seed, the roller and its keys.
// The InputDate open path writes the state with no cfg in reach, so
// the per-frame read in datePickerGetState clamps too.
func datePickerClampState(cfg *DatePickerCfg, s datePickerState) datePickerState {
	if cfg.MinDate.IsZero() && cfg.MaxDate.IsZero() {
		return s
	}
	mk := datePickerMonthKey(s.ViewYear, s.ViewMonth)
	if !cfg.MinDate.IsZero() {
		mk = max(mk, datePickerMonthKey(cfg.MinDate.Year(), int(cfg.MinDate.Month())))
	}
	if !cfg.MaxDate.IsZero() {
		mk = min(mk, datePickerMonthKey(cfg.MaxDate.Year(), int(cfg.MaxDate.Month())))
	}
	s.ViewYear, s.ViewMonth = mk/12, mk%12+1
	day := min(max(s.FocusDay, 1), datePickerDaysInMonth(s.ViewMonth, s.ViewYear))
	c := datePickerClampDay(cfg,
		datePickerCivilDay(s.ViewYear, time.Month(s.ViewMonth), day))
	// The clamped day leaves the month only when MinDate is after
	// MaxDate; keep the in-month day then rather than jump the view.
	if c.Year() == s.ViewYear && int(c.Month()) == s.ViewMonth {
		day = c.Day()
	}
	s.FocusDay = day
	return s
}

// datePickerRollerYears returns the roller's year drum bounds from the
// date bounds. Zero leaves the roller's own default (1900, 2100). A
// one-sided bound beyond the far default moves that default with it,
// so a one-sided bound never arrives as MinYear > MaxYear for the
// roller to swap. A two-sided inverted bound (MinDate after MaxDate)
// still returns MinYear > MaxYear; the roller swaps it, which is
// harmless because every day is disabled then.
func datePickerRollerYears(cfg *DatePickerCfg) (minYear, maxYear int) {
	if !cfg.MinDate.IsZero() {
		minYear = cfg.MinDate.Year()
	}
	if !cfg.MaxDate.IsZero() {
		maxYear = cfg.MaxDate.Year()
	}
	if maxYear == 0 && minYear > 2100 {
		maxYear = minYear
	}
	if minYear == 0 && maxYear != 0 && maxYear < 1900 {
		minYear = maxYear
	}
	return minYear, maxYear
}
