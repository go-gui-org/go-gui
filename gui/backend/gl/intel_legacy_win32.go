//go:build windows && !js

package gl

import "sync/atomic"

// oldDriverLogged limits New's old-driver line to one per process.
var oldDriverLogged atomic.Bool

// driverShiftsFramelessFunc reads the current context's driver. It is the
// seam a test overrides, since CI has no old Intel driver.
var driverShiftsFramelessFunc = func() bool {
	version, renderer, ok := glStrings()
	return ok && oldIntelGLDriver(renderer, version)
}

// dropThickFrameForDriver takes WS_THICKFRAME off a resizable frameless GL
// window on a driver that would shift its picture (oldIntelGLDriver). The
// window loses what the style gives, Aero snap and the drop shadow, on those
// machines only. It runs with the context current and before New reads the
// client size. The window is registered, so routeMessage answers the frame
// change's WM_NCCALCSIZE and the client area stays the whole window.
//
// The result says whether the style was dropped. New logs it only after GL
// initialization: a log writer is app code, and one that opens a window would
// leave that window's context current while this one builds its resources.
func (b *Backend) dropThickFrameForDriver() bool {
	if !b.plat.frameless || b.plat.fixedSize || !driverShiftsFramelessFunc() {
		return false
	}
	hwnd := b.plat.hwnd
	style, _, _ := pGetWindowLongPtrW.Call(hwnd, gwlStyle)
	pSetWindowLongPtrW.Call(hwnd, gwlStyle, style&^uintptr(wsThickFrame))
	pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, titlebarRepaintFlags)
	return true
}
