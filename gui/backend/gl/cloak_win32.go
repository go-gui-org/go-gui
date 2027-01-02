//go:build windows && !js

package gl

import (
	"math"

	"github.com/go-gui-org/go-gui/gui"
)

var pDwmFlush = dwmapi.NewProc("DwmFlush")

// dwmwaCloak (DWMWA_CLOAK) hides a window from the desktop while DWM
// still composits its frames (Windows 8+).
const (
	dwmwaCloak = 13

	// maxCloakPresentFailures bounds how many consecutive failed CPU
	// presents keep the startup cloak active before revealing the window
	// anyway, so a permanently failing surface cannot leave it invisible.
	maxCloakPresentFailures = 3

	// darkBgLuminanceCutoff is the linear relative luminance threshold
	// below which a WindowCfg.BgColor pre-sets a dark Win32 titlebar.
	// Black and white text reach equal WCAG contrast near 0.179 (~sRGB 118).
	darkBgLuminanceCutoff = 0.18
)

// setWindowCloaked sets DWMWA_CLOAK on hwnd so DWM keeps the window off
// screen while still compositing its frames. Reports false when DWM is
// unavailable or rejects the attribute.
func setWindowCloaked(hwnd uintptr, cloaked bool) bool {
	if hwnd == 0 || pDwmSetWindowAttribute.Find() != nil {
		return false
	}
	return dwmSetBool(hwnd, dwmwaCloak, cloaked)
}

// dwmFlush waits for DWM to finish compositing the current frame before
// a cloaked startup window is revealed. A var so tests can observe or
// stub the flush without hitting DWM.
var dwmFlush = func() {
	if pDwmFlush.Find() == nil {
		pDwmFlush.Call()
	}
}

// isDarkColor reports whether c is a non-transparent color whose sRGB
// relative luminance is below darkBgLuminanceCutoff (0.18).
func isDarkColor(c gui.Color) bool {
	if c.A == 0 {
		return false
	}
	linear := func(ch uint8) float64 {
		v := float64(ch) / 255.0
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	lum := 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	return lum < darkBgLuminanceCutoff
}

func (b *Backend) presetDarkTitlebar(bg gui.Color) {
	if isDarkColor(bg) {
		if setImmersiveDarkMode(b.plat.hwnd, true) {
			b.plat.titlebarDark = true
		}
	}
}

// cloakForFirstFrame cloaks hwnd via DWMWA_CLOAK before ShowWindow so
// the compositor hides the unrendered surface until the first frame is
// presented.
func (b *Backend) cloakForFirstFrame() {
	if b.plat.hwnd == 0 || b.plat.cloakedForFirstFrame {
		return
	}
	if setWindowCloaked(b.plat.hwnd, true) {
		b.plat.cloakedForFirstFrame = true
		b.plat.firstFrameFailCount = 0
	}
}

// uncloakFirstFrame removes the startup cloak if it is still active.
func (b *Backend) uncloakFirstFrame() {
	if !b.plat.cloakedForFirstFrame {
		return
	}
	b.plat.cloakedForFirstFrame = false
	b.plat.firstFrameFailCount = 0
	if b.plat.hwnd != 0 {
		setWindowCloaked(b.plat.hwnd, false)
	}
}

// handleCloakedPresentFailure keeps the loop retrying after a failed
// CPU present while the startup cloak is active (since FrameFn already
// cleared its dirty flags), and uncloaks after maxCloakPresentFailures
// consecutive failures so the window cannot remain invisible forever.
func (b *Backend) handleCloakedPresentFailure(w *gui.Window) {
	if !b.plat.cloakedForFirstFrame || isIconic(b.plat.hwnd) {
		return
	}
	b.plat.firstFrameFailCount++
	if b.plat.firstFrameFailCount >= maxCloakPresentFailures {
		b.uncloakFirstFrame()
		return
	}
	if w != nil {
		w.InvalidateRender()
	}
}

// stepWin32Frame runs one frame tick for w and presents it when dirty.
// When a cloaked startup window has nothing to draw (FrameFn returns
// false) and is not minimized, it uncloaks directly without flushing
// DWM so a viewless window cannot stay hidden.
func (b *Backend) stepWin32Frame(w *gui.Window) bool {
	if w.FrameFn() {
		b.presentWin32(w)
		// If the first present failed and kept the window cloaked, return
		// false so the loop yields via waitMessage (woken by
		// InvalidateRender / WM_SIZE) instead of tight-spinning through
		// retries under VSyncOff or errLayeredSize.
		return !b.plat.cloakedForFirstFrame
	}
	if b.plat.cloakedForFirstFrame && !isIconic(b.plat.hwnd) {
		b.uncloakFirstFrame()
	}
	return false
}

// repaintOnResizeWin32 repaints live during modal drag-resize. While the
// startup cloak is still active, it defers presentation to the event loop
// so WM_SIZE triggered inside OnInit (e.g. w.Show()) or during initial
// wmWindowOp drain (e.g. Maximize/SetFullscreen) cannot reveal the window
// early.
func (b *Backend) repaintOnResizeWin32(w *gui.Window) {
	if b.plat.cloakedForFirstFrame {
		return
	}
	w.FrameFn()
	b.presentWin32(w)
}
