//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
)

// Rows for classifyWheel, one per browser, OS, display scale and
// device (#1386). Chromium values follow from its tick math in Blink's
// third_party/blink/renderer/core/events/wheel_event.cc: wheelDelta is
// wheel ticks × 120 and deltaY is device px, both divided by
// devicePixelRatio, and wheelDelta is then cut to a whole number. A
// notch is 100 device px on Windows and 53 on Linux, a macOS line 40 px.
// So a Windows notch at 125% is deltaY 80 with wheelDelta -96. Rows
// marked "unverified" are not yet checked on real hardware; the issue's
// manual check confirms or corrects them.
func TestClassifyWheel(t *testing.T) {
	cases := []struct {
		name string
		s    wheelSample
		want wheelKind
	}{
		// Chrome / Edge, Windows mouse wheel at 100%, 125%, 150%.
		{"chrome_win100_wheel", wheelSample{dy: 100, wdy: -120, dpr: 1}, wheelNotched},
		{"chrome_win125_wheel", wheelSample{dy: 80, wdy: -96, dpr: 1.25}, wheelNotched},
		{"chrome_win150_wheel", wheelSample{dy: 66.66666666666667, wdy: -80, dpr: 1.5}, wheelNotched},
		// At 250% two notches sideways are 80 CSS px with wheelDelta 96, and
		// one notch is 40 CSS px: the size of a macOS trackpad tick. Device
		// px per tick tells them apart.
		{"chrome_win250_wheel", wheelSample{dy: 40, wdy: -48, dpr: 2.5}, wheelNotched},
		{"chrome_win250_wheel_2notch_sideways", wheelSample{dx: -80, wdx: 96, dpr: 2.5}, wheelNotched},
		{"chrome_win175_wheel_cut", wheelSample{dy: 57.142857142857146, wdy: -68, dpr: 1.75}, wheelNotched},
		{"chrome_win150_wheel_2notch", wheelSample{dy: -133.33333333333334, wdy: 160, dpr: 1.5}, wheelNotched},
		// Chrome / Edge, Windows precision touchpad: wheelDelta is the raw
		// WM_MOUSEWHEEL value, a fraction of 120.
		{"chrome_win100_touchpad", wheelSample{dy: 5, wdy: -6, dpr: 1}, wheelPrecise},
		{"chrome_win150_touchpad", wheelSample{dy: 3.3333333333333335, wdy: -4, dpr: 1.5}, wheelPrecise},
		{"chrome_win125_touchpad_sideways", wheelSample{dx: -8, wdx: 12, dpr: 1.25}, wheelPrecise},
		// Chrome, macOS trackpad: wheelDelta is exactly -3 × delta.
		{"chrome_mac_trackpad", wheelSample{dy: 7, wdy: -21, dpr: 2}, wheelPrecise},
		// A trackpad event of exactly one line (40 px) has the same values as
		// a one-line mouse notch, and the line-step rule takes it as a notch.
		// This is the accepted cost of that rule: it decides a stream only
		// when it is the first event, and first trackpad events are small.
		{"mac_trackpad_whole_line_reads_notched", wheelSample{dy: 40, wdy: -120, dpr: 2}, wheelNotched},
		// Fractional trackpad deltas: wheelDelta is an integer, so it is
		// -3 × delta cut to a whole number. Here it lands on -120.
		{"chrome_mac_trackpad_fractional_120", wheelSample{dx: 0.2, dy: 40.2, wdy: -120, dpr: 2}, wheelPrecise},
		{"chrome_mac_trackpad_sideways", wheelSample{dx: -8, wdx: 24, dpr: 2}, wheelPrecise},
		// Chrome, macOS mouse wheel: AppKit's accelerated line delta × 40
		// px gives multiples of 4.000244140625 (unverified).
		{"chrome_mac_wheel", wheelSample{dy: 4.000244140625, wdy: -12, dpr: 2}, wheelNotched},
		{"chrome_mac_wheel_accel", wheelSample{dy: -12.000732421875, wdy: 36, dpr: 2}, wheelNotched},
		// Chrome, Linux.
		{"chrome_linux_wheel", wheelSample{dy: 53, wdy: -120, dpr: 1}, wheelNotched},
		{"chrome_linux_touchpad", wheelSample{dy: 10.6, wdy: -24, dpr: 1}, wheelPrecise},
		// Firefox: deltaMode is read before deltaY, so a mouse wheel comes
		// in lines on every OS and only a touchpad comes in pixels.
		{"firefox_wheel_lines", wheelSample{mode: 1, dy: 3, dpr: 1}, wheelNotched},
		{"firefox_wheel_lines_win150", wheelSample{mode: 1, dy: -3, dpr: 1.5}, wheelNotched},
		{"firefox_page_mode", wheelSample{mode: 2, dy: 1, dpr: 1}, wheelNotched},
		{"firefox_mac_trackpad", wheelSample{dy: 2, wdy: -6, dpr: 2}, wheelPrecise},
		{"firefox_win_touchpad_no_wheeldelta", wheelSample{dy: 12.5, dpr: 1}, wheelPrecise},
		{"firefox_linux_touchpad_no_wheeldelta", wheelSample{dy: 3, dpr: 1}, wheelPrecise},
		// Safari, macOS. WebKit's PlatformEventFactoryMac.mm sends a mouse
		// as deltaY = AppKit lines × 40 and wheelDelta = lines × 120, and a
		// trackpad as wheelDelta = px × 3: the same -3 ratio, with no dpr
		// term. Whole lines are a notch; the slowest notch, 0.1000061 lines,
		// is the quantum.
		{"safari_mac_wheel_1line", wheelSample{dy: 40, wdy: -120, dpr: 2}, wheelNotched},
		{"safari_mac_wheel_2lines_up", wheelSample{dy: -80, wdy: 240, dpr: 2}, wheelNotched},
		{"safari_mac_wheel_slow", wheelSample{dy: 4.000244140625, wdy: -12, dpr: 2}, wheelNotched},
		{"safari_mac_wheel_1line_dpr1", wheelSample{dy: 40, wdy: -120, dpr: 1}, wheelNotched},
		{"safari_mac_trackpad", wheelSample{dy: 3, wdy: -9, dpr: 2}, wheelPrecise},
		// No wheelDelta: magnitude rules in device px.
		{"fallback_notch_100", wheelSample{dy: 100, dpr: 1}, wheelNotched},
		{"fallback_notch_120", wheelSample{dy: -120, dpr: 1}, wheelNotched},
		{"fallback_notch_53", wheelSample{dy: 53, dpr: 1}, wheelNotched},
		// At 150% a notch is 66.67 CSS px. It must not read as fractional.
		{"fallback_win150_notch", wheelSample{dy: 66.66666666666667, dpr: 1.5}, wheelNotched},
		{"fallback_win125_notch", wheelSample{dy: 80, dpr: 1.25}, wheelNotched},
		// At 250% a notch is 40 CSS px, under the 48 px small-delta limit
		// unless the limit is in device px.
		{"fallback_dpr250_notch", wheelSample{dy: 40, dpr: 2.5}, wheelNotched},
		{"fallback_fractional", wheelSample{dy: 12.5, dpr: 1}, wheelPrecise},
		{"fallback_small", wheelSample{dy: 4, dpr: 1}, wheelPrecise},
		{"fallback_sideways", wheelSample{dx: -8, dpr: 1}, wheelPrecise},
		{"fallback_sideways_notch", wheelSample{dx: 100, dpr: 1}, wheelNotched},
		// A missing devicePixelRatio reads as 0; treat it as 1.
		{"fallback_no_dpr", wheelSample{dy: 100}, wheelNotched},
		// Nothing to go on.
		{"zero_delta", wheelSample{dpr: 1}, wheelUnknown},
		{"zero_delta_with_wheeldelta", wheelSample{wdy: -120, dpr: 1}, wheelUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyWheel(tc.s); got != tc.want {
				t.Errorf("classifyWheel(%+v) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}

// A fast mouse-wheel spin: 80 px notches at 125% (no wheelDelta) every
// 20 ms. The #1383 timing rule (gap < 35 ms, |dy| < 96) read this as a
// trackpad. With the stream latch it stays a wheel for every event.
func TestWheelStreamFastSpinStaysNotched(t *testing.T) {
	var st wheelStream
	for i := range 10 {
		s := wheelSample{dy: 80, dpr: 1.25, ts: float64(1000 + 20*i)}
		if st.precise(s) {
			t.Fatalf("event %d: precise, want notched", i)
		}
	}
}

// A trackpad stream whose first event says nothing (zero delta) turns
// precise at the first trackpad event, and stays precise through an
// event that looks like a notch.
func TestWheelStreamPromotesAndHolds(t *testing.T) {
	var st wheelStream
	steps := []struct {
		s    wheelSample
		want bool
	}{
		{wheelSample{dpr: 1, ts: 100}, false},
		{wheelSample{dy: 4, dpr: 1, ts: 116}, true},
		{wheelSample{dy: 100, dpr: 1, ts: 132}, true},
		{wheelSample{dy: 2, dpr: 1, ts: 148}, true},
	}
	for i, step := range steps {
		if got := st.precise(step.s); got != step.want {
			t.Fatalf("step %d: precise = %v, want %v", i, got, step.want)
		}
	}
}

// A notched stream never turns precise from inside: once the first
// event decided wheel, a later small delta in the same stream does not
// flip it (a slow wheel tick under OS acceleration, say).
func TestWheelStreamNotchedHolds(t *testing.T) {
	var st wheelStream
	if st.precise(wheelSample{dy: 100, wdy: -120, dpr: 1, ts: 0}) {
		t.Fatal("first notch: precise")
	}
	// Same stream, 50 ms later: a small part-tick delta that alone would
	// read as a trackpad.
	if st.precise(wheelSample{dy: 4, wdy: -5, dpr: 1, ts: 50}) {
		t.Fatal("small delta in a notched stream: precise")
	}
}

// A gap over wheelStreamGapMs starts a new stream, so a mouse used
// after a trackpad is classified again. A timestamp that goes
// backwards also starts a new stream.
func TestWheelStreamGapResets(t *testing.T) {
	var st wheelStream
	if !st.precise(wheelSample{dy: 4, dpr: 1, ts: 1000}) {
		t.Fatal("trackpad: not precise")
	}
	if st.precise(wheelSample{dy: 100, wdy: -120, dpr: 1, ts: 1000 + wheelStreamGapMs + 1}) {
		t.Fatal("wheel after gap: precise")
	}
	if !st.precise(wheelSample{dy: 4, dpr: 1, ts: 2000}) {
		t.Fatal("trackpad after gap: not precise")
	}
	if st.precise(wheelSample{dy: 100, wdy: -120, dpr: 1, ts: 10}) {
		t.Fatal("wheel after backwards timestamp: precise")
	}
}

func TestNormalizeWebWheel(t *testing.T) {
	cases := []struct {
		mode         int
		rawX, rawY   float64
		wantX, wantY float64
	}{
		{0, 0, 17.7, 0, 1},
		{1, 0, 3, 0, 3},
		{2, 0, 1, 0, 30},
		{0, -35.4, 0, -2, 0},
	}
	for _, tc := range cases {
		dx, dy := normalizeWebWheel(tc.mode, tc.rawX, tc.rawY)
		if dx != tc.wantX || dy != tc.wantY {
			t.Errorf("normalizeWebWheel(%d, %v, %v) = (%v, %v), want (%v, %v)",
				tc.mode, tc.rawX, tc.rawY, dx, dy, tc.wantX, tc.wantY)
		}
	}
}

// firefoxWheel builds an event that acts like Firefox's WheelEvent for
// a mouse wheel: the first of deltaMode or deltaX/deltaY that the page
// reads fixes the unit. Read deltaMode first and the event is in lines
// (3 a notch); read a delta first and it is in pixels (57 here, three
// lines of 19 px).
var firefoxWheel = js.Global().Get("Function").New(`
	let mode = null;
	const e = { timeStamp: 10 };
	const delta = (lines) => () => {
		if (mode === null) mode = 0;
		return mode === 1 ? lines : lines * 19;
	};
	Object.defineProperty(e, "deltaMode", { get() {
		if (mode === null) mode = 1;
		return mode;
	} });
	Object.defineProperty(e, "deltaX", { get: delta(0) });
	Object.defineProperty(e, "deltaY", { get: delta(3) });
	return e;
`)

// readWheelSample reads deltaMode before the deltas, so a Firefox mouse
// wheel comes in lines: notched, and 3 lines a notch as Event.ScrollY
// documents. Read the other way, it came in pixels and moved 57 / 17.7
// = 3.2 lines.
func TestReadWheelSampleFirefoxReadOrder(t *testing.T) {
	s := readWheelSample(firefoxWheel.Invoke())
	if s.mode != 1 || s.dy != 3 {
		t.Fatalf("readWheelSample = mode %d dy %v, want mode 1 dy 3", s.mode, s.dy)
	}
	if k := classifyWheel(s); k != wheelNotched {
		t.Fatalf("classifyWheel = %v, want notched", k)
	}
	if _, dy := normalizeWebWheel(s.mode, s.dx, s.dy); dy != 3 {
		t.Fatalf("normalized dy = %v, want 3 lines", dy)
	}
	// The same event read delta first, as before #1386.
	e := firefoxWheel.Invoke()
	if dy, mode := e.Get("deltaY").Float(), e.Get("deltaMode").Int(); mode != 0 || dy != 57 {
		t.Fatalf("delta-first read = mode %d dy %v, want mode 0 dy 57", mode, dy)
	}
}
