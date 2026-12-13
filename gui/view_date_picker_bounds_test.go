package gui

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Tests for the date bounds and the disabled-day predicate (#1497,
// item 35): MinDate/MaxDate and DateDisabled on DatePickerCfg and
// InputDateCfg.

// dpDay builds a local-midnight day, the form the picker's cells use.
func dpDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
}

func TestDatePickerIsDisabledMinMax(t *testing.T) {
	// The bounds carry a time of day on purpose: only the calendar day
	// counts, so 15:00 on the 10th still allows the 10th itself.
	cfg := DatePickerCfg{
		MinDate: time.Date(2026, 3, 10, 15, 0, 0, 0, time.Local), //nolint:gosmopolitan // picker is local
		MaxDate: time.Date(2026, 4, 20, 1, 0, 0, 0, time.Local),  //nolint:gosmopolitan // picker is local
	}
	cases := []struct {
		day  time.Time
		want bool
	}{
		{dpDay(2026, 3, 9), true},
		{dpDay(2026, 3, 10), false},
		{dpDay(2026, 4, 1), false},
		{dpDay(2026, 4, 20), false},
		{dpDay(2026, 4, 21), true},
		{dpDay(2025, 12, 31), true},
	}
	for _, c := range cases {
		if got := datePickerIsDisabled(c.day, &cfg); got != c.want {
			t.Errorf("%s disabled = %v, want %v",
				c.day.Format(time.DateOnly), got, c.want)
		}
	}
}

func TestDatePickerIsDisabledOpenBounds(t *testing.T) {
	// A zero bound is unbounded on that side.
	minOnly := DatePickerCfg{MinDate: dpDay(2026, 1, 1)}
	if datePickerIsDisabled(dpDay(3000, 1, 1), &minOnly) {
		t.Error("MinDate alone must not disable later days")
	}
	maxOnly := DatePickerCfg{MaxDate: dpDay(2026, 1, 1)}
	if datePickerIsDisabled(dpDay(1000, 1, 1), &maxOnly) {
		t.Error("MaxDate alone must not disable earlier days")
	}
}

func TestDatePickerMinAfterMaxDisablesAll(t *testing.T) {
	cfg := DatePickerCfg{MinDate: dpDay(2026, 5, 1), MaxDate: dpDay(2026, 4, 1)}
	for _, d := range []time.Time{
		dpDay(2026, 3, 31), dpDay(2026, 4, 15), dpDay(2026, 5, 2),
	} {
		if !datePickerIsDisabled(d, &cfg) {
			t.Errorf("%s enabled with MinDate > MaxDate", d.Format(time.DateOnly))
		}
	}
}

func TestDatePickerDateDisabledPredicate(t *testing.T) {
	cfg := DatePickerCfg{
		DateDisabled: func(d time.Time) bool { return d.Day() == 25 },
	}
	if !datePickerIsDisabled(dpDay(2026, 12, 25), &cfg) {
		t.Error("predicate true must disable the day")
	}
	if datePickerIsDisabled(dpDay(2026, 12, 24), &cfg) {
		t.Error("predicate false must leave the day enabled")
	}
}

// isLocalDayStart is what DateDisabled is promised: the day at local
// midnight, or at the first hour that exists where a clock change skips
// midnight (America/Havana, 8 March 2026). The pointer compare is
// deliberate: time.Parse hands back time.UTC, which is not time.Local
// even where Local is UTC.
func isLocalDayStart(d time.Time) bool {
	y, m, day := d.Date()
	return d.Location() == time.Local && d.Equal(datePickerCivilDay(y, m, day))
}

// What a rendered grid, adjacent cells included, hands the predicate.
func TestDatePickerPredicateGetsLocalMidnight(t *testing.T) {
	w := &Window{}
	var bad []time.Time
	calls := 0
	_ = generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-pred",
		Dates:              []time.Time{dpDay(2026, 3, 10)},
		ShowAdjacentMonths: true,
		DateDisabled: func(d time.Time) bool {
			calls++
			if !isLocalDayStart(d) {
				bad = append(bad, d)
			}
			return false
		},
	}), w)
	if calls == 0 {
		t.Fatal("predicate never called")
	}
	if len(bad) > 0 {
		t.Errorf("predicate got non-local-midnight days: %v", bad)
	}
}

// Every rule disables on its own: a day the allow lists and the bounds
// pass is still disabled by the predicate, and the other way round.
func TestDatePickerDisableRulesCompose(t *testing.T) {
	cfg := DatePickerCfg{
		AllowedMonths: []DatePickerMonths{DatePickerMonths(time.December)},
		MinDate:       dpDay(2026, 12, 5),
		DateDisabled:  func(d time.Time) bool { return d.Day() == 25 },
	}
	cases := []struct {
		day  time.Time
		want bool
	}{
		{dpDay(2026, 12, 10), false}, // passes every rule
		{dpDay(2026, 12, 25), true},  // predicate
		{dpDay(2026, 12, 4), true},   // MinDate
		{dpDay(2027, 1, 10), true},   // AllowedMonths
	}
	for _, c := range cases {
		if got := datePickerIsDisabled(c.day, &cfg); got != c.want {
			t.Errorf("%s disabled = %v, want %v",
				c.day.Format(time.DateOnly), got, c.want)
		}
	}
}

func TestDatePickerNavMonthStopsAtBounds(t *testing.T) {
	w := &Window{}
	cfg := DatePickerCfg{ID: "nav-b",
		MinDate: dpDay(2026, 3, 15), MaxDate: dpDay(2026, 5, 2)}
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	sm.Set("nav-b", datePickerState{ViewMonth: 3, ViewYear: 2026, FocusDay: 15})

	if datePickerNavMonth(&cfg, -1, w) {
		t.Error("nav before the MinDate month must refuse")
	}
	if s, _ := sm.Get("nav-b"); s.ViewMonth != 3 {
		t.Errorf("view moved to %d before MinDate", s.ViewMonth)
	}
	// Two steps forward reach the MaxDate month, a third refuses.
	for range 2 {
		if !datePickerNavMonth(&cfg, 1, w) {
			t.Fatal("nav inside the bounds must move")
		}
	}
	if datePickerNavMonth(&cfg, 1, w) {
		t.Error("nav past the MaxDate month must refuse")
	}
	if s, _ := sm.Get("nav-b"); s.ViewMonth != 5 || s.ViewYear != 2026 {
		t.Errorf("view = %d/%d, want 5/2026", s.ViewMonth, s.ViewYear)
	}
}

// The arrows disable at the edge, so a pointer user sees the bound
// instead of a button that does nothing.
func TestDatePickerArrowsDisableAtBounds(t *testing.T) {
	w := &Window{}
	v := DatePicker(DatePickerCfg{ID: "dp-arrows",
		Dates:   []time.Time{dpDay(2026, 3, 20)},
		MinDate: dpDay(2026, 3, 1), MaxDate: dpDay(2026, 4, 30)})
	l := generateViewLayout(v, w)
	prev := findShapeByID(&l, "dp-arrows:prev")
	next := findShapeByID(&l, "dp-arrows:next")
	if prev == nil || next == nil {
		t.Fatal("prev/next arrows not found")
	}
	if !prev.Shape.Disabled {
		t.Error("prev must disable in the MinDate month")
	}
	if next.Shape.Disabled {
		t.Error("next must stay enabled before the MaxDate month")
	}
	// The mirror edge: in the MaxDate month the next arrow disables
	// while prev stays enabled.
	wMax := &Window{}
	vMax := DatePicker(DatePickerCfg{ID: "dp-arrows-max",
		Dates:   []time.Time{dpDay(2026, 4, 15)},
		MinDate: dpDay(2026, 3, 1), MaxDate: dpDay(2026, 4, 30)})
	lMax := generateViewLayout(vMax, wMax)
	prevMax := findShapeByID(&lMax, "dp-arrows-max:prev")
	nextMax := findShapeByID(&lMax, "dp-arrows-max:next")
	if prevMax == nil || nextMax == nil {
		t.Fatal("prev/next arrows not found in the MaxDate month")
	}
	if prevMax.Shape.Disabled {
		t.Error("prev must stay enabled in the MaxDate month")
	}
	if !nextMax.Shape.Disabled {
		t.Error("next must disable in the MaxDate month")
	}
}

func TestDatePickerKeyboardClampsToBounds(t *testing.T) {
	w := &Window{}
	cfg := DatePickerCfg{ID: "dp-kb",
		Dates:   []time.Time{dpDay(2026, 3, 12)},
		MinDate: dpDay(2026, 3, 10), MaxDate: dpDay(2026, 4, 3)}
	applyDatePickerDefaults(&cfg)
	_ = generateViewLayout(DatePicker(cfg), w)
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)

	key := func(k KeyCode) datePickerState {
		t.Helper()
		datePickerOnKeyDown(&cfg, &Event{KeyCode: k}, w)
		s, _ := sm.Get("dp-kb")
		return s
	}
	// Up a week from the 12th would land on 5 March: stop on the 10th.
	if s := key(KeyUp); s.FocusDay != 10 || s.ViewMonth != 3 {
		t.Errorf("Up = %d/%d, want 10/3", s.FocusDay, s.ViewMonth)
	}
	if s := key(KeyLeft); s.FocusDay != 10 || s.ViewMonth != 3 {
		t.Errorf("Left at MinDate = %d/%d, want 10/3", s.FocusDay, s.ViewMonth)
	}
	// Home in the MinDate month goes to the first allowed day.
	if s := key(KeyHome); s.FocusDay != 10 {
		t.Errorf("Home = %d, want 10", s.FocusDay)
	}
	// Four weeks down: 17, 24 and 31 March, then 7 April stops on
	// MaxDate.
	key(KeyDown)
	key(KeyDown)
	key(KeyDown)
	if s := key(KeyDown); s.FocusDay != 3 || s.ViewMonth != 4 {
		t.Errorf("Down past MaxDate = %d/%d, want 3/4", s.FocusDay, s.ViewMonth)
	}
	if s := key(KeyEnd); s.FocusDay != 3 {
		t.Errorf("End in the MaxDate month = %d, want 3", s.FocusDay)
	}
}

// A picker that opens outside its bounds shows the nearest allowed
// month, not a month of disabled days.
func TestDatePickerViewOpensInsideBounds(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	today := time.Date(2026, 5, 20, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&today)
	// Today is the 20th; in the MinDate month that day is before
	// MinDate too, so focus moves up to MinDate itself.
	cfg := DatePickerCfg{ID: "dp-open", MinDate: dpDay(2026, 8, 25)}
	s := datePickerGetState(w, &cfg)
	if s.ViewMonth != 8 || s.ViewYear != 2026 || s.FocusDay != 25 {
		t.Errorf("view = %d/%d day %d, want 8/2026 day 25",
			s.ViewMonth, s.ViewYear, s.FocusDay)
	}
	// The mirror edge: opening after MaxDate clamps down to the
	// MaxDate month and day, not just the lower bound up.
	cfgMax := DatePickerCfg{ID: "dp-open-max", MaxDate: dpDay(2026, 1, 10)}
	sMax := datePickerGetState(w, &cfgMax)
	if sMax.ViewMonth != 1 || sMax.ViewYear != 2026 || sMax.FocusDay != 10 {
		t.Errorf("view = %d/%d day %d, want 1/2026 day 10",
			sMax.ViewMonth, sMax.ViewYear, sMax.FocusDay)
	}
}

func TestDatePickerRollerKeyDownClamps(t *testing.T) {
	w := &Window{}
	cfg := DatePickerCfg{ID: "dp-rk",
		MinDate: dpDay(2025, 11, 20), MaxDate: dpDay(2026, 2, 5)}
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)

	s := datePickerState{ViewMonth: 11, ViewYear: 2025, FocusDay: 25,
		ShowYearMonthPicker: true}
	datePickerRollerKeyDown(sm, &cfg, s, &Event{KeyCode: KeyUp}, w)
	if got, _ := sm.Get("dp-rk"); got.ViewMonth != 11 || got.ViewYear != 2025 {
		t.Errorf("Up at MinDate month = %d/%d, want 11/2025",
			got.ViewMonth, got.ViewYear)
	}
	// Shift+Down is a year: 2026-11 is past MaxDate, so it clamps to
	// the MaxDate month.
	datePickerRollerKeyDown(sm, &cfg, s,
		&Event{KeyCode: KeyDown, Modifiers: ModShift}, w)
	got, _ := sm.Get("dp-rk")
	if got.ViewMonth != 2 || got.ViewYear != 2026 {
		t.Errorf("Shift+Down = %d/%d, want 2/2026", got.ViewMonth, got.ViewYear)
	}
	if got.FocusDay != 5 {
		t.Errorf("FocusDay = %d, want 5 (MaxDate)", got.FocusDay)
	}
}

// The year drum follows the bounds: unbounded takes the roller's own
// default, one-sided keeps the other default, and a one-sided bound
// beyond the far default narrows to itself instead of inverting.
func TestDatePickerRollerYears(t *testing.T) {
	cases := []struct {
		name             string
		min, max         time.Time
		wantMin, wantMax int
	}{
		{"unbounded", time.Time{}, time.Time{}, 0, 0},
		{"min only", dpDay(2026, 3, 10), time.Time{}, 2026, 0},
		{"max only", time.Time{}, dpDay(2024, 7, 3), 0, 2024},
		{"both", dpDay(2025, 11, 20), dpDay(2026, 2, 5), 2025, 2026},
		{"inverted", dpDay(2027, 5, 1), dpDay(2025, 4, 1), 2027, 2025},
		{"min beyond max default", dpDay(2200, 1, 1), time.Time{}, 2200, 2200},
		{"max below min default", time.Time{}, dpDay(1800, 1, 1), 1800, 1800},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := DatePickerCfg{MinDate: c.min, MaxDate: c.max}
			if gotMin, gotMax := datePickerRollerYears(&cfg); gotMin != c.wantMin || gotMax != c.wantMax {
				t.Errorf("roller years = (%d,%d), want (%d,%d)",
					gotMin, gotMax, c.wantMin, c.wantMax)
			}
		})
	}
}

// An adjacent-month day past a bound is disabled: a click there would
// navigate to a month the arrows refuse and pick a disabled day.
func TestDatePickerAdjacentDayHonorsBounds(t *testing.T) {
	w := &Window{}
	// March 2026 starts on a Sunday, so a Sunday-first grid shows
	// trailing April days on the last rows.
	v := DatePicker(DatePickerCfg{ID: "dp-adjb",
		Dates:              []time.Time{dpDay(2026, 3, 10)},
		ShowAdjacentMonths: true,
		MaxDate:            dpDay(2026, 3, 31)})
	l := generateViewLayout(v, w)
	next := findShapeByID(&l, ScopeIDN(ScopeID("dp-adjb", "day", "next"), "", 1))
	if next == nil {
		t.Fatal("adjacent April 1 cell not found")
	}
	if !next.Shape.Disabled {
		t.Error("adjacent day past MaxDate must be disabled")
	}
	// Control: the same adjacent cell with a wider bound stays enabled,
	// so the assertion above cannot pass by disabling every adjacent
	// cell.
	wOk := &Window{}
	vOk := DatePicker(DatePickerCfg{ID: "dp-adjb-ok",
		Dates:              []time.Time{dpDay(2026, 3, 10)},
		ShowAdjacentMonths: true,
		MaxDate:            dpDay(2026, 4, 30)})
	lOk := generateViewLayout(vOk, wOk)
	nextOk := findShapeByID(&lOk, ScopeIDN(ScopeID("dp-adjb-ok", "day", "next"), "", 1))
	if nextOk == nil {
		t.Fatal("adjacent April 1 cell not found in the control")
	}
	if nextOk.Shape.Disabled {
		t.Error("adjacent day inside MaxDate must stay enabled")
	}
}

// Typed text that names a disabled day is refused, as the calendar
// refuses the click.
func TestInputDateRejectsTypedDisabledDate(t *testing.T) {
	cases := []struct {
		name string
		cfg  InputDateCfg
		text string
		want bool
	}{
		{"before min", InputDateCfg{MinDate: dpDay(2025, 1, 1)}, "07042024", false},
		{"after max", InputDateCfg{MaxDate: dpDay(2024, 7, 3)}, "07042024", false},
		{"predicate", InputDateCfg{DateDisabled: func(d time.Time) bool {
			return d.Month() == time.July && d.Day() == 4
		}}, "07042024", false},
		// The typed path parses to UTC; the predicate must still get
		// local midnight, as the grid gives it.
		{"predicate gets local midnight", InputDateCfg{
			DateDisabled: func(d time.Time) bool { return !isLocalDayStart(d) },
		}, "07042024", true},
		{"in range", InputDateCfg{MinDate: dpDay(2024, 1, 1),
			MaxDate: dpDay(2024, 12, 31)}, "07042024", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []time.Time
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(func(_ *Window) View {
				cfg := c.cfg
				cfg.ID = "in"
				cfg.DateFormat = "MM/DD/YYYY"
				cfg.OnSelect = func(d []time.Time, _ EventCtx) { got = d }
				return Column(ContainerCfg{Sizing: FillFill,
					Content: []View{InputDate(cfg)}})
			})
			input := ScopeID("in", "input")
			if err := w.TestType(input, c.text); err != nil {
				t.Fatalf("TestType: %v", err)
			}
			if err := w.TestKey(input, KeyEnter, ModNone); err != nil {
				t.Fatalf("TestKey: %v", err)
			}
			if accepted := len(got) == 1; accepted != c.want {
				t.Errorf("accepted = %v (%v), want %v", accepted, got, c.want)
			}
		})
	}
}

// The calendar InputDate opens gets the bounds and the predicate.
func TestInputDateCalendarGetsBounds(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	view := func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "in",
				Date:         dpDay(2026, 3, 15),
				MinDate:      dpDay(2026, 3, 10),
				DateDisabled: func(d time.Time) bool { return d.Day() == 20 },
			}),
		}})
	}
	w.TestRender(view)
	openInputDate(t, w, "in")
	// nil re-renders in place: SetView would clear the open state.
	l := w.TestRender(nil)
	picker := ScopeID("in", "picker")
	for day, want := range map[int]bool{9: true, 10: false, 20: true} {
		cell, ok := l.FindByID(ScopeIDN(picker, "day", day))
		if !ok {
			t.Fatalf("day %d cell not found", day)
		}
		if cell.Shape.Disabled != want {
			t.Errorf("day %d disabled = %v, want %v", day, cell.Shape.Disabled, want)
		}
	}
}

// inZone runs the named test in a child process whose TZ is zone, and
// reports whether the caller is that child. Writing time.Local in this
// process would race with goroutines of earlier tests that call
// time.Now, which reads it; the child loads the zone at start instead.
// probe is a day whose local midnight the zone is known to skip: a
// child without the zone's tzdata sees midnight intact and skips.
func inZone(t *testing.T, zone string, probe time.Time) bool {
	t.Helper()
	if os.Getenv("GOGUI_TEST_ZONE") == zone {
		y, m, d := probe.Date()
		if time.Date(y, m, d, 0, 0, 0, 0, time.Local).Day() == d { //nolint:gosmopolitan // probing the zone
			t.Skipf("TZ=%s does not skip midnight on %s here", zone,
				probe.Format(time.DateOnly))
		}
		return true
	}
	// A browser or phone build cannot start a process, so the zone
	// tests run on the desktop legs only.
	switch runtime.GOOS {
	case "js", "wasip1", "ios", "android":
		t.Skipf("no child processes on %s", runtime.GOOS)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v") //nolint:gosec // re-runs this test binary
	cmd.Env = append(os.Environ(), "TZ="+zone, "GOGUI_TEST_ZONE="+zone)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("TZ=%s child failed: %v\n%s", zone, err, out)
	}
	if strings.Contains(string(out), "--- SKIP") {
		t.Skipf("TZ=%s child skipped:\n%s", zone, out)
	}
	return false
}

// In America/Santiago the clocks jump from 00:00 to 01:00 on
// 8 September 2024, so local midnight does not exist that day and
// time.Date answers 23:00 on the 7th. The picker must keep the day.
func TestDatePickerSkippedMidnightKeepsDay(t *testing.T) {
	if !inZone(t, "America/Santiago", time.Date(2024, 9, 8, 0, 0, 0, 0, time.UTC)) {
		return
	}
	if d := datePickerCivilDay(2024, time.September, 8); d.Day() != 8 {
		t.Fatalf("civil day = %v, want the 8th", d)
	}
	if d := datePickerLocalDay(time.Date(2024, 9, 8, 0, 0, 0, 0, time.UTC)); d.Day() != 8 {
		t.Errorf("local day of typed 8 Sept = %v, want the 8th", d)
	}

	w := &Window{}
	cfg := DatePickerCfg{ID: "dp-dst"}
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	sm.Set("dp-dst", datePickerState{ViewMonth: 9, ViewYear: 2024, FocusDay: 7})
	for _, want := range []int{8, 9} {
		datePickerOnKeyDown(&cfg, &Event{KeyCode: KeyRight}, w)
		if s, _ := sm.Get("dp-dst"); s.FocusDay != want {
			t.Fatalf("Right = day %d, want %d", s.FocusDay, want)
		}
	}

	// The clamp lands on MinDate itself, not the day before it.
	bounded := DatePickerCfg{MinDate: time.Date(2024, 9, 8, 12, 0, 0, 0, time.Local)} //nolint:gosmopolitan // the child sets the zone
	s := datePickerClampState(&bounded,
		datePickerState{ViewMonth: 9, ViewYear: 2024, FocusDay: 1})
	if s.FocusDay != 8 {
		t.Errorf("clamped FocusDay = %d, want 8", s.FocusDay)
	}
	// And the inclusive bound accepts the typed day.
	in := InputDateCfg{MinDate: bounded.MinDate}
	if inputDateIsDisabled(time.Date(2024, 9, 8, 0, 0, 0, 0, time.UTC), &in) {
		t.Error("typed 8 Sept refused by an inclusive 8 Sept MinDate")
	}
}

// In America/Havana midnight does not exist on 8 March 2026: the
// predicate gets that day at 01:00, its first hour, and every other day
// at midnight.
func TestDatePickerPredicateGetsDayStartHavana(t *testing.T) {
	if !inZone(t, "America/Havana", time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)) {
		return
	}
	var bad []time.Time
	got8 := false
	_ = generateViewLayout(DatePicker(DatePickerCfg{ID: "dp-hav",
		Dates: []time.Time{datePickerCivilDay(2026, time.March, 10)},
		DateDisabled: func(d time.Time) bool {
			if !isLocalDayStart(d) {
				bad = append(bad, d)
			}
			if d.Month() == time.March && d.Day() == 8 {
				got8 = d.Hour() == 1
			}
			return false
		},
	}), &Window{})
	if len(bad) > 0 {
		t.Errorf("predicate got days off their start: %v", bad)
	}
	if !got8 {
		t.Error("8 March did not reach the predicate at 01:00")
	}
}

// Pacific/Apia skipped 30 December 2011 whole: the clocks went from the
// 29th straight to the 31st. The arrow keys step over the missing day
// in the direction of travel, and its grid cell is disabled.
func TestDatePickerMissingDayIsSkipped(t *testing.T) {
	if !inZone(t, "Pacific/Apia", time.Date(2011, 12, 30, 0, 0, 0, 0, time.UTC)) {
		return
	}
	w := &Window{}
	cfg := DatePickerCfg{ID: "dp-apia"}
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	sm.Set("dp-apia", datePickerState{ViewMonth: 12, ViewYear: 2011, FocusDay: 29})
	key := func(k KeyCode) int {
		t.Helper()
		datePickerOnKeyDown(&cfg, &Event{KeyCode: k}, w)
		s, _ := sm.Get("dp-apia")
		return s.FocusDay
	}
	if got := key(KeyRight); got != 31 {
		t.Errorf("Right from the 29th = %d, want 31", got)
	}
	if got := key(KeyLeft); got != 29 {
		t.Errorf("Left from the 31st = %d, want 29", got)
	}

	// Focus can still sit on the 30th (a month change keeps FocusDay):
	// Enter must not pick the 31st it would build as.
	picks := 0
	pickCfg := DatePickerCfg{ID: "dp-apia",
		OnSelect: func([]time.Time, EventCtx) { picks++ }}
	sm.Set("dp-apia", datePickerState{ViewMonth: 12, ViewYear: 2011, FocusDay: 30})
	datePickerOnKeyDown(&pickCfg, &Event{KeyCode: KeyEnter}, w)
	if picks != 0 {
		t.Error("Enter on the missing 30th picked a day")
	}

	// Typed text naming the missing 30th is refused: the rules would
	// check the 31st it builds as, while OnSelect would get the 30th.
	if !inputDateIsDisabled(time.Date(2011, 12, 30, 0, 0, 0, 0, time.UTC), &InputDateCfg{}) {
		t.Error("typed missing 30th accepted")
	}
	// A MaxDate on the missing 30th bounds at the 29th, not the 31st.
	maxCfg := DatePickerCfg{ID: "dp-apia",
		MaxDate: time.Date(2011, 12, 30, 0, 0, 0, 0, time.UTC)}
	if d := datePickerClampDay(&maxCfg, datePickerCivilDay(2011, time.December, 31)); d.Day() != 29 {
		t.Errorf("clamp to a missing MaxDate = %v, want the 29th", d)
	}
	sm.Set("dp-apia", datePickerState{ViewMonth: 12, ViewYear: 2011, FocusDay: 29})
	datePickerOnKeyDown(&maxCfg, &Event{KeyCode: KeyRight}, w)
	if s, _ := sm.Get("dp-apia"); s.FocusDay != 29 {
		t.Errorf("Right past a missing MaxDate = %d, want 29", s.FocusDay)
	}

	// The 31st is selected: the missing 30th, which builds as the
	// 31st, must not draw the selected fill too.
	gcfg := DatePickerCfg{ID: "dp-apia-grid",
		Dates: []time.Time{datePickerCivilDay(2011, time.December, 31)}}
	applyDatePickerDefaults(&gcfg)
	l := generateViewLayout(DatePicker(gcfg), w)
	cell := findShapeByID(&l, ScopeIDN("dp-apia-grid", "day", 30))
	sel := findShapeByID(&l, ScopeIDN("dp-apia-grid", "day", 31))
	if cell == nil || sel == nil {
		t.Fatal("day 30/31 cells not found")
	}
	if !cell.Shape.Disabled {
		t.Error("the missing 30th must be disabled")
	}
	if !sel.Shape.Color.Eq(gcfg.ColorSelect) {
		t.Fatalf("31st fill = %v, want the selected %v", sel.Shape.Color, gcfg.ColorSelect)
	}
	if cell.Shape.Color.Eq(gcfg.ColorSelect) {
		t.Error("the missing 30th repeats the 31st's selected fill")
	}
}
