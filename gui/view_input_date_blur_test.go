package gui

import (
	"testing"
	"time"
)

// inputDateBlurView is the form from issue #1212: an input above a
// "from" and a "to" date field side by side. The input sits above the
// row so the calendar, which floats below its field, cannot cover the
// point TestClick presses.
func inputDateBlurView(w *Window) View {
	return Column(ContainerCfg{
		Sizing: FillFill,
		Content: []View{
			Input(InputCfg{ID: "name"}),
			Row(ContainerCfg{
				Sizing: FillFit,
				Content: []View{
					InputDate(InputDateCfg{ID: "from"}),
					InputDate(InputDateCfg{ID: "to"}),
				},
			}),
		},
	})
}

// openInputDate opens the calendar of the date field id through its
// calendar button and checks that it stays open once the frame
// settles: the button takes focus, which sits inside the field.
func openInputDate(t *testing.T, w *Window, id string) {
	t.Helper()
	if err := w.TestClick(ScopeID(id, "calendar")); err != nil {
		t.Fatalf("TestClick(%s calendar): %v", id, err)
	}
	if !StateReadOr(w, nsInputDate, id, false) {
		t.Fatalf("calendar of %s closed right after it opened (focus %q)",
			id, w.FocusID())
	}
}

// Opening the second date field's calendar closes the first, rather
// than leaving both open on top of each other (issue #1212).
func TestInputDateClosesWhenOtherFieldOpens(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	openInputDate(t, w, "to")

	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("first calendar still open after the second opened")
	}
	ly := w.TestRender(nil)
	if _, ok := ly.findByID(ScopeID("from", "picker")); ok {
		t.Error("first calendar still in the layout")
	}
	if _, ok := ly.findByID(ScopeID("to", "picker")); !ok {
		t.Error("second calendar not in the layout")
	}
}

// A press on another focusable widget moves focus off the date field;
// the calendar closes with it (issue #1212).
func TestInputDateClosesWhenFocusMoves(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	if err := w.TestClick("name"); err != nil {
		t.Fatalf("TestClick(name): %v", err)
	}
	if !w.IsFocus("name") {
		t.Fatalf("focus = %q, want name", w.FocusID())
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("calendar still open after focus moved to the input")
	}
}

// A press on empty window space clears focus, which closes the
// calendar too: the click-outside backdrop covers only the field
// (issue #1212).
func TestInputDateClosesOnEmptySpacePress(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	down := Event{
		Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: testWindowSize - 2, MouseY: testWindowSize - 2,
	}
	w.EventFn(&down)
	w.settle()
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Errorf("calendar still open after an empty-space press (focus %q)",
			w.FocusID())
	}
}

// Focus that moves inside the field must not count as leaving it: the
// text field, and the picker's own buttons, are scoped by the field's
// ID (issue #1212).
func TestInputDateFocusInsideKeepsOpen(t *testing.T) {
	for _, target := range []string{
		ScopeID("from", "input"),
		ScopeID("from", "picker", "next"),
		ScopeID("from", "picker", "month"),
	} {
		t.Run(target, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(inputDateBlurView)

			openInputDate(t, w, "from")
			if err := w.TestClick(target); err != nil {
				t.Fatalf("TestClick(%s): %v", target, err)
			}
			if !StateReadOr(w, nsInputDate, "from", false) {
				t.Errorf("calendar closed after a press on %s (focus %q)",
					target, w.FocusID())
			}
		})
	}
}

// A FocusDisabled date field never holds focus, so the blur dismiss
// skips it, or its calendar would close the frame after it opened.
func TestInputDateFocusDisabledKeepsOpen(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "due", FocusDisabled: true}),
		}})
	})
	openInputDate(t, w, "due")
	w.TestRender(nil)
	if !StateReadOr(w, nsInputDate, "due", false) {
		t.Error("FocusDisabled calendar closed without a press")
	}
}

// An accessibility press (VoiceOver, Narrator, AT-SPI) runs the
// calendar button's OnClick without the mouse press walk, so nothing
// else moves focus into the field. The open must take focus itself, or
// the blur dismiss closes the calendar the next frame (#1212).
func TestInputDateA11yPressOpensWithFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)
	w.SetFocus("name")
	ly := w.TestRender(nil)

	btnID := ScopeID("from", "calendar")
	btn, ok := ly.findByID(btnID)
	if !ok {
		t.Fatal("calendar button not in the layout")
	}
	w.a11y.nodes = w.a11y.nodes[:0]
	var live []liveNode
	a11yCollect(&w.layout, -1, &w.a11y.nodes, "", &live)
	idx := -1
	for i, n := range w.a11y.nodes {
		if n.Role == AccessRoleButton &&
			n.X == btn.Shape.X && n.Y == btn.Shape.Y {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no button node for the calendar button")
	}
	a11yActionCallback(w, A11yActionPress, idx)
	w.TestRender(nil)
	w.TestRender(nil)

	// An accessibility press counts as keyboard: focus goes to the
	// day grid (#1470).
	if want := ScopeID("from", "picker"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
	if !StateReadOr(w, nsInputDate, "from", false) {
		t.Error("calendar closed after an accessibility press opened it")
	}
}

// inputDateDueView adds a FocusDisabled "due" field beside "to", the
// form from the manual test of #1212.
func inputDateDueView(w *Window) View {
	return Column(ContainerCfg{
		Sizing: FillFill,
		Content: []View{
			Input(InputCfg{ID: "name"}),
			Row(ContainerCfg{
				Sizing: FillFit,
				Content: []View{
					InputDate(InputDateCfg{ID: "to"}),
					InputDate(InputDateCfg{ID: "due", FocusDisabled: true}),
				},
			}),
		},
	})
}

// A FocusDisabled field opens without taking focus, so the blur
// dismiss alone cannot close the calendar it opens over. Opening one
// calendar closes every other, either way round (#1212).
func TestInputDateOneCalendarOpen(t *testing.T) {
	for _, tc := range []struct{ first, second string }{
		{"to", "due"},
		{"due", "to"},
	} {
		t.Run(tc.first+" then "+tc.second, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(inputDateDueView)

			openInputDate(t, w, tc.first)
			openInputDate(t, w, tc.second)
			if StateReadOr(w, nsInputDate, tc.first, false) {
				t.Errorf("%s calendar still open after %s opened",
					tc.first, tc.second)
			}
		})
	}
}

// A FocusDisabled field skips the blur dismiss, so an empty-space
// press closes its calendar through the unhandled-press cleanup, as
// for a FocusDisabled Select (#1212).
func TestInputDateFocusDisabledClosesOnEmptySpacePress(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateDueView)

	openInputDate(t, w, "due")
	down := Event{
		Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: testWindowSize - 2, MouseY: testWindowSize - 2,
	}
	w.EventFn(&down)
	w.settle()
	if StateReadOr(w, nsInputDate, "due", false) {
		t.Error("calendar still open after an empty-space press")
	}
}

// Window unfocus closes an open calendar, as it does a Select or
// Combobox list (#1212).
func TestInputDateClosesOnWindowBlur(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	dismissFieldPopups(w)
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("dismissFieldPopups left the calendar open")
	}
}

// A window blur with focus inside the picker closes the calendar and
// puts focus back on the field. Left on the picker, focus would sit
// on a shape that leaves the tree, and the window's focus repair would
// move it to the first tab stop (the input above) (#1212).
func TestInputDateWindowBlurFromPickerFocusesField(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	if err := w.TestClick(ScopeID("from", "picker", "next")); err != nil {
		t.Fatalf("TestClick(next): %v", err)
	}
	if !targetWithin(w.FocusID(), ScopeID("from", "picker")) {
		t.Fatalf("focus = %q, want inside the picker", w.FocusID())
	}
	blur := Event{Type: EventUnfocused}
	w.EventFn(&blur)
	w.settle()
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("window blur left the calendar open")
	}
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// Escape closes the calendar wherever focus sits inside the field.
// Only the text field had an Escape handler, and a click on the
// calendar button or in the picker leaves focus elsewhere (#1212).
// Focus goes back to the text field, not to a picker part that is
// gone.
func TestInputDateEscapeCloses(t *testing.T) {
	for _, target := range []string{
		ScopeID("from", "calendar"),
		ScopeID("from", "picker"),
		ScopeID("from", "picker", "next"),
	} {
		t.Run(target, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(inputDateBlurView)

			openInputDate(t, w, "from")
			if err := w.TestKey(target, KeyEscape, ModNone); err != nil {
				t.Fatalf("TestKey(%s): %v", target, err)
			}
			if StateReadOr(w, nsInputDate, "from", false) {
				t.Errorf("Escape on %s left the calendar open", target)
			}
			if want := ScopeID("from", "input"); !w.IsFocus(want) {
				t.Errorf("focus = %q, want %s", w.FocusID(), want)
			}
		})
	}
}

// Escape from the text field closes the calendar and leaves focus in
// the field, through the field's own handler.
func TestInputDateEscapeFromInput(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	input := ScopeID("from", "input")
	if err := w.TestKey(input, KeyEscape, ModNone); err != nil {
		t.Fatalf("TestKey(input): %v", err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("Escape in the text field left the calendar open")
	}
	if !w.IsFocus(input) {
		t.Errorf("focus = %q, want %s", w.FocusID(), input)
	}
}

// With the month/year roller up, the first Escape closes only the
// roller; the next one closes the calendar.
func TestInputDateEscapeClosesRollerFirst(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	picker := ScopeID("from", "picker")
	if err := w.TestClick(ScopeID(picker, "month")); err != nil {
		t.Fatalf("TestClick(month): %v", err)
	}
	s, _ := StateMap[string, datePickerState](
		w, nsDatePicker, capModerate).Get(picker)
	if !s.ShowYearMonthPicker {
		t.Fatal("month click did not open the roller")
	}
	if err := w.TestKey(picker, KeyEscape, ModNone); err != nil {
		t.Fatalf("TestKey(picker): %v", err)
	}
	s, _ = StateMap[string, datePickerState](
		w, nsDatePicker, capModerate).Get(picker)
	if s.ShowYearMonthPicker {
		t.Error("first Escape left the roller up")
	}
	if !StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("first Escape closed the calendar, want only the roller")
	}
	if err := w.TestKey(picker, KeyEscape, ModNone); err != nil {
		t.Fatalf("TestKey(picker): %v", err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("second Escape left the calendar open")
	}
}

// A FocusDisabled field opts out of focus as a whole, its calendar
// included. Presses in the calendar, the arrow and a day, leave focus
// with the input that held it: a picker that took focus would hold it
// inside a field that skips the blur dismiss, and the calendar would
// stay open once focus left it (#1212).
func TestInputDateFocusDisabledCalendarKeepsFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateDueView)
	w.SetFocus("name")
	w.TestRender(nil)

	openInputDate(t, w, "due")
	next := ScopeID("due", "picker", "next")
	if err := w.TestClick(next); err != nil {
		t.Fatalf("TestClick(%s): %v", next, err)
	}
	if !w.IsFocus("name") {
		t.Errorf("after the arrow: focus = %q, want name", w.FocusID())
	}
	if !StateReadOr(w, nsInputDate, "due", false) {
		t.Fatal("arrow press closed the calendar")
	}
	day := ScopeIDN(ScopeID("due", "picker"), "day", 15)
	if err := w.TestClick(day); err != nil {
		t.Fatalf("TestClick(%s): %v", day, err)
	}
	if StateReadOr(w, nsInputDate, "due", false) {
		t.Error("pick left the calendar open")
	}
	if !w.IsFocus("name") {
		t.Errorf("after the pick: focus = %q, want name", w.FocusID())
	}
	if got := w.TestFindings(DebugUnknownFocus); len(got) != 0 {
		t.Errorf("findings: %v", got)
	}
}

// A pointer pick closes the calendar and the picked day with it. Focus
// must not fall to the window's first tab stop (the input above), as
// the focus repair for a vanished shape does; it is cleared (#1212).
func TestInputDatePointerPickClearsFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	day := ScopeIDN(ScopeID("from", "picker"), "day", 15)
	if err := w.TestClick(day); err != nil {
		t.Fatalf("TestClick(%s): %v", day, err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("pick left the calendar open")
	}
	if got := w.FocusID(); got != "" {
		t.Errorf("focus = %q, want none", got)
	}
}

// A keyboard pick (Enter on the picker grid) returns focus to the
// text field, so a keyboard user keeps their place.
func TestInputDateKeyboardPickFocusesField(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	picker := ScopeID("from", "picker")
	if err := w.TestKey(picker, KeyEnter, ModNone); err != nil {
		t.Fatalf("TestKey(%s): %v", picker, err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("Enter left the calendar open")
	}
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// Space on a day button picks through the button's click, which fires
// on key up. That is a keyboard pick too: focus returns to the text
// field.
func TestInputDateSpacePickFocusesField(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	day := ScopeIDN(ScopeID("from", "picker"), "day", 15)
	if err := w.TestKey(day, KeySpace, ModNone); err != nil {
		t.Fatalf("TestKey(%s): %v", day, err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("Space left the calendar open")
	}
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// A closed calendar leaves no entry behind, so fixupPopupMaps, which
// runs every layout frame, skips its key walk once nothing is open.
func TestInputDateCloseLeavesNoEntry(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	inputDateClose("from", w)
	if n := StateMap[string, bool](w, nsInputDate, capModerate).Len(); n != 0 {
		t.Errorf("open-state entries after close = %d, want 0", n)
	}
}

// A calendar closed from outside while its month and year roller is up
// reopens on the day grid: closing the calendar closes the roller with
// it (#1212).
func TestInputDateReopensWithoutRoller(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	picker := ScopeID("from", "picker")
	if err := w.TestClick(ScopeID(picker, "month")); err != nil {
		t.Fatalf("TestClick(month): %v", err)
	}
	if err := w.TestClick("name"); err != nil {
		t.Fatalf("TestClick(name): %v", err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("calendar still open after focus moved")
	}

	openInputDate(t, w, "from")
	s, _ := StateMap[string, datePickerState](
		w, nsDatePicker, capModerate).Get(picker)
	if s.ShowYearMonthPicker {
		t.Error("calendar reopened with the roller up")
	}
	if _, ok := w.TestRender(nil).findByID(ScopeIDN(picker, "day", 15)); !ok {
		t.Error("reopened calendar shows no day grid")
	}
}

// Opening a FocusDisabled field's calendar closes the other one, but
// its button takes no focus. Focus inside the closing calendar's
// picker goes back to that field rather than to the window's
// first tab stop (#1212).
func TestInputDateFocusDisabledOpenSettlesFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateDueView)

	openInputDate(t, w, "to")
	if err := w.TestClick(ScopeID("to", "picker", "next")); err != nil {
		t.Fatalf("TestClick(next): %v", err)
	}
	if !targetWithin(w.FocusID(), ScopeID("to", "picker")) {
		t.Fatalf("focus = %q, want inside the picker", w.FocusID())
	}
	openInputDate(t, w, "due")
	if StateReadOr(w, nsInputDate, "to", false) {
		t.Error("to calendar still open after due opened")
	}
	if want := ScopeID("to", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// A press on an Input beside a FocusDisabled field closes its calendar.
// Focus never sat in the field, so the blur dismiss skips it, and the
// Input handles the press, so the unhandled-press cleanup does not run
// either (#1212).
func TestInputDateFocusDisabledClosesOnInputPress(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateDueView)

	openInputDate(t, w, "due")
	if err := w.TestClick("name"); err != nil {
		t.Fatalf("TestClick(name): %v", err)
	}
	if StateReadOr(w, nsInputDate, "due", false) {
		t.Error("calendar still open after a press on the input")
	}
	if !w.IsFocus("name") {
		t.Errorf("focus = %q, want name", w.FocusID())
	}
}

// inputDateToolView adds a FocusDisabled button, which handles a press
// without taking focus, beside a focusable date field.
func inputDateToolView(w *Window) View {
	return Column(ContainerCfg{
		Sizing: FillFill,
		Content: []View{
			Button(ButtonCfg{
				ID:            "tool",
				Label:         "Tool",
				FocusDisabled: true,
				OnClick:       func(ctx EventCtx) { ctx.Consume() },
			}),
			InputDate(InputDateCfg{ID: "from"}),
		},
	})
}

// A press on a FocusDisabled button leaves focus inside the date
// field, yet lands outside it: the calendar closes. Focus on the
// closing picker goes back to the text field, not to the
// window's first tab stop (#1212).
func TestInputDateClosesOnFocusDisabledButtonPress(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateToolView)

	openInputDate(t, w, "from")
	if err := w.TestClick(ScopeID("from", "picker", "next")); err != nil {
		t.Fatalf("TestClick(next): %v", err)
	}
	if err := w.TestClick("tool"); err != nil {
		t.Fatalf("TestClick(tool): %v", err)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("calendar still open after a press outside the field")
	}
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// With the roller up, focus can sit on its done button, which has no
// Escape of its own. The first Escape closes only the roller, and
// focus goes to the picker rather than stay on the done button, which
// leaves with the roller (#1212).
func TestInputDateEscapeOnDoneClosesRollerFirst(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)

	openInputDate(t, w, "from")
	picker := ScopeID("from", "picker")
	if err := w.TestClick(ScopeID(picker, "month")); err != nil {
		t.Fatalf("TestClick(month): %v", err)
	}
	done := ScopeID(picker, "done")
	if err := w.TestKey(done, KeyEscape, ModNone); err != nil {
		t.Fatalf("TestKey(%s): %v", done, err)
	}
	s, _ := StateMap[string, datePickerState](
		w, nsDatePicker, capModerate).Get(picker)
	if s.ShowYearMonthPicker {
		t.Error("Escape on done left the roller up")
	}
	if !StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("first Escape closed the calendar, want only the roller")
	}
	if !w.IsFocus(picker) {
		t.Errorf("focus = %q, want %s", w.FocusID(), picker)
	}
}

// A touch that starts outside the field on a scrollable and turns into
// a scroll never sends a press: the scrollable holds it, then drops it.
// The calendar closes at touch-down all the same (#1212).
func TestInputDateClosesOnTouchPanOutside(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	rows := make([]View, 40)
	for i := range rows {
		rows[i] = Button(ButtonCfg{
			ID: ScopeIDN("row", "", i), Label: "row", Sizing: FillFit,
		})
	}
	w.TestRender(func(_ *Window) View {
		return Row(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Column(ContainerCfg{
					ID: "list", Scrollable: true,
					Sizing: FixedFixed, Width: 200, Height: 300,
					Content: rows,
				}),
				Rectangle(RectangleCfg{Sizing: FixedFit, Width: 300}),
				InputDate(InputDateCfg{ID: "from", Width: 200}),
			},
		})
	})
	openInputDate(t, w, "from")

	ly, ok := w.layout.FindByID("list")
	if !ok {
		t.Fatal("no list in the layout")
	}
	x := ly.Shape.X + ly.Shape.Width/2
	y := ly.Shape.Y + ly.Shape.Height/2
	touchAt(w, EventTouchesBegan, 0, x, y)
	for i, dy := range []float32{-12, -30, -60} {
		touchAt(w, EventTouchesMoved, int64(i+1)*16_000_000, x, y+dy)
	}
	touchAt(w, EventTouchesEnded, 300_000_000, x, y-60)
	if v, _ := w.scrollY().Get("list"); v >= 0 {
		t.Fatalf("list offset = %v, want it scrolled", v)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("calendar still open after a touch scroll outside the field")
	}
}

// A keyboard open of the calendar button puts focus on the day grid,
// where the arrow keys work (#1470).
func TestInputDateKeyboardOpenFocusesGrid(t *testing.T) {
	for _, key := range []KeyCode{KeyEnter, KeySpace} {
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(inputDateBlurView)
		btn := ScopeID("from", "calendar")
		w.SetFocus(btn)
		w.TestRender(nil)
		if err := w.TestKey(btn, key, ModNone); err != nil {
			t.Fatalf("TestKey(%s): %v", btn, err)
		}
		w.TestRender(nil)
		if !StateReadOr(w, nsInputDate, "from", false) {
			t.Fatalf("key %v: calendar not open", key)
		}
		if want := ScopeID("from", "picker"); !w.IsFocus(want) {
			t.Errorf("key %v: focus = %q, want %s", key, w.FocusID(), want)
		}
	}
}

// Down and Alt+Down in the text field open the calendar (#1470).
func TestInputDateDownOpensFromField(t *testing.T) {
	for _, mod := range []Modifier{ModNone, ModAlt} {
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(inputDateBlurView)
		input := ScopeID("from", "input")
		w.SetFocus(input)
		w.TestRender(nil)
		if err := w.TestKey(input, KeyDown, mod); err != nil {
			t.Fatalf("TestKey(%s): %v", input, err)
		}
		w.TestRender(nil)
		if !StateReadOr(w, nsInputDate, "from", false) {
			t.Fatalf("mod %v: calendar not open", mod)
		}
		if want := ScopeID("from", "picker"); !w.IsFocus(want) {
			t.Errorf("mod %v: focus = %q, want %s", mod, w.FocusID(), want)
		}
	}
}

// A read-only field has no calendar to open. It still takes focus, so
// the key reaches its handler. A disabled or FocusDisabled field takes
// no focus, so no key can reach it and there is nothing to test.
func TestInputDateDownIgnoredWhenReadOnly(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "d", ReadOnly: true}),
		}})
	})
	if err := w.TestKey(ScopeID("d", "input"), KeyDown, ModNone); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	if StateReadOr(w, nsInputDate, "d", false) {
		t.Error("read-only field opened its calendar")
	}
}

// A mouse open puts focus in the text field, where typing goes, not on
// the icon Tab skips (#1470).
func TestInputDateMouseOpenFocusesField(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)
	openInputDate(t, w, "from")
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// Down with any other modifier leaves a closed calendar closed.
func TestInputDateDownIgnoredWithOtherModifiers(t *testing.T) {
	for _, mod := range []Modifier{ModCtrl, ModShift, ModSuper, ModAltShift, ModCtrlAlt} {
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(inputDateBlurView)
		input := ScopeID("from", "input")
		w.SetFocus(input)
		w.TestRender(nil)
		if err := w.TestKey(input, KeyDown, mod); err != nil {
			t.Fatalf("mod %v: TestKey: %v", mod, err)
		}
		w.TestRender(nil)
		if StateReadOr(w, nsInputDate, "from", false) {
			t.Errorf("mod %v: opened the calendar", mod)
		}
	}
}

// Down with the calendar already open and focus in the field goes to
// the day grid instead of doing nothing (#1470).
func TestInputDateDownWhenOpenGoesToGrid(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)
	openInputDate(t, w, "from")
	input := ScopeID("from", "input")
	if !w.IsFocus(input) {
		t.Fatalf("focus = %q, want %s", w.FocusID(), input)
	}
	if err := w.TestKey(input, KeyDown, ModNone); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	w.TestRender(nil)
	if !StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("Down closed an open calendar")
	}
	if want := ScopeID("from", "picker"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// A first open with no picker state yet shows the field's date, not
// just today (#1470).
func TestInputDateFirstOpenShowsFieldDate(t *testing.T) {
	date := time.Date(2024, 7, 4, 0, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	var got []time.Time
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateSelectView(&date, &got))
	openInputDate(t, w, "from")
	picker := ScopeID("from", "picker")
	s, _ := StateMap[string, datePickerState](
		w, nsDatePicker, capModerate).Get(picker)
	if s.ViewYear != 2024 || s.ViewMonth != 7 || s.FocusDay != 4 {
		t.Errorf("view = %d-%d day %d, want 2024-7 day 4",
			s.ViewYear, s.ViewMonth, s.FocusDay)
	}
}

// inputDateSelectView is a field holding 2026-03-10 that records each
// pick into got.
func inputDateSelectView(date *time.Time, got *[]time.Time) func(*Window) View {
	return func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{
				ID:   "from",
				Date: *date,
				OnSelect: func(d []time.Time, _ EventCtx) {
					*got = append(*got, d...)
				},
			}),
		}})
	}
}

// Open, move and pick with the keyboard alone (#1470).
func TestInputDateKeyboardSelect(t *testing.T) {
	date := time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	var got []time.Time
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateSelectView(&date, &got))
	btn := ScopeID("from", "calendar")
	w.SetFocus(btn)
	w.TestRender(nil)
	// Each key goes to whatever holds focus, as real keys do.
	for _, key := range []KeyCode{
		KeyEnter, KeyRight, KeyRight, KeyDown, KeyEnter,
	} {
		focus := w.FocusID()
		if err := w.TestKey(focus, key, ModNone); err != nil {
			t.Fatalf("TestKey(%s, %v): %v", focus, key, err)
		}
		w.TestRender(nil)
	}
	if len(got) != 1 || got[0].Format(time.DateOnly) != "2026-03-19" {
		t.Errorf("selected = %v, want 2026-03-19", got)
	}
	if StateReadOr(w, nsInputDate, "from", false) {
		t.Error("pick left the calendar open")
	}
	if want := ScopeID("from", "input"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// Every open shows the month of the field's date, with the cursor on
// that day; an empty field shows today (#1470).
func TestInputDateOpenSyncsToFieldDate(t *testing.T) {
	var date time.Time
	var got []time.Time
	w := NewTestWindow(t, WindowCfg{})
	// Pinned, so a run across midnight cannot move "today" between the
	// open and the check.
	today := time.Date(2026, 5, 20, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&today)
	w.TestRender(inputDateSelectView(&date, &got))
	picker := ScopeID("from", "picker")

	check := func(want time.Time) {
		t.Helper()
		w.TestRender(nil)
		openInputDate(t, w, "from")
		s, _ := StateMap[string, datePickerState](
			w, nsDatePicker, capModerate).Get(picker)
		if s.ViewYear != want.Year() || s.ViewMonth != int(want.Month()) ||
			s.FocusDay != want.Day() {
			t.Errorf("view = %d-%d day %d, want %s", s.ViewYear,
				s.ViewMonth, s.FocusDay, want.Format(time.DateOnly))
		}
		// Navigate away, then close, so the next open has to sync.
		if err := w.TestClick(ScopeID(picker, "next")); err != nil {
			t.Fatalf("TestClick(next): %v", err)
		}
		inputDateClose("from", w)
	}
	check(today)
	date = time.Date(2024, 7, 4, 0, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	check(date)
	// Again with state left over from the dated opens: an emptied
	// field goes back to today.
	date = time.Time{}
	check(today)
}

// A calendar opened from the text field gives focus back to the field,
// on a pick or on Escape, not to the calendar button (#1470).
func TestInputDateFieldOpenReturnsFocusToField(t *testing.T) {
	for _, key := range []KeyCode{KeyEnter, KeyEscape} {
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(inputDateBlurView)
		input := ScopeID("from", "input")
		w.SetFocus(input)
		w.TestRender(nil)
		for _, k := range []KeyCode{KeyDown, key} {
			focus := w.FocusID()
			if err := w.TestKey(focus, k, ModNone); err != nil {
				t.Fatalf("TestKey(%s, %v): %v", focus, k, err)
			}
			w.TestRender(nil)
		}
		if StateReadOr(w, nsInputDate, "from", false) {
			t.Fatalf("key %v: calendar still open", key)
		}
		if !w.IsFocus(input) {
			t.Errorf("key %v: focus = %q, want %s", key, w.FocusID(), input)
		}
	}
}

// A single-date field is one tab stop: Down and Alt+Down in the field
// do the icon's job, so Tab does not stop on the icon (#1470).
func TestInputDateIconIsNotATabStop(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)
	w.SetFocus("name")
	w.TestRender(nil)
	for _, want := range []string{
		ScopeID("from", "input"), ScopeID("to", "input"), "name",
	} {
		got, err := w.TestTab(TabForward)
		if err != nil || got != want {
			t.Fatalf("Tab: focus = %q (err %v), want %s", got, err, want)
		}
	}
}

// A multi-date field shows plain text, so the icon is the only way in
// from the keyboard and stays a tab stop.
func TestInputDateMultiDateIconStaysATabStop(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Input(InputCfg{ID: "name"}),
			InputDate(InputDateCfg{ID: "d", SelectMultiple: true,
				Dates: []time.Time{
					time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local), //nolint:gosmopolitan // picker is local
					time.Date(2026, 3, 11, 0, 0, 0, 0, time.Local), //nolint:gosmopolitan // picker is local
				}}),
		}})
	})
	w.SetFocus("name")
	w.TestRender(nil)
	want := ScopeID("d", "calendar")
	if got, err := w.TestTab(TabForward); err != nil || got != want {
		t.Errorf("Tab: focus = %q (err %v), want %s", got, err, want)
	}
}

// A touch tap on the icon must not focus the text field: that raises
// the soft keyboard over the calendar. Focus goes to the day grid.
func TestInputDateTouchOpenFocusesGrid(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(inputDateBlurView)
	btn, ok := w.layout.findByID(ScopeID("from", "calendar"))
	if !ok {
		t.Fatal("no calendar button in the layout")
	}
	x := btn.Shape.X + btn.Shape.Width/2
	y := btn.Shape.Y + btn.Shape.Height/2
	touchAt(w, EventTouchesBegan, 0, x, y)
	touchAt(w, EventTouchesEnded, 50_000_000, x, y)
	w.settle()
	if !StateReadOr(w, nsInputDate, "from", false) {
		t.Fatal("tap did not open the calendar")
	}
	if want := ScopeID("from", "picker"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// A second pick on a multi-select field turns the text field into
// plain text, so focus goes to the icon, which stays (#1470).
func TestInputDateSecondPickKeepsFocusInField(t *testing.T) {
	dates := []time.Time{
		time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local), //nolint:gosmopolitan // picker is local
	}
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Input(InputCfg{ID: "name"}),
			InputDate(InputDateCfg{ID: "d", SelectMultiple: true,
				Dates:    dates,
				OnSelect: func(d []time.Time, _ EventCtx) { dates = d },
			}),
		}})
	})
	input := ScopeID("d", "input")
	w.SetFocus(input)
	w.TestRender(nil)
	for _, key := range []KeyCode{KeyDown, KeyRight, KeyEnter} {
		focus := w.FocusID()
		if err := w.TestKey(focus, key, ModNone); err != nil {
			t.Fatalf("TestKey(%s, %v): %v", focus, key, err)
		}
		w.TestRender(nil)
	}
	if len(dates) != 2 {
		t.Fatalf("dates = %v, want two", dates)
	}
	if want := ScopeID("d", "calendar"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// A date typed but not yet committed is the one the calendar opens on,
// so a pick does not overwrite it with an older one (#1470).
func TestInputDateOpensOnTypedDate(t *testing.T) {
	var date time.Time
	var got []time.Time
	w := NewTestWindow(t, WindowCfg{})
	today := time.Date(2026, 5, 20, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&today)
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "from", Date: date,
				OnSelect: func(d []time.Time, _ EventCtx) {
					got = append(got, d...)
					date = d[0]
				},
			}),
		}})
	})
	input := ScopeID("from", "input")
	if err := w.TestType(input, "07042024"); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	for _, key := range []KeyCode{KeyDown, KeyEnter} {
		focus := w.FocusID()
		if err := w.TestKey(focus, key, ModNone); err != nil {
			t.Fatalf("TestKey(%s, %v): %v", focus, key, err)
		}
		w.TestRender(nil)
	}
	if len(got) == 0 ||
		got[len(got)-1].Format(time.DateOnly) != "2024-07-04" {
		t.Errorf("selected = %v, want to end on 2024-07-04", got)
	}
}

// A touch tap that a DragScroll container replays is still a touch:
// focus goes to the day grid, not the text field.
func TestInputDateReplayedTouchOpenFocusesGrid(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 600, Height: 600})
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{
			ID: "list", Scrollable: true, DragScroll: true,
			Sizing: FixedFixed, Width: 400, Height: 300,
			Content: []View{
				InputDate(InputDateCfg{ID: "from"}),
				Rectangle(RectangleCfg{Sizing: FixedFixed,
					Width: 100, Height: 900}),
			},
		})
	})
	btn, ok := w.layout.findByID(ScopeID("list", "from", "calendar"))
	if !ok {
		t.Fatal("no calendar button in the layout")
	}
	x := btn.Shape.X + btn.Shape.Width/2
	y := btn.Shape.Y + btn.Shape.Height/2
	touchAt(w, EventTouchesBegan, 0, x, y)
	touchAt(w, EventTouchesEnded, 50_000_000, x, y)
	w.settle()
	id := ScopeID("list", "from")
	if !StateReadOr(w, nsInputDate, id, false) {
		t.Fatal("tap did not open the calendar")
	}
	if want := ScopeID(id, "picker"); !w.IsFocus(want) {
		t.Errorf("focus = %q, want %s", w.FocusID(), want)
	}
}

// Enter and Space on the day grid pick no date that the day buttons
// refuse.
func TestDatePickerKeyboardRefusesDisallowedDate(t *testing.T) {
	picks := 0
	w := NewTestWindow(t, WindowCfg{})
	today := time.Date(2026, 5, 20, 12, 0, 0, 0, time.Local) //nolint:gosmopolitan // picker is local
	w.setVirtualNow(&today)
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			DatePicker(DatePickerCfg{ID: "dp",
				AllowedYears: []int{2024},
				OnSelect:     func([]time.Time, EventCtx) { picks++ },
			}),
		}})
	})
	for _, key := range []KeyCode{KeyEnter, KeySpace} {
		if err := w.TestKey("dp", key, ModNone); err != nil {
			t.Fatalf("TestKey(%v): %v", key, err)
		}
	}
	if picks != 0 {
		t.Errorf("picks = %d, want 0", picks)
	}
}
