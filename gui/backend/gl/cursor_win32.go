//go:build windows && !js

package gl

// cursor_win32.go — the system cursors behind gui's MouseCursor set,
// loaded once per window and selected by the frame loop.

import (
	"github.com/go-gui-org/go-gui/gui"
)

var (
	pLoadCursorW = user32.NewProc("LoadCursorW")
	pSetCursor   = user32.NewProc("SetCursor")
)

// idc* are the IDC_* stock cursor ids.
const (
	idcArrow    = 32512
	idcIBeam    = 32513
	idcCross    = 32515
	idcSizeNWSE = 32642
	idcSizeNESW = 32643
	idcSizeWE   = 32644
	idcSizeNS   = 32645
	idcSizeAll  = 32646
	idcNo       = 32648
	idcHand     = 32649
)

// setCursor selects the loaded handle for mc. A cursor the platform did
// not name stays 0 and is skipped. The selection applies when the
// pointer is in the client area or the window is capturing; outside it
// WM_SETCURSOR and the WM_NCHITTEST answer own the shape.
func (p *platformState) setCursor(mc gui.MouseCursor) {
	if int(mc) >= len(p.cursors) {
		return
	}
	c := p.cursors[mc]
	if c == 0 {
		return
	}
	p.curCursor = c
	if p.cursorInClient || p.capturing {
		pSetCursor.Call(c)
	}
}

// loadCursors fills p.cursors with the stock shapes.
func loadCursors(p *platformState) {
	ld := func(id uintptr) uintptr {
		h, _, _ := pLoadCursorW.Call(0, id)
		return h
	}
	p.cursors[gui.CursorDefault] = ld(idcArrow)
	p.cursors[gui.CursorArrow] = ld(idcArrow)
	p.cursors[gui.CursorIBeam] = ld(idcIBeam)
	p.cursors[gui.CursorCrosshair] = ld(idcCross)
	p.cursors[gui.CursorPointingHand] = ld(idcHand)
	p.cursors[gui.CursorResizeEW] = ld(idcSizeWE)
	p.cursors[gui.CursorResizeNS] = ld(idcSizeNS)
	p.cursors[gui.CursorResizeNWSE] = ld(idcSizeNWSE)
	p.cursors[gui.CursorResizeNESW] = ld(idcSizeNESW)
	p.cursors[gui.CursorResizeAll] = ld(idcSizeAll)
	p.cursors[gui.CursorNotAllowed] = ld(idcNo)
	// No open-hand stock cursor exists; IDC_HAND is the pointing
	// hand and would promise a link. Arrow is the honest fallback.
	p.cursors[gui.CursorGrab] = ld(idcArrow)
	p.cursors[gui.CursorGrabbing] = ld(idcArrow)
}
