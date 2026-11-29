//go:build js && wasm

package web

import "testing"

// Rows for classifyWheel, one per browser, OS, display scale and
// device (#1386). Chromium values follow from its tick math: wheelDelta
// is wheel ticks × 120 and does not change with devicePixelRatio, while
// deltaY is CSS px (100 device px a notch on Windows, 53 on Linux,
// 40 px a line on macOS). Rows marked "unverified" are not yet checked
// on real hardware; the issue's manual check confirms or corrects them.
func TestClassifyWheel(t *testing.T) {
	cases := []struct {
		name string
		s    wheelSample
		want wheelKind
	}{
		// Chrome / Edge, Windows mouse wheel at 100%, 125%, 150%.
		{"chrome_win100_wheel", wheelSample{dy: 100, wdy: -120, dpr: 1}, wheelNotched},
		{"chrome_win125_wheel", wheelSample{dy: 80, wdy: -120, dpr: 1.25}, wheelNotched},
		{"chrome_win150_wheel", wheelSample{dy: 66.66666666666667, wdy: -120, dpr: 1.5}, wheelNotched},
		// At 250% a notch is 40 CSS px with wheelDelta -120: the same
		// numbers as the macOS -3 ratio. Device px per tick tells them apart.
		{"chrome_win250_wheel", wheelSample{dy: 40, wdy: -120, dpr: 2.5}, wheelNotched},
		{"chrome_win250_wheel_2notch_sideways", wheelSample{dx: -80, wdx: 240, dpr: 2.5}, wheelNotched},
		{"chrome_win150_wheel_2notch", wheelSample{dy: -133.33333333333334, wdy: 240, dpr: 1.5}, wheelNotched},
		// Chrome / Edge, Windows precision touchpad: wheelDelta is the raw
		// WM_MOUSEWHEEL value, a fraction of 120.
		{"chrome_win100_touchpad", wheelSample{dy: 5, wdy: -6, dpr: 1}, wheelPrecise},
		{"chrome_win150_touchpad", wheelSample{dy: 3.3333333333333335, wdy: -6, dpr: 1.5}, wheelPrecise},
		{"chrome_win125_touchpad_sideways", wheelSample{dx: -8, wdx: 12, dpr: 1.25}, wheelPrecise},
		// Chrome, macOS trackpad: wheelDelta is exactly -3 × delta. 40 px
		// is a multiple of 120 in wheelDelta, so the ratio rule must win.
		{"chrome_mac_trackpad", wheelSample{dy: 7, wdy: -21, dpr: 2}, wheelPrecise},
		{"chrome_mac_trackpad_40px", wheelSample{dy: 40, wdy: -120, dpr: 2}, wheelPrecise},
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
		// Safari, macOS (unverified).
		{"safari_mac_wheel", wheelSample{dy: 4, wdy: -120, dpr: 2}, wheelNotched},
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
