//go:build linux && !js && !android

package gl

import (
	"unsafe"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
)

// X11 has no decoration property of its own. Every mainstream window
// manager still reads the Motif hints CDE left behind, so that is how a
// client asks for an undecorated frame.
const (
	// mwmHintsDecorations marks the decorations field as meaningful.
	mwmHintsDecorations = 1 << 1
	// mwmDecorNone asks for no decorations at all.
	mwmDecorNone = 0
	// netMoveResizeMove is the _NET_WM_MOVERESIZE direction for a move.
	// Directions 0..7 are the edges and corners and match WindowEdge.
	netMoveResizeMove = 8
	// netMoveResizeSourceApp marks the request as coming from a normal
	// application rather than a pager.
	netMoveResizeSourceApp = 1
)

// motifHintsUndecorated builds the _MOTIF_WM_HINTS payload that strips
// the frame. The property is five CARDINALs: flags, functions,
// decorations, input mode, status.
func motifHintsUndecorated() []uint32 {
	return []uint32{mwmHintsDecorations, 0, mwmDecorNone, 0, 0}
}

// wantsNoFrame reports whether a decoration asks for the window manager's
// frame to go. DecorationHiddenTitlebar does too: X11 cannot draw the
// content under a title bar and keep its buttons, so the frame goes and the
// app draws its own controls (gui.WindowControls) and resizes from the edges
// (TitlebarArea.ClientResize).
func wantsNoFrame(d gui.WindowDecoration) bool {
	return d == gui.DecorationNone || d == gui.DecorationHiddenTitlebar
}

// setWindowDecorations applies cfg.Decorations to a freshly created,
// not-yet-mapped window.
//
// The hints have to be in place before MapWindow — a window manager
// reads them when it reparents, and several ignore a later change.
func setWindowDecorations(conn *xgb.Conn, win xproto.Window, d gui.WindowDecoration) {
	if !wantsNoFrame(d) {
		return
	}
	atom := internAtom(conn, "_MOTIF_WM_HINTS")
	if atom == 0 {
		return
	}
	hints := motifHintsUndecorated()
	// The property's type is the atom itself, and its values are in the
	// client's byte order — the same local-connection assumption
	// setWindowIcon makes for _NET_WM_ICON.
	xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
		atom, atom, 32, uint32(len(hints)),
		unsafe.Slice((*byte)(unsafe.Pointer(&hints[0])), len(hints)*4))
}

// StartWindowDrag asks the window manager to run its own move loop,
// which keeps the WM's snapping and edge tiling working instead of
// fighting them with client-side ConfigureWindow calls.
func (n *nativePlatform) StartWindowDrag() {
	n.b.plat.startMoveResize(netMoveResizeMove)
}

// StartWindowResize asks the window manager to run its own resize loop
// for one edge or corner. WindowEdge values are the protocol's own
// direction codes, so no mapping table is needed.
func (n *nativePlatform) StartWindowResize(edge gui.WindowEdge) {
	if edge > gui.EdgeLeft {
		return
	}
	n.b.plat.startMoveResize(uint32(edge))
}

// TitlebarDark asks for a dark or light window frame. On Wayland the
// backend draws the frame through libdecor, and its GTK plugin can switch
// (wlWindow.titlebarDark). On X11 the window manager draws the frame and
// this does nothing: GNOME's frames ignore the _GTK_THEME_VARIANT hint
// since mutter 44 (docs/specs/system-appearance.md).
func (n *nativePlatform) TitlebarDark(dark bool) {
	if n.b != nil && n.b.plat.wl != nil {
		n.b.plat.wl.titlebarDark(dark)
	}
}

// ShowWindow maps a hidden window and raises it above its siblings
// (issue #779). MapWindow alone can leave the window under its old
// position in the stacking order, so a ConfigureWindow raise follows.
func (n *nativePlatform) ShowWindow() {
	if n.b != nil && n.b.plat.wl != nil {
		// Wayland: a window is never unmapped (CanHideWindow), so
		// showing it means bringing it to the front.
		n.b.plat.wl.activate()
		return
	}
	if n.b == nil || n.b.plat.conn == nil || n.b.plat.window == 0 {
		return
	}
	xproto.MapWindow(n.b.plat.conn, n.b.plat.window)
	xproto.ConfigureWindow(n.b.plat.conn, n.b.plat.window,
		xproto.ConfigWindowStackMode, []uint32{xproto.StackModeAbove})
}

// HideWindow unmaps the window without destroying it, so a tray menu
// can bring it back with ShowWindow.
func (n *nativePlatform) HideWindow() {
	if n.b == nil || n.b.plat.conn == nil || n.b.plat.window == 0 {
		return
	}
	xproto.UnmapWindow(n.b.plat.conn, n.b.plat.window)
}

// CanHideWindow tells gui whether Hide can take the window off the
// screen. On Wayland it cannot yet (docs/specs/wayland-backend.md), so
// Window.Hide does nothing there and IsVisible stays true (issue
// #1170). X11 unmaps the window.
func (n *nativePlatform) CanHideWindow() bool {
	return n.b == nil || n.b.plat.wl == nil
}

// startMoveResize sends _NET_WM_MOVERESIZE for the last button press.
// The press left an implicit pointer grab on the app, so the grab is
// released first or the window manager never sees the drag.
func (p *platformState) startMoveResize(direction uint32) {
	if p.wl != nil {
		p.wl.moveResize(direction)
		return
	}
	if p.conn == nil || !p.havePress {
		return
	}
	atom := internAtom(p.conn, "_NET_WM_MOVERESIZE")
	if atom == 0 {
		return
	}
	xproto.UngrabPointer(p.conn, xproto.TimeCurrentTime)
	p.sendWMMessage(atom, []uint32{
		uint32(int32(p.pressRootX)),
		uint32(int32(p.pressRootY)),
		direction,
		uint32(p.pressButton),
		netMoveResizeSourceApp,
	})
	// The gesture is now the WM's, so the next press has to re-arm it.
	p.havePress = false
}

// TitlebarArea reports the strip a DecorationHiddenTitlebar window leaves
// for the app's header. With the frame gone there are no OS controls, so
// the app draws them with gui.WindowControls, and gui resizes from the
// window edges. The height has no native metric to read, so
// Window.TitlebarArea fills in the gui default.
func (n *nativePlatform) TitlebarArea() gui.TitlebarArea {
	if n.b == nil || !n.b.plat.hiddenTitlebar {
		return gui.TitlebarArea{}
	}
	return gui.TitlebarArea{ClientResize: true}
}
