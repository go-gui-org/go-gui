package gui

import (
	"testing"
	"time"
)

// dpCell is what a test reads back from one rendered day cell.
type dpCell struct {
	fill, border, text Color
}

// dpDayCell finds day d of the picker id in l and returns its fill,
// border and day-number colors.
func dpDayCell(t *testing.T, l *Layout, id string, d int) dpCell {
	t.Helper()
	cell := findShapeByID(l, ScopeIDN(id, "day", d))
	if cell == nil {
		t.Fatalf("day %d cell not found", d)
	}
	ts := dpFirstTextStyle(cell)
	if ts == nil {
		t.Fatalf("day %d has no text", d)
	}
	return dpCell{
		fill:   cell.Shape.Color,
		border: cell.Shape.ColorBorder,
		text:   ts.Color,
	}
}

// dpFirstTextStyle returns the first text style under l, depth first.
func dpFirstTextStyle(l *Layout) *TextStyle {
	if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.TextStyle != nil {
		return l.Shape.TC.TextStyle
	}
	for i := range l.Children {
		if ts := dpFirstTextStyle(&l.Children[i]); ts != nil {
			return ts
		}
	}
	return nil
}

// August 2026 opens on a Saturday: the 1st, 2nd, 8th and 9th are
// weekend days, the 3rd to the 7th are not.

// The theme gives weekend day numbers their own text color, and the
// other days keep the body text (#1497).
func TestDatePickerWeekendTextUsesTheme(t *testing.T) {
	dn := &defaultDatePickerStyle
	if !dn.ColorTextWeekend.IsSet() {
		t.Fatal("theme leaves ColorTextWeekend unset")
	}
	if dn.ColorTextWeekend == dn.TextStyle.Color {
		t.Fatal("ColorTextWeekend matches body text: weekends do not stand out")
	}
	w := &Window{}
	l := generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-we",
		Dates: []time.Time{dpDay(2026, 8, 20)},
	}), w)
	for _, d := range []int{1, 2, 8, 9} {
		if got := dpDayCell(t, &l, "dp-we", d).text; got != dn.ColorTextWeekend {
			t.Errorf("day %d text = %v, want weekend %v", d, got, dn.ColorTextWeekend)
		}
	}
	for _, d := range []int{3, 4, 7} {
		if got := dpDayCell(t, &l, "dp-we", d).text; got != dn.TextStyle.Color {
			t.Errorf("day %d text = %v, want body %v", d, got, dn.TextStyle.Color)
		}
	}
}

// A selected weekend day keeps the text drawn over the selected fill:
// the weekend color must not land on ColorSelect (#373).
func TestDatePickerSelectedWeekendKeepsTextOnSelect(t *testing.T) {
	dn := &defaultDatePickerStyle
	w := &Window{}
	l := generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-wesel",
		Dates: []time.Time{dpDay(2026, 8, 8)},
	}), w)
	if got := dpDayCell(t, &l, "dp-wesel", 8).text; got != dn.ColorTextOnSelect {
		t.Errorf("selected weekend text = %v, want %v", got, dn.ColorTextOnSelect)
	}
}

// DayStyle gets each in-month day at its local start with the state
// the picker computed for it.
func TestDatePickerDayStyleGetsState(t *testing.T) {
	w := &Window{}
	now := time.Date(2026, 8, 5, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&now)
	seen := map[int]DatePickerDayState{}
	var bad []time.Time
	_ = generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-st",
		Dates:   []time.Time{dpDay(2026, 8, 8)},
		MaxDate: dpDay(2026, 8, 25),
		DayStyle: func(day time.Time, st DatePickerDayState) DatePickerDayStyle {
			if !isLocalDayStart(day) || day.Month() != time.August {
				bad = append(bad, day)
			}
			seen[day.Day()] = st
			return DatePickerDayStyle{}
		},
	}), w)
	if len(bad) > 0 {
		t.Errorf("DayStyle got days off local start or outside August: %v", bad)
	}
	if len(seen) != 31 {
		t.Errorf("DayStyle called for %d days, want 31", len(seen))
	}
	want := map[int]DatePickerDayState{
		5:  {Today: true},
		8:  {Selected: true, Weekend: true},
		9:  {Weekend: true},
		10: {},
		26: {Disabled: true},
		29: {Weekend: true, Disabled: true},
	}
	for d, st := range want {
		if seen[d] != st {
			t.Errorf("day %d state = %+v, want %+v", d, seen[d], st)
		}
	}
}

// Each set color in the returned style replaces that part of the
// default look. An unset color keeps the default, so a style that
// sets only Fill leaves the text and border alone.
func TestDatePickerDayStyleOverrides(t *testing.T) {
	build := func(ds func(time.Time, DatePickerDayState) DatePickerDayStyle) Layout {
		w := &Window{}
		now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
		w.setVirtualNow(&now)
		return generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-ov",
			Dates:    []time.Time{dpDay(2026, 8, 20)},
			MaxDate:  dpDay(2026, 8, 25),
			DayStyle: ds,
		}), w)
	}
	base := build(nil)
	styled := build(func(day time.Time, _ DatePickerDayState) DatePickerDayStyle {
		switch day.Day() {
		case 10:
			return DatePickerDayStyle{Fill: Red}
		case 11:
			return DatePickerDayStyle{Text: Green}
		case 12, 13: // 12 is today: Border replaces the today ring
			return DatePickerDayStyle{Border: Blue}
		case 20: // selected: Fill replaces the selected fill
			return DatePickerDayStyle{Fill: Orange}
		case 26: // disabled by MaxDate
			return DatePickerDayStyle{Text: Green}
		}
		return DatePickerDayStyle{}
	})

	b10, s10 := dpDayCell(t, &base, "dp-ov", 10), dpDayCell(t, &styled, "dp-ov", 10)
	if s10.fill != Red {
		t.Errorf("day 10 fill = %v, want Red", s10.fill)
	}
	if s10.text != b10.text || s10.border != b10.border {
		t.Errorf("day 10 Fill-only style moved text/border: %+v vs %+v", s10, b10)
	}

	b11, s11 := dpDayCell(t, &base, "dp-ov", 11), dpDayCell(t, &styled, "dp-ov", 11)
	if s11.text != Green {
		t.Errorf("day 11 text = %v, want Green", s11.text)
	}
	if s11.fill != b11.fill || s11.border != b11.border {
		t.Errorf("day 11 Text-only style moved fill/border: %+v vs %+v", s11, b11)
	}

	for _, d := range []int{12, 13} {
		if got := dpDayCell(t, &styled, "dp-ov", d).border; got != Blue {
			t.Errorf("day %d border = %v, want Blue", d, got)
		}
	}

	// A disabled day still dims: the app's text color keeps its hue
	// and takes the disabled role's alpha, not just any translucency.
	s26 := dpDayCell(t, &styled, "dp-ov", 26)
	wantDisabled := withRoleAlpha(TextStyle{Color: Green}, guiTheme.TextStyleDisabled).Color
	if s26.text != wantDisabled {
		t.Errorf("disabled day 26 text = %v, want Green at the disabled alpha %v", s26.text, wantDisabled)
	}

	// A selected day takes the app fill but keeps the text drawn over
	// it: the fill and the day number on it travel together (#373).
	s20 := dpDayCell(t, &styled, "dp-ov", 20)
	if s20.fill != Orange {
		t.Errorf("day 20 fill = %v, want Orange", s20.fill)
	}
	if s20.text != White {
		t.Errorf("day 20 text = %v, want text-on-select %v", s20.text, White)
	}

	// Days the style leaves alone render exactly as without it.
	for _, d := range []int{1, 14, 19} {
		if b, s := dpDayCell(t, &base, "dp-ov", d), dpDayCell(t, &styled, "dp-ov", d); b != s {
			t.Errorf("day %d changed under an empty style: %+v vs %+v", d, s, b)
		}
	}
}

// A DayStyle Text on a selected day replaces the text-on-select color:
// the selected fill and the day number on it travel together (#373),
// unless the app restyles the number itself.
func TestDatePickerDayStyleTextOverridesSelected(t *testing.T) {
	w := &Window{}
	now := time.Date(2026, 8, 12, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&now)
	l := generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-seltext",
		Dates: []time.Time{dpDay(2026, 8, 20)},
		DayStyle: func(day time.Time, _ DatePickerDayState) DatePickerDayStyle {
			if day.Day() == 20 {
				return DatePickerDayStyle{Text: Purple}
			}
			return DatePickerDayStyle{}
		},
	}), w)
	if got := dpDayCell(t, &l, "dp-seltext", 20).text; got != Purple {
		t.Errorf("selected day 20 text = %v, want app Text %v", got, Purple)
	}
}

// The focus ring is the keyboard user's only cue: a DayStyle Border
// does not hide it on the focused day.
func TestDatePickerDayStyleFocusRingWins(t *testing.T) {
	w := &Window{}
	cfg := DatePickerCfg{ID: "dp-fr",
		Dates: []time.Time{dpDay(2026, 8, 20)},
		DayStyle: func(time.Time, DatePickerDayState) DatePickerDayStyle {
			return DatePickerDayStyle{Border: Blue}
		},
	}
	w.SetFocus("dp-fr")
	l := generateViewLayout(DatePicker(cfg), w)
	got := dpDayCell(t, &l, "dp-fr", 20).border
	if got == Blue || got != defaultDatePickerStyle.Colors.BorderFocus {
		t.Errorf("focused day border = %v, want focus ring %v", got,
			defaultDatePickerStyle.Colors.BorderFocus)
	}
	// The hook itself applies: an unfocused day takes the app border.
	if got := dpDayCell(t, &l, "dp-fr", 21).border; got != Blue {
		t.Errorf("unfocused day border = %v, want Blue", got)
	}
}

// A caller's own text color keeps its hue on weekends: the theme's
// weekend color was matched to the theme's text, not to the caller's,
// so a custom color takes the secondary role's alpha instead (#1497).
func TestDatePickerWeekendCustomTextKeepsHue(t *testing.T) {
	ts := defaultDatePickerStyle.TextStyle
	ts.Color = Red
	w := &Window{}
	l := generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-wcust",
		Dates:     []time.Time{dpDay(2026, 8, 20)},
		TextStyle: ts,
	}), w)
	want := withRoleAlpha(ts, guiTheme.TextStyleSecondary).Color
	for _, d := range []int{1, 2, 8, 9} {
		if got := dpDayCell(t, &l, "dp-wcust", d).text; got != want {
			t.Errorf("day %d text = %v, want caller hue at secondary alpha %v",
				d, got, want)
		}
	}
	if want == defaultDatePickerStyle.ColorTextWeekend {
		t.Errorf("want = weekend %v: custom hue lost", want)
	}
	for _, d := range []int{3, 4, 7} {
		if got := dpDayCell(t, &l, "dp-wcust", d).text; got != ts.Color {
			t.Errorf("day %d text = %v, want caller %v", d, got, ts.Color)
		}
	}
}

// Adjacent-month days are context, not restyles: with
// ShowAdjacentMonths DayStyle still sees only in-month days (#1497).
func TestDatePickerDayStyleSkipsAdjacentMonths(t *testing.T) {
	w := &Window{}
	var months []time.Month
	_ = generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-adj",
		Dates:              []time.Time{dpDay(2026, 8, 20)},
		ShowAdjacentMonths: true,
		DayStyle: func(day time.Time, _ DatePickerDayState) DatePickerDayStyle {
			months = append(months, day.Month())
			return DatePickerDayStyle{}
		},
	}), w)
	if len(months) != 31 {
		t.Fatalf("DayStyle called for %d days, want 31", len(months))
	}
	for _, m := range months {
		if m != time.August {
			t.Errorf("DayStyle got adjacent month %v", m)
		}
	}
}

// InputDate hands DayStyle to the calendar it opens.
func TestInputDateCalendarGetsDayStyle(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	view := func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "in",
				Date: dpDay(2026, 8, 20),
				DayStyle: func(day time.Time, _ DatePickerDayState) DatePickerDayStyle {
					if day.Day() == 10 {
						return DatePickerDayStyle{Fill: Red}
					}
					return DatePickerDayStyle{}
				},
			}),
		}})
	}
	w.TestRender(view)
	openInputDate(t, w, "in")
	// nil re-renders in place: SetView would clear the open state.
	l := w.TestRender(nil)
	cell, ok := l.FindByID(ScopeIDN(ScopeID("in", "picker"), "day", 10))
	if !ok {
		t.Fatal("day 10 cell not found")
	}
	if cell.Shape.Color != Red {
		t.Errorf("day 10 fill = %v, want Red", cell.Shape.Color)
	}
}

// A recolor with WithColors moves the secondary role, so the default
// weekend color, which sits on that role, must move with it. A stale
// weekend would keep the old page's gray on the new background.
func TestWithColorsWeekendFollowsSecondary(t *testing.T) {
	theme := ThemeLight.WithColors(ColorOverrides{
		ColorBackground: RGB(20, 24, 32),
		ColorPanel:      RGB(30, 34, 44),
	})
	if theme.TextStyleSecondary.Color == ThemeLight.TextStyleSecondary.Color {
		t.Fatal("recolor left the secondary role unchanged; test proves nothing")
	}
	if theme.datePickerStyle.ColorTextWeekend != theme.TextStyleSecondary.Color {
		t.Errorf("weekend %v, want secondary %v",
			theme.datePickerStyle.ColorTextWeekend, theme.TextStyleSecondary.Color)
	}
}
