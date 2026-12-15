package gui

import (
	"strings"
	"testing"
	"time"
)

// calendarShown returns the first weekday label of the calendar in
// layout, and the column (0-6) of the day button whose ID ends in dayID.
func calendarShown(t *testing.T, layout *Layout, dayID string) (first string, column int) {
	t.Helper()
	column = -1
	var walk func(l *Layout)
	walk = func(l *Layout) {
		for i := range l.Children {
			child := &l.Children[i]
			if strings.HasSuffix(child.Shape.ID, dayID) {
				column = i
			}
			if first == "" && len(l.Children) == 7 && i == 0 {
				first = firstTextOf(child)
			}
			walk(child)
		}
	}
	walk(layout)
	if column < 0 {
		t.Fatalf("day %q not found", dayID)
	}
	return first, column
}

func firstTextOf(l *Layout) string {
	if l.Shape.TC != nil && l.Shape.TC.Text != "" {
		return l.Shape.TC.Text
	}
	for i := range l.Children {
		if s := firstTextOf(&l.Children[i]); s != "" {
			return s
		}
	}
	return ""
}

// March 14, 2026 is a Saturday.
var firstDayTestDate = time.Date(2026, time.March, 14, 0, 0, 0, 0, time.Local)

// A calendar's week starts on the locale's first day, which can be any
// weekday, and FirstDayOfWeek wins over it. The header and the days
// move together.
func TestCalendarFirstDayOfWeek(t *testing.T) {
	restoreLocale(t)
	saturdayFirst := LocaleEnUS
	saturdayFirst.Date.FirstDayOfWeek = time.Saturday
	for _, c := range []struct {
		name   string
		locale Locale
		own    Opt[time.Weekday]
		want   time.Weekday
	}{
		{"en-US", LocaleEnUS, Opt[time.Weekday]{}, time.Sunday},
		{"de-DE", LocaleDeDE, Opt[time.Weekday]{}, time.Monday},
		{"Saturday first", saturdayFirst, Opt[time.Weekday]{}, time.Saturday},
		{"ar-SA", LocaleArSA, Opt[time.Weekday]{}, time.Saturday},
		{"own Sunday in de-DE", LocaleDeDE, Some(time.Sunday), time.Sunday},
		{"own Wednesday", LocaleEnUS, Some(time.Wednesday), time.Wednesday},
		{"own value too large", LocaleEnUS, Some(time.Weekday(8)), time.Monday},
		{"own value negative", LocaleEnUS, Some(time.Weekday(-1)), time.Saturday},
	} {
		SetLocale(c.locale)
		wantColumn := int(time.Saturday-c.want+7) % 7

		w := NewTestWindow(t, WindowCfg{Width: 500, Height: 500})
		picker := w.TestRender(func(*Window) View {
			return DatePicker(DatePickerCfg{ID: "cal", Dates: []time.Time{firstDayTestDate},
				WeekdaysLen: WeekdayFull, FirstDayOfWeek: c.own})
		})
		first, column := calendarShown(t, picker, ScopeIDN("", "day", 14))
		if want := c.locale.WeekdaysFull[c.want]; first != want || column != wantColumn {
			t.Errorf("%s: DatePicker starts on %q with day 14 in column %d, want %q and %d",
				c.name, first, column, want, wantColumn)
		}

		w = NewTestWindow(t, WindowCfg{Width: 500, Height: 500})
		view := func(*Window) View {
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{
				InputDate(InputDateCfg{ID: "in", Date: firstDayTestDate,
					WeekdaysLen: WeekdayFull, FirstDayOfWeek: c.own}),
			}})
		}
		w.TestRender(view)
		openInputDate(t, w, "in")
		first, column = calendarShown(t, w.TestRender(nil), ScopeIDN("", "day", 14))
		if want := c.locale.WeekdaysFull[c.want]; first != want || column != wantColumn {
			t.Errorf("%s: InputDate starts on %q with day 14 in column %d, want %q and %d",
				c.name, first, column, want, wantColumn)
		}
	}
}

// Every day of a month is in the column of its weekday, for every first
// day and every weekday that a month can start on.
func TestCalendarColumnsMatchWeekdays(t *testing.T) {
	restoreLocale(t)
	for start := time.Sunday; start <= time.Saturday; start++ {
		for month := time.January; month <= time.December; month++ {
			w := NewTestWindow(t, WindowCfg{Width: 500, Height: 500})
			layout := w.TestRender(func(*Window) View {
				return DatePicker(DatePickerCfg{ID: "cal", FirstDayOfWeek: Some(start),
					Dates: []time.Time{time.Date(2026, month, 14, 0, 0, 0, 0, time.Local)}})
			})
			for _, day := range []int{1, 14, 28} {
				_, column := calendarShown(t, layout, ScopeIDN("", "day", day))
				weekday := time.Date(2026, month, day, 0, 0, 0, 0, time.Local).Weekday()
				if got := time.Weekday(datePickerWeekdayIndex(column, start)); got != weekday {
					t.Errorf("week from %s: %s %d is under %s, want %s", start, month, day, got, weekday)
				}
			}
		}
	}
}
