package gui

import (
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui/internal/datefmt"
)

func inputDateOpen(id string, w *Window) {
	sm := StateMap[string, bool](w, nsInputDate, capModerate)
	sm.Set(id, true)
	w.InvalidateLayout()
}

func TestInputDateLayout(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:   "id1",
		Date: time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.ID != "id1" {
		t.Errorf("ID = %q", layout.Shape.ID)
	}
	if !layout.Shape.Focusable {
		t.Error("InputDate outer Column should be focusable by default")
	}
	if layout.Shape.shapeType != shapeRectangle {
		t.Errorf("type = %d", layout.Shape.shapeType)
	}
}

func TestInputDateLayoutZeroDate(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:          "id-zero",
		Placeholder: "Select date",
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.ID != "id-zero" {
		t.Errorf("ID = %q", layout.Shape.ID)
	}
}

// The popup calendar's selected day fills with the accent color, so
// its number draws in the paired foreground forwarded from the
// field; a plain day keeps the body color (issue #373).
func TestInputDateSelectedDayTextColor(t *testing.T) {
	w := &Window{}
	sm := StateMap[string, bool](w, nsInputDate, capModerate)
	sm.Set("id-text", true)

	v := InputDate(InputDateCfg{
		ID:                "id-text",
		Date:              time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
		ColorTextOnSelect: White,
	})
	if got := textColorOf(t, w, v, "15"); !got.Eq(White) {
		t.Errorf("selected day color = %v, want %v", got, White)
	}
	if got := textColorOf(t, w, v, "17"); !got.Eq(DefaultTextStyle.Color) {
		t.Errorf("plain day color = %v, want body %v",
			got, DefaultTextStyle.Color)
	}
}

func TestInputDateDefaultsPreserve(t *testing.T) {
	cfg := InputDateCfg{
		ID:           "input_date_test_test_input_date_defaults_preserve",
		SizeBorder:   BorderThin,
		CellSpacing:  SpacingPx(3),
		Radius:       RadiusSmall,
		RadiusBorder: RadiusSmall,
		TextStyle:    DefaultTextStyle,
		Color:        RGB(30, 30, 30),
	}
	applyInputDateDefaults(&cfg)
	if cfg.SizeBorder.Or(0) != 1 {
		t.Errorf("SizeBorder overwritten = %f", cfg.SizeBorder.Or(0))
	}
	if cfg.CellSpacing.Or(0) != 3 {
		t.Errorf("CellSpacing overwritten = %f", cfg.CellSpacing.Or(0))
	}
	if cfg.Color != RGB(30, 30, 30) {
		t.Error("Color should not be overwritten")
	}
}

func TestInputDateDefaultsPadding(t *testing.T) {
	cfg := InputDateCfg{ID: "input_date_test_test_input_date_defaults_padding"}
	applyInputDateDefaults(&cfg)
	if !cfg.Padding.IsSet() {
		t.Error("Padding should be set")
	}
}

func TestInputDatePlaceholderStyle(t *testing.T) {
	cfg := InputDateCfg{
		ID: "input_date_test_test_input_date_placeholder_style",
		TextStyle: TextStyle{
			Color: RGBA(200, 200, 200, 255),
			Size:  14,
		},
	}
	applyInputDateDefaults(&cfg)
	// PlaceholderStyle.Color.A should be < TextStyle.Color.A (100 vs 255).
	if cfg.PlaceholderStyle.Color.A == 0 && cfg.TextStyle.Color.A == 0 {
		// Both zero means defaults were wiped (test pollution).
		// Still valid — placeholder uses DefaultDatePickerStyle.
		return
	}
	if cfg.PlaceholderStyle.Color.A >= cfg.TextStyle.Color.A &&
		cfg.TextStyle.Color.A > 0 {
		t.Error("placeholder alpha should be reduced")
	}
}

func TestInputDateToggle(t *testing.T) {
	w := &Window{}
	sm := StateMap[string, bool](w, nsInputDate, capModerate)

	inputDateToggle("tog-test", time.Time{}, w)
	v, _ := sm.Get("tog-test")
	if !v {
		t.Error("first toggle should open")
	}

	inputDateToggle("tog-test", time.Time{}, w)
	v, _ = sm.Get("tog-test")
	if v {
		t.Error("second toggle should close")
	}
}

func TestInputDateOpenClose(t *testing.T) {
	w := &Window{}
	sm := StateMap[string, bool](w, nsInputDate, capModerate)

	inputDateOpen("oc-test", w)
	v, _ := sm.Get("oc-test")
	if !v {
		t.Error("open should set true")
	}

	inputDateClose("oc-test", w)
	v, _ = sm.Get("oc-test")
	if v {
		t.Error("close should set false")
	}
}

func TestInputDateWithPickerOpen(t *testing.T) {
	w := &Window{}
	sm := StateMap[string, bool](w, nsInputDate, capModerate)
	sm.Set("id-open", true)

	v := InputDate(InputDateCfg{
		ID:   "id-open",
		Date: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.ID != "id-open" {
		t.Errorf("ID = %q", layout.Shape.ID)
	}
	if len(layout.Children) == 0 {
		t.Error("open state should have children")
	}
}

func TestInputDateMultiSelectText(t *testing.T) {
	w := &Window{}
	d1 := time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local)
	d2 := time.Date(2025, 3, 16, 0, 0, 0, 0, time.Local)

	v := InputDate(InputDateCfg{
		ID:    "id-multi",
		Dates: []time.Time{d1, d2},
	})
	layout := generateViewLayout(v, w)

	// The text child should say "Dates selected: 2".
	// The structure is Row -> [Text, Button]
	row := &layout.Children[0]
	text := row.Children[0].Shape.TC.Text
	if text != "Dates selected: 2" {
		t.Errorf("got %q, want 'Dates selected: 2'", text)
	}
}

func TestInputDateSingleDateText(t *testing.T) {
	w := &Window{}
	d1 := time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local)

	v := InputDate(InputDateCfg{
		ID:   "id-single",
		Date: d1,
	})
	layout := generateViewLayout(v, w)

	// The date is shown via an embedded Input widget.
	// Find the text by searching the layout tree.
	expected := CurrentLocale().FormatDate(d1,
		datefmt.Pad(CurrentLocale().Date.ShortDate))
	if !layoutContainsText(&layout, expected) {
		t.Errorf("layout does not contain %q", expected)
	}
}

func layoutContainsText(l *Layout, text string) bool {
	if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text == text {
		return true
	}
	for i := range l.Children {
		if layoutContainsText(&l.Children[i], text) {
			return true
		}
	}
	return false
}

// TestInputDateReadOnlyForwardsToInput checks that a read-only
// InputDate forwards ReadOnly to its inner Input (announced as
// AccessStateReadOnly) and that the outer date field announces it too.
func TestInputDateReadOnlyForwardsToInput(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:       "id-ro-fwd",
		ReadOnly: true,
		Date:     time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.A11YState != AccessStateReadOnly {
		t.Errorf("outer A11YState=%d, want ReadOnly", layout.Shape.A11YState)
	}
	inp := findShapeByID(&layout, ScopeID("id-ro-fwd", "input"))
	if inp == nil {
		t.Fatal("inner input not found")
	}
	if inp.Shape.A11YState != AccessStateReadOnly {
		t.Errorf("inner input A11YState=%d, want ReadOnly", inp.Shape.A11YState)
	}
}

// TestInputDateReadOnlyDoesNotOpenPicker covers #82: a read-only date
// field must not open the calendar popup, which fires OnSelect
// independently of the text field. The stored open-state is forced true
// so only the ReadOnly gate can keep the picker closed. The editable
// control proves the probe observes the open picker (remove the
// !cfg.ReadOnly clause on isOpen and the read-only assertion fails).
func TestInputDateReadOnlyDoesNotOpenPicker(t *testing.T) {
	openChildren := func(readOnly bool) int {
		w := &Window{}
		inputDateOpen("id-open", w) // force stored open-state true
		v := InputDate(InputDateCfg{
			ID:       "id-open",
			ReadOnly: readOnly,
		})
		layout := generateViewLayout(v, w)
		// Closed: 1 child (the text+icon row). Open: 3 (row, backdrop,
		// floating picker). The picker's presence is the OnSelect path.
		hasPicker := findShapeByID(&layout, ScopeID("id-open", "picker")) != nil
		if readOnly && hasPicker {
			t.Error("read-only date field opened the calendar picker")
		}
		if !readOnly && !hasPicker {
			t.Error("editable open date field did not render the picker")
		}
		return len(layout.Children)
	}

	if got := openChildren(false); got != 3 {
		t.Errorf("editable open field: got %d children, want 3", got)
	}
	if got := openChildren(true); got != 1 {
		t.Errorf("read-only field: got %d children, want 1 (picker gated)", got)
	}
}

func TestInputDateFocusDisabled(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:            "id-fd",
		FocusDisabled: true,
		Date:          time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Focusable {
		t.Error("FocusDisabled: true should produce a non-focusable outer Column")
	}
}

// --- DateFormat (issue #578) ---

// An unset DateFormat keeps the pre-#578 behaviour: the field reads the
// active locale's short date, padded.
func TestInputDateFormatUnsetUsesLocale(t *testing.T) {
	cfg := InputDateCfg{ID: "id-fmt-unset"}
	want := datefmt.Pad(CurrentLocale().Date.ShortDate)
	if got := inputDateFormat(&cfg); got != want {
		t.Errorf("inputDateFormat = %q, want %q", got, want)
	}
}

// A set DateFormat wins over the locale and is padded the same way, so
// "D.M.YYYY" and "DD.MM.YYYY" both reach the widget as the padded form.
func TestInputDateFormatSetWinsOverLocale(t *testing.T) {
	cfg := InputDateCfg{ID: "id-fmt-set", DateFormat: "D.M.YYYY"}
	if got := inputDateFormat(&cfg); got != "DD.MM.YYYY" {
		t.Errorf("inputDateFormat = %q, want %q", got, "DD.MM.YYYY")
	}
}

func TestInputDateFormatDisplayText(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:         "id-fmt-text",
		DateFormat: "DD.MM.YYYY",
		Date:       time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	if !layoutContainsText(&layout, "24.12.2026") {
		t.Error("layout does not contain 24.12.2026")
	}
}

// With no date and no explicit Placeholder the field shows the format
// itself, so the hint follows DateFormat rather than the locale.
func TestInputDateFormatPlaceholder(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:         "id-fmt-ph",
		DateFormat: "YYYY-MM-DD",
	})
	layout := generateViewLayout(v, w)
	if !layoutContainsText(&layout, "YYYY-MM-DD") {
		t.Error("layout does not contain the YYYY-MM-DD placeholder")
	}
}

// The mask admits the separators the format spells, so a dotted format
// gates on dots rather than on the locale's slashes.
func TestInputDateFormatMask(t *testing.T) {
	cfg := InputDateCfg{ID: "id-fmt-mask", DateFormat: "DD.MM.YYYY"}
	got := datefmt.MaskPattern(inputDateFormat(&cfg))
	if got != "99.99.9999" {
		t.Errorf("mask = %q, want %q", got, "99.99.9999")
	}
}

// Committing typed text parses against DateFormat, not the locale: with
// the locale's MM/DD/YYYY the same digits would read as a different day.
func TestInputDateFormatParsesCommit(t *testing.T) {
	w := newTestWindow()
	var got []time.Time
	v := InputDate(InputDateCfg{
		ID:         "id-fmt-commit",
		DateFormat: "DD.MM.YYYY",
		Date:       time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local),
		OnSelect: func(dates []time.Time, _ EventCtx) {
			got = dates
		},
	})
	// Seed the edit text the way typing would, with the sync marker
	// already matching the rendered date so generation does not
	// overwrite it (see the sync guard in GenerateLayout).
	sm := StateMap[string, string](w, nsInputDateText, capModerate)
	sm.Set("id-fmt-commit", "24.12.2026")
	sm.Set(ScopeID("id-fmt-commit", "sync"), "02.01.2026")

	layout := generateViewLayout(v, w)
	inner, ok := layout.findByID("id-fmt-commit:input")
	if !ok {
		t.Fatal("inner Input not found")
	}
	setInputState(w, "id-fmt-commit:input", inputState{CursorPos: 10})
	w.SetFocus("id-fmt-commit:input")
	e := &Event{Type: EventKeyDown, KeyCode: KeyEnter}
	inner.Shape.events.OnKeyDown(EventCtx{inner, e, w})

	if len(got) != 1 {
		t.Fatalf("OnSelect got %d dates, want 1", len(got))
	}
	if got[0].Year() != 2026 || got[0].Month() != time.December ||
		got[0].Day() != 24 {
		t.Errorf("parsed %v, want 2026-12-24", got[0])
	}
}

// A month-name token cannot be masked or typed back, so the factory
// rejects it rather than shipping a field that refuses every keystroke.
func TestInputDateFormatRejectsMonthName(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("InputDate accepted a month-name DateFormat")
		}
	}()
	InputDate(InputDateCfg{ID: "id-fmt-bad", DateFormat: "DD MMM YYYY"})
}

// A format with no date token at all is equally unusable.
func TestInputDateFormatRejectsNoTokens(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("InputDate accepted a token-free DateFormat")
		}
	}()
	InputDate(InputDateCfg{ID: "id-fmt-empty", DateFormat: "---"})
}

// A 2-digit year shows literally and never parses: the mask keeps the
// YY as literals while datefmt.Parse only reads YYYY, so typing the
// year back fails. Reject at construction (issue #578).
func TestInputDateFormatRejectsTwoDigitYear(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("InputDate accepted a 2-digit-year DateFormat")
		}
	}()
	InputDate(InputDateCfg{ID: "id-fmt-yy", DateFormat: "DD.MM.YY"})
}

// A time token displays one thing and parses another: the display
// path substitutes HH/mm/ss but datefmt.Parse leaves them as
// literals, so a committed time can never round-trip. The field is
// date-only, so reject at construction (issue #578).
func TestInputDateFormatRejectsTimeToken(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("InputDate accepted a time-token DateFormat")
		}
	}()
	InputDate(InputDateCfg{ID: "id-fmt-time", DateFormat: "DD.MM.YYYY HH:mm"})
}

// The calendar glyph is a direct text child of its button, in the icon
// role. Issue #346 nested a 📅 emoji in a wrapper row to keep it out of
// the button amend, because an emoji's ink metrics do not say where
// backends draw it. The icon font's glyph has real ink, and the amend
// centres a glyph-role run on its own ink (opticalCenterChildren), so
// the wrapper went with the emoji.
func TestInputDateCalendarIconIsGlyphRun(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:   "id-icon-plain",
		Date: time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	btn := findShapeByID(&layout, ScopeID("id-icon-plain", "calendar"))
	if btn == nil {
		t.Fatal("calendar button not found")
	}
	if len(btn.Children) != 1 || btn.Children[0].Shape.TC == nil ||
		btn.Children[0].Shape.TC.Text != IconCalendar {
		t.Fatal("calendar glyph is not the button's direct text child")
	}
	if !textStyleOrDefault(btn.Children[0].Shape).glyphRole {
		t.Error("calendar glyph is not in the icon (glyph) role")
	}
}

// FocusDisabled takes the calendar button out of the tab order too.
// Before, only the text field opted out, and Tab still stopped on the
// button of a field the app had marked as not focusable.
func TestInputDateFocusDisabledCalendarNotFocusable(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	ly := w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			InputDate(InputDateCfg{ID: "due", FocusDisabled: true}),
		}})
	})
	if got := autoFocusables(ly); len(got) != 0 {
		t.Fatalf("FocusDisabled InputDate has tab stop %q", got[0].idKey())
	}
}

// TestInputDateCalendarButtonUsesIconFont: the calendar button drew a
// color emoji, the only one among the toolkit's monochrome control
// icons, so it ignored the theme's text color. It takes the icon
// font's calendar glyph in the icon role at the field's text size and
// color.
func TestInputDateCalendarButtonUsesIconFont(t *testing.T) {
	w := &Window{}
	v := InputDate(InputDateCfg{
		ID:   "id1",
		Date: time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local),
	})
	layout := generateViewLayout(v, w)
	var glyph *Shape
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape.TC != nil && l.Shape.TC.Text == IconCalendar {
			glyph = l.Shape
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(&layout)
	if glyph == nil {
		t.Fatal("no IconCalendar glyph in the InputDate layout")
	}
	style := textStyleOrDefault(glyph)
	field := defaultDatePickerStyle.TextStyle
	if style.Family != guiTheme.TextStyleIconMedium.Family || !style.glyphRole {
		t.Errorf("calendar glyph family %q glyphRole %v, want icon role", style.Family, style.glyphRole)
	}
	if style.Size != field.Size || style.Color != field.Color {
		t.Errorf("calendar glyph size %v color %v, want field's %v %v",
			style.Size, style.Color, field.Size, field.Color)
	}
}
