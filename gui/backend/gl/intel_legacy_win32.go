//go:build windows && !js

package gl

import (
	"log"

	"github.com/go-gui-org/go-gui/gui"
)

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
func (b *Backend) dropThickFrameForDriver() {
	if !b.plat.frameless || b.plat.fixedSize || !driverShiftsFramelessFunc() {
		return
	}
	hwnd := b.plat.hwnd
	style, _, _ := pGetWindowLongPtrW.Call(hwnd, gwlStyle)
	pSetWindowLongPtrW.Call(hwnd, gwlStyle, style&^uintptr(wsThickFrame))
	pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, titlebarRepaintFlags)
	if gui.DebugEnabled() {
		log.Printf("gl: old Intel driver: frameless window has no " +
			"WS_THICKFRAME, so no Aero snap or drop shadow")
	}
}
