//go:build js && wasm

package web

import (
	"math"
	"syscall/js"
)

// Wheel delta normalization constants. Converts browser delta values to
// gui.Event's scroll unit, lines of text (see Event.ScrollY):
//   - DOM_DELTA_PIXEL: ~17.7px per line, so a 53px trackpad notch stays
//     the three lines every other backend reports
//   - DOM_DELTA_LINE: already lines; passed through
//   - DOM_DELTA_PAGE: a page is ~30 lines
//
// The ratios are unchanged from when this produced "notches" — only the
// unit is scaled, so web scrolling feels exactly as it did.
const (
	wheelPixelDivisor   = 17.7
	wheelLineDivisor    = 1
	wheelPageMultiplier = 30
)

// Precise-wheel detection (#1386, approach and first heuristic by
// @akaenner in #1383). A trackpad or precision touchpad already has OS
// smoothing and momentum. Sent through the gui wheel smoother a second
// time, it lags behind the fingers, so such events go out with
// ScrollPrecise true.
//
// The DOM does not say which device sent a WheelEvent. The signals, in
// the order classifyWheel trusts them:
//
//  1. deltaMode. A line or page delta is always a notched wheel. Firefox
//     reports a mouse wheel in lines when the page reads deltaMode before
//     deltaX/deltaY (it converts to pixels only for a page that reads
//     the deltas first), so events.go reads deltaMode first.
//  2. The legacy wheelDeltaX/Y (Chromium, WebKit). Blink's WheelEvent
//     (third_party/blink/renderer/core/events/wheel_event.cc) sets it to
//     wheel ticks × 120 and deltaY to device px, divides both by
//     devicePixelRatio, and cuts wheelDelta to a whole number. So a
//     Windows notch at 125% is deltaY 80 with wheelDelta -96. × dpr gives
//     back whole ticks of 120 and a notch of 100 device px. On macOS a
//     tick is 40 px for a mouse line and for a trackpad, so wheelDelta is
//     -3 × delta for both; there only whole lines mark a mouse.
//  3. Magnitude, when wheelDelta is absent: measured in device px so a
//     scaled notch (66.67 CSS px at 150%) is still a whole 100.
//
// Each event is classified, but the result is decided once per stream
// (wheelStream): a burst of events with gaps under wheelStreamGapMs.
// So one gesture cannot flip between the instant and the eased path.
const (
	// wheelStreamGapMs is the gap between wheel events that starts a new
	// stream. Trackpad and momentum events come every frame (~16 ms) and
	// a wheel spin every 10–50 ms. 150 ms is long enough to keep a
	// gesture whole and short enough that changing device starts anew.
	wheelStreamGapMs = 150

	// wheelTickDelta is Chromium's wheelDelta for one wheel tick, in
	// device units: the DOM value × devicePixelRatio.
	wheelTickDelta = 120

	// chromeMacWheelQuantum is the deltaY step of a mouse wheel in Chrome
	// and Safari on macOS: AppKit's slowest accelerated line delta
	// (0.1000061 lines) × 40 px a line. Its deltas are fractional, so
	// without this rule they read as a trackpad. Not yet confirmed on
	// hardware (#1386).
	chromeMacWheelQuantum = 4.000244140625

	// macLinePx is a macOS line step in WebKit and Chromium
	// (Scrollbar::pixelsPerLineStep): a mouse delta of n whole lines is
	// n × 40 CSS px.
	macLinePx = 40

	// wheelSmallDevicePx is the largest delta, in device px, that the
	// magnitude rules still call a trackpad. The smallest notch seen is
	// 53 px.
	wheelSmallDevicePx = 48

	// wheelPxTolerance absorbs float error in delta × devicePixelRatio:
	// 66.66666666666667 × 1.5 is not exactly 100.
	wheelPxTolerance = 0.01
)

// wheelKind is what classifyWheel decides about one event.
type wheelKind uint8

const (
	wheelUnknown wheelKind = iota // nothing to decide on (zero delta)
	wheelNotched                  // a mouse wheel: ease it
	wheelPrecise                  // a trackpad: scroll at once
)

func (k wheelKind) String() string {
	switch k {
	case wheelNotched:
		return "notched"
	case wheelPrecise:
		return "precise"
	}
	return "unknown"
}

// wheelSample is the part of a DOM WheelEvent the classifier reads. It
// is a plain struct, so tests can give it any browser's values without
// syscall/js.
type wheelSample struct {
	mode     int     // deltaMode: 0 pixel, 1 line, 2 page
	dx, dy   float64 // deltaX, deltaY in deltaMode units
	wdx, wdy float64 // legacy wheelDeltaX/Y; 0 where the browser has none
	dpr      float64 // devicePixelRatio; 0 or less reads as 1
	ts       float64 // timeStamp, ms
}

// classifyWheel decides whether one event came from a notched wheel or
// a precise device. The order of the rules is in the comment above.
func classifyWheel(s wheelSample) wheelKind {
	if s.mode != 0 {
		return wheelNotched
	}
	if s.dx == 0 && s.dy == 0 {
		return wheelUnknown
	}
	if s.wdx != 0 || s.wdy != 0 {
		return classifyByWheelDelta(s)
	}
	return classifyByMagnitude(s)
}

// classifyByWheelDelta uses Chromium/WebKit's wheelDelta. The checks go
// from most to least specific: a 40 px trackpad tick is one whole tick
// too, so the -3 ratio must come before the whole-tick rule.
func classifyByWheelDelta(s wheelSample) wheelKind {
	if isQuantumMultiple(s.dx, chromeMacWheelQuantum) &&
		isQuantumMultiple(s.dy, chromeMacWheelQuantum) {
		return wheelNotched
	}
	// Whole ticks of one notch each in device px. At 250% a notch is 40
	// CSS px, the size of a macOS trackpad tick, so this must come before
	// the ratio rule. The trackpad tick is 40 CSS px, 80 device px at dpr
	// 2, which is no notch.
	if wholeNotchTicks(s.dx, s.wdx, s.dpr) && wholeNotchTicks(s.dy, s.wdy, s.dpr) {
		return wheelNotched
	}
	// wheelDelta is an integer: -3 × delta cut to a whole number. So each
	// axis may be up to 1 off. A fractional delta such as 40.2 gives
	// -120, which the 120 rule below would call a notch. The quantum and
	// whole-notch rules above already took the wheels that this wider
	// check could catch.
	if math.Abs(s.wdx+3*s.dx) < 1 && math.Abs(s.wdy+3*s.dy) < 1 {
		// On macOS a mouse has this ratio too: WebKit and Chromium send it
		// as deltaY = AppKit lines × 40 px and wheelDelta = lines × 120
		// (WebKit's PlatformEventFactoryMac.mm). The ratio cannot tell the
		// two apart, so whole lines are taken as a notch. A trackpad event
		// of exactly 40 or 80 px reads as a notch too; that decides a
		// stream only as its first event, and first trackpad events are a
		// few px.
		if isQuantumMultiple(s.dx, macLinePx) && isQuantumMultiple(s.dy, macLinePx) {
			return wheelNotched
		}
		return wheelPrecise
	}
	if wholeTicksOrNone(s.wdx, s.dpr) && wholeTicksOrNone(s.wdy, s.dpr) {
		return wheelNotched
	}
	// A part of a tick: a Windows precision touchpad (raw WM_MOUSEWHEEL
	// values) or a Linux touchpad. A high-resolution free-spin wheel
	// reports part ticks too, and so also scrolls without easing.
	return wheelPrecise
}

// classifyByMagnitude is the #1383 heuristic, with sizes in device px
// so that a notch at a display scale that is not a whole number stays
// a notch. The #1383 timing rule (gap < 35 ms) is gone: a fast wheel
// spin matched it, and wheelStream now holds a gesture together.
func classifyByMagnitude(s wheelSample) wheelKind {
	dpr := wheelDPR(s.dpr)
	ax, ay := math.Abs(s.dx)*dpr, math.Abs(s.dy)*dpr
	if !nearWhole(ax) || !nearWhole(ay) {
		return wheelPrecise
	}
	// A sideways delta that is not a wheel step is a two-finger swipe.
	if ax > 0 && !isNotchPx(ax) {
		return wheelPrecise
	}
	if ay > 0 && ay < wheelSmallDevicePx {
		return wheelPrecise
	}
	return wheelNotched
}

// isNotchPx reports whether v device px is one notch: 100 (Chrome on
// Windows), 120 (Windows WHEEL_DELTA) or 53 (Chrome on Linux).
func isNotchPx(v float64) bool {
	return math.Abs(v-100) < wheelPxTolerance ||
		math.Abs(v-120) < wheelPxTolerance ||
		math.Abs(v-53) < wheelPxTolerance
}

// wheelDPR is devicePixelRatio, with 0 or less (missing) read as 1.
func wheelDPR(dpr float64) float64 {
	if !(dpr > 0) {
		return 1
	}
	return dpr
}

// wheelTicks turns a DOM wheelDelta back into wheel ticks. Blink
// divides ticks × 120 by devicePixelRatio and cuts the result to a whole
// number, so × dpr can be up to dpr short of a multiple of 120: 120 /
// 1.75 = 68.57 is sent as 68, and 68 × 1.75 = 119. whole is false for a
// part tick or no tick.
func wheelTicks(wd, dpr float64) (ticks float64, whole bool) {
	dpr = wheelDPR(dpr)
	device := math.Abs(wd) * dpr
	ticks = math.Round(device / wheelTickDelta)
	return ticks, ticks >= 1 && math.Abs(device-ticks*wheelTickDelta) < dpr
}

// wholeTicksOrNone reports whether wd is 0 or a whole number of ticks.
func wholeTicksOrNone(wd, dpr float64) bool {
	if wd == 0 {
		return true
	}
	_, whole := wheelTicks(wd, dpr)
	return whole
}

// wholeNotchTicks reports whether one axis is a whole number of wheel
// ticks with each tick one notch in device px. An axis with no delta
// and no wheelDelta passes, so the other axis decides.
func wholeNotchTicks(d, wd, dpr float64) bool {
	if d == 0 && wd == 0 {
		return true
	}
	if d == 0 || wd == 0 {
		return false
	}
	ticks, whole := wheelTicks(wd, dpr)
	if !whole {
		return false
	}
	return isNotchPx(math.Abs(d) * wheelDPR(dpr) / ticks)
}

func nearWhole(v float64) bool {
	return math.Abs(v-math.Round(v)) < wheelPxTolerance
}

// isQuantumMultiple reports whether v is 0 or a whole non-zero number
// of q. The tolerance is tight: a trackpad delta that is close to, but
// not exactly, a multiple of q is a trackpad delta.
func isQuantumMultiple(v, q float64) bool {
	if v == 0 {
		return true
	}
	k := math.Round(v / q)
	return k != 0 && math.Abs(v-k*q) < 1e-6
}

// wheelStream decides the device once per stream of wheel events, so a
// gesture keeps one scroll path from start to end. Both axes share it:
// one device sends both.
type wheelStream struct {
	lastTS    float64
	live      bool // an event was seen, so lastTS holds
	decided   bool // this stream has a kind
	isPrecise bool // the kind, once decided
}

// precise classifies s and returns the decision for its stream. A gap
// over wheelStreamGapMs, or a timestamp that goes back, starts a new
// stream. The first event with a known kind decides the stream; until
// one comes, events go out notched, as they did before #1386.
func (st *wheelStream) precise(s wheelSample) bool {
	if !st.live || s.ts < st.lastTS || s.ts-st.lastTS > wheelStreamGapMs {
		st.decided = false
		st.isPrecise = false
	}
	st.live = true
	st.lastTS = s.ts
	if !st.decided {
		if k := classifyWheel(s); k != wheelUnknown {
			st.decided = true
			st.isPrecise = k == wheelPrecise
		}
	}
	return st.isPrecise
}

// readWheelSample reads the fields classifyWheel needs from a DOM
// WheelEvent. deltaMode is read before the deltas on purpose: Firefox
// fixes the unit at the first of them a page reads, and with deltaMode
// first it reports a mouse wheel in lines (3 a notch, as Event.ScrollY
// documents) and only a touchpad in pixels. devicePixelRatio is the
// browser's own, not the backend's dpiScale: GOGUI_DEVICE_SCALE changes
// the canvas scale, not the deltas the browser sends.
func readWheelSample(e js.Value) wheelSample {
	mode := jsInt(e.Get("deltaMode"))
	return wheelSample{
		mode: mode,
		dx:   jsFloat(e.Get("deltaX")),
		dy:   jsFloat(e.Get("deltaY")),
		wdx:  jsFloat(e.Get("wheelDeltaX")),
		wdy:  jsFloat(e.Get("wheelDeltaY")),
		dpr:  jsFloat(js.Global().Get("devicePixelRatio")),
		ts:   jsFloat(e.Get("timeStamp")),
	}
}

// normalizeWebWheel converts DOM WheelEvent deltas into gui scroll
// units (lines of text).
func normalizeWebWheel(mode int, rawX, rawY float64) (dx, dy float64) {
	dx, dy = rawX, rawY
	switch mode {
	case 0: // DOM_DELTA_PIXEL
		dx /= wheelPixelDivisor
		dy /= wheelPixelDivisor
	case 1: // DOM_DELTA_LINE
		dx /= wheelLineDivisor
		dy /= wheelLineDivisor
	case 2: // DOM_DELTA_PAGE
		dx *= wheelPageMultiplier
		dy *= wheelPageMultiplier
	}
	return dx, dy
}
