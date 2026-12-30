package gui

import "time"

// DatePickerDayState is what the picker knows about one day when it
// asks DatePickerCfg.DayStyle for that day's colors (#1497).
type DatePickerDayState struct {
	// Today is the window clock's current day.
	Today bool
	// Selected is a day in DatePickerCfg.Dates.
	Selected bool
	// Weekend is a Saturday or a Sunday.
	Weekend bool
	// Disabled is a day that cannot be picked: outside MinDate and
	// MaxDate, outside an Allowed* list, or refused by DateDisabled.
	Disabled bool
}

// DatePickerDayStyle holds the colors DayStyle returns for one day.
// Each unset color keeps the picker's default, so the zero value
// changes nothing.
type DatePickerDayStyle struct {
	// Fill is the cell background. On a selected day it replaces the
	// selected fill.
	Fill Color
	// Text is the day number's color. A disabled day still dims it.
	Text Color
	// Border is the 2px cell ring. It replaces the today ring; the
	// focus ring still wins over it.
	Border Color
}

// datePickerIsWeekend reports whether d falls on a Saturday or a
// Sunday. Locale carries no weekend days, so the picker uses the two
// that most calendars mark.
func datePickerIsWeekend(d time.Time) bool {
	wd := d.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// datePickerWeekendText returns the text style for an unselected
// weekend day. With the theme's text color the theme's weekend color
// applies. A caller's own text color keeps its hue at the secondary
// role's alpha instead: the theme color was matched to the theme's
// text, not to the caller's.
func datePickerWeekendText(ts TextStyle) TextStyle {
	dn := &defaultDatePickerStyle
	if ts.Color == dn.TextStyle.Color {
		ts.Color = dn.ColorTextWeekend
		return ts
	}
	return withRoleAlpha(ts, guiTheme.TextStyleSecondary)
}

// datePickerDisabledText is a day number in the disabled role. keepHue is set
// for an on-select or DayStyle color, which is kept even when it equals the
// body color: only its alpha changes.
func datePickerDisabledText(ts TextStyle, keepHue bool) TextStyle {
	if keepHue {
		return withRoleAlpha(ts, guiTheme.TextStyleDisabled)
	}
	return themedRole(ts, guiTheme.TextStyleDisabled)
}
