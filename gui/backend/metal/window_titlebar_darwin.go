//go:build darwin && arm64 && !ios

package metal

// The title bar strip of a DecorationHiddenTitlebar window. Main-thread
// only. See window_darwin.go.

import (
	"math"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// NSWindowButton values of the traffic lights.
const (
	nsWindowCloseButton       = 0
	nsWindowMiniaturizeButton = 1
	nsWindowZoomButton        = 2
)

// trafficLightGap is the space, in points, kept between the zoom button
// and the app's own content.
const trafficLightGap = 8

// metalWindowTitlebarArea reports the strip a hidden-titlebar window
// leaves for the app's header, in points. The height is the part of the
// frame that contentLayoutRect leaves out. The leading inset is the right
// edge of the zoom button, the last of the three traffic lights, plus a
// gap. ok is false for any other window, and in fullscreen, where the
// title bar is gone.
//
// The strip changes only with fullscreen and in placeWindowButtons, but
// the asks do not: clientResizeHook reads it on every pointer event and
// WindowControls on every rebuild. The measurement is therefore cached on
// the window, and both of those drop it. Main-thread only.
func metalWindowTitlebarArea(w *macWindow) (height, leading float32, ok bool) {
	if w == nil || w.ns == 0 || w.closed ||
		w.decorations != decorationHiddenTitlebar {
		return 0, 0, false
	}
	if w.isFullscreen() {
		w.titlebarMeasured = false
		return 0, 0, false
	}
	if !w.titlebarMeasured {
		w.titlebarH, w.titlebarLead = measureTitlebarArea(w.ns)
		w.titlebarMeasured = true
	}
	return w.titlebarH, w.titlebarLead, true
}

// measureTitlebarArea runs the objc sends behind metalWindowTitlebarArea.
// Main-thread only.
func measureTitlebarArea(ns objc.ID) (height, leading float32) {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	frame := objc.Send[nsRect](ns, sels.frame)
	layout := objc.Send[nsRect](ns, darwinffi.Sel("contentLayoutRect"))
	height = float32(frame.H - layout.H)
	if height < 0 {
		height = 0
	}
	// The button lives in AppKit's title bar view. Its rect is converted
	// to window coordinates, so the container's own offset counts.
	zoom := ns.Send(darwinffi.Sel("standardWindowButton:"),
		int(nsWindowZoomButton))
	if zoom != 0 {
		r := objc.Send[nsRect](zoom, sels.bounds)
		r = objc.Send[nsRect](zoom, darwinffi.Sel("convertRect:toView:"),
			r, objc.ID(0))
		leading = float32(r.X+r.W) + trafficLightGap
	}
	return height, leading
}

// titlebarSels are the selectors of placeWindowButtons, which runs for
// each step of a live resize and must not allocate.
var titlebarSels struct {
	button, superview, setFrame, setFrameOrigin objc.SEL
	respondsToSelector, updateMouseTracking     objc.SEL
	styleMask                                   objc.SEL
}

var loadTitlebarSels = sync.OnceFunc(func() {
	s := &titlebarSels
	s.button = darwinffi.Sel("standardWindowButton:")
	s.superview = darwinffi.Sel("superview")
	s.setFrame = darwinffi.Sel("setFrame:")
	s.setFrameOrigin = darwinffi.Sel("setFrameOrigin:")
	s.respondsToSelector = darwinffi.Sel("respondsToSelector:")
	s.styleMask = darwinffi.Sel("styleMask")
	s.updateMouseTracking = darwinffi.Sel("_updateMouseTracking")
})

// metalWindowSetTitlebarHeight makes the title bar of a hidden-titlebar
// window height points high, with the traffic lights in its middle.
// AppKit has no public call for that: a toolbar gives only its own two
// heights, and an accessory view does not change the height at all.
// Main-thread only.
func metalWindowSetTitlebarHeight(w *macWindow, height float32) {
	if w == nil || w.ns == 0 || w.closed || !(height > 0) ||
		math.IsInf(float64(height), 1) {
		return
	}
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	loadTitlebarSels()
	w.titlebarWant = float64(height)
	// The title bar joins the view tree only when the window lays out.
	w.ns.Send(darwinffi.Sel("layoutIfNeeded"))
	w.placeWindowButtons()
}

// placeWindowButtons puts the traffic lights where titlebarWant says.
// AppKit moves them back whenever it lays out the title bar, which is
// after a resize, a new title, fullscreen and a light or dark switch, so
// each of those calls it again. They run before the frame is composited,
// so nothing flickers.
//
// The view around the buttons grows with the strip. Left at its own
// height, it would cut off the clicks on the part of a button below it.
// Main-thread only.
func (w *macWindow) placeWindowButtons() {
	s := &titlebarSels
	if w.titlebarWant == 0 ||
		msg(w.ns, s.styleMask)&nsWindowStyleMaskFullScreen != 0 {
		return
	}
	pool := msgCall(darwinffi.PoolPushAddr())
	defer msgCall(darwinffi.PoolPopAddr(), pool)
	var buttons [3]objc.ID
	var frames [3]nsRect
	for i, kind := range [3]uintptr{
		nsWindowCloseButton, nsWindowMiniaturizeButton, nsWindowZoomButton,
	} {
		buttons[i] = objc.ID(msg(w.ns, s.button, kind))
		if buttons[i] == 0 {
			return
		}
		frames[i] = msgRect(buttons[i], sels.frame)
	}
	bar := objc.ID(msg(buttons[0], s.superview))
	container := objc.ID(msg(bar, s.superview))
	frameView := objc.ID(msg(container, s.superview))
	if frameView == 0 {
		return
	}

	height := max(w.titlebarWant, frames[0].H)
	strip := msgRect(container, sels.frame)
	strip.Y = msgRect(frameView, sels.bounds).H - height
	strip.H = height
	msgSetRect(container, s.setFrame, strip)

	size := msgRect(bar, sels.bounds)
	for i, at := range windowButtonOrigins(size.W, size.H, height, frames) {
		msgSetPoint(buttons[i], s.setFrameOrigin, at)
	}
	w.titlebarMeasured = false // the leading inset follows the buttons

	// The window's frame view keeps the area where the pointer shows the
	// symbols in the buttons, and it does not follow them. Only this
	// private method looks again. updateTrackingAreas, the public one,
	// adds an area with each call and removes none.
	look := s.updateMouseTracking
	if msg(frameView, s.respondsToSelector, uintptr(look))&0xff != 0 {
		msg(frameView, look)
	}
}

// windowButtonOrigins centers the close, minimize and zoom buttons in a
// strip at the top of a title bar view of barW by barH points. The close
// button gets the same space beside it as above it. That is what AppKit
// does at each of its own title bar heights. In a right-to-left app the
// buttons are at the right edge, with the close button outermost.
func windowButtonOrigins(
	barW, barH, strip float64, frames [3]nsRect,
) (at [3]nsPoint) {
	closeAt, zoom := frames[0], frames[2]
	margin := (strip - closeAt.H) / 2
	shift := margin - closeAt.X
	if closeAt.X > zoom.X {
		shift = barW - margin - closeAt.W - closeAt.X
	}
	for i, f := range frames {
		at[i] = nsPoint{X: f.X + shift, Y: barH - (strip+f.H)/2}
	}
	return at
}
