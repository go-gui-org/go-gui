//go:build darwin && arm64 && !ios

package metal

// The title bar strip of a DecorationHiddenTitlebar window. Main-thread
// only. See window_darwin.go.

import (
	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// nsWindowZoomButton is NSWindowZoomButton, the third traffic light.
const nsWindowZoomButton = 2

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
// The strip changes only with fullscreen, but the asks do not:
// clientResizeHook reads it on every pointer event and WindowControls on
// every rebuild. The measurement is therefore cached on the window, and
// entering fullscreen drops it. Main-thread only.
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
