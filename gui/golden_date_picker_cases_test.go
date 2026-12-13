package gui

import "time"

// goldenDatePickerCases records date picker states that the main case
// list does not reach. Kept in its own file: golden_cases_test.go is
// past the file size limit.
func goldenDatePickerCases() []goldenCase {
	return []goldenCase{
		{
			// Year/month roller open: the header shows the primary OK
			// button in place of the prev/next arrows (#1497). No other
			// golden records this state. State is seeded before the
			// first frame, so the picker opens with the roller showing.
			name:   "datepicker_roller_open",
			height: 360,
			build: func(w *Window) View {
				sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
				sm.Set("dp", datePickerState{
					ViewMonth: 8, ViewYear: 2026, FocusDay: 15,
					ShowYearMonthPicker: true,
				})
				return DatePicker(DatePickerCfg{
					ID:    "dp",
					Dates: []time.Time{time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)},
				})
			},
		},
		{
			// MinDate/MaxDate and DateDisabled (#1497): days before the
			// 10th and after the 24th, and the 15th, draw disabled; the
			// prev and next arrows disable because both bounds sit in
			// the view month.
			name:   "datepicker_bounds",
			height: 360,
			build: func(_ *Window) View {
				return DatePicker(DatePickerCfg{
					ID:           "dp",
					Dates:        []time.Time{time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)},
					MinDate:      time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC),
					MaxDate:      time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC),
					DateDisabled: func(d time.Time) bool { return d.Day() == 15 },
				})
			},
		},
		{
			// Today and weekends (#1497): the window clock is pinned to
			// 12 August 2026, so the 12th draws the today ring. The
			// Saturdays and Sundays draw in the theme's weekend color;
			// the selected Saturday, the 22nd, keeps the text-on-select.
			name:   "datepicker_today_weekend",
			height: 360,
			build: func(w *Window) View {
				now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
				w.setVirtualNow(&now)
				return DatePicker(DatePickerCfg{
					ID:    "dp",
					Dates: []time.Time{time.Date(2026, 8, 22, 0, 0, 0, 0, time.UTC)},
				})
			},
		},
		{
			// DayStyle (#1497): an app-styled booked range fills the
			// 3rd to the 7th, the 14th draws its number in red, and
			// the 25th takes a blue ring. Every other day keeps the
			// default look.
			name:   "datepicker_day_style",
			height: 360,
			build: func(_ *Window) View {
				return DatePicker(DatePickerCfg{
					ID:    "dp",
					Dates: []time.Time{time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)},
					DayStyle: func(day time.Time, _ DatePickerDayState) DatePickerDayStyle {
						switch d := day.Day(); {
						case d >= 3 && d <= 7:
							return DatePickerDayStyle{Fill: RGB(250, 210, 120)}
						case d == 14:
							return DatePickerDayStyle{Text: RGB(220, 40, 40)}
						case d == 25:
							return DatePickerDayStyle{Border: RGB(40, 90, 220)}
						}
						return DatePickerDayStyle{}
					},
				})
			},
		},
	}
}
