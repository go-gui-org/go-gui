//go:build linux && !js && !android

package gl

// The monitor around a window and the window's frame on X11 (issue #1417,
// docs/specs/screen-information.md). All values are root-window pixels, the
// space Window.Position reports.
//
// X11 has no call for a monitor's work area. The window manager publishes it,
// or the panels publish what they reserve, in properties that any client can
// write. So every read is capped, every value is range-checked, and the
// arithmetic is done in int.

import (
	"encoding/binary"
	"image"
	"strconv"

	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	// maxX11Dim is the largest coordinate or length accepted from a
	// property. X coordinates are 16 bits.
	maxX11Dim = 1 << 16
	// maxX11Desktops caps the current-desktop number.
	maxX11Desktops = 1 << 10
	// maxX11Clients caps the windows asked for a strut.
	maxX11Clients = 1 << 10
	// maxX11WorkAreas caps the rects read from _GTK_WORKAREAS_D<n>.
	maxX11WorkAreas = 64
	// strutCards is the length of _NET_WM_STRUT_PARTIAL.
	strutCards = 12
	// allDesktops is the _NET_WM_DESKTOP value of a window that is on every
	// desktop.
	allDesktops = 0xFFFFFFFF
)

// x11Cards decodes a CARDINAL property value, in the client's byte order as
// for every local-connection property here. A trailing part word is dropped.
func x11Cards(value []byte) []uint32 {
	out := make([]uint32, len(value)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(value[i*4:])
	}
	return out
}

// cardRect reads x, y, width, height. ok is false for an empty rect and for
// a value no screen can hold.
func cardRect(c []uint32) (image.Rectangle, bool) {
	if len(c) < 4 {
		return image.Rectangle{}, false
	}
	x, y := int(int32(c[0])), int(int32(c[1]))
	if x < -maxX11Dim || x > maxX11Dim || y < -maxX11Dim || y > maxX11Dim ||
		c[2] == 0 || c[2] > maxX11Dim || c[3] == 0 || c[3] > maxX11Dim {
		return image.Rectangle{}, false
	}
	return image.Rect(x, y, x+int(c[2]), y+int(c[3])), true
}

// overlapArea is in int64: two full-size rects overflow a 32-bit int.
func overlapArea(a, b image.Rectangle) int64 {
	r := a.Intersect(b)
	return int64(r.Dx()) * int64(r.Dy())
}

// pickMonitor returns the index of the monitor win is mostly on, or the
// nearest one when it is on none, as MonitorFromWindow does on Windows. -1
// for an empty list.
func pickMonitor(win image.Rectangle, monitors []image.Rectangle) int {
	best, bestArea, bestDist := -1, int64(0), int64(0)
	for i, m := range monitors {
		area := overlapArea(win, m)
		// The gap on each axis, zero where the spans meet.
		dx := int64(max(m.Min.X-win.Max.X, win.Min.X-m.Max.X, 0))
		dy := int64(max(m.Min.Y-win.Max.Y, win.Min.Y-m.Max.Y, 0))
		dist := dx*dx + dy*dy
		if best < 0 || area > bestArea || area == bestArea && dist < bestDist {
			best, bestArea, bestDist = i, area, dist
		}
	}
	return best
}

// gtkWorkArea picks from a _GTK_WORKAREAS_D<n> value, one rect per monitor,
// the one that overlaps mon the most.
func gtkWorkArea(cards []uint32, mon image.Rectangle) (image.Rectangle, bool) {
	var best image.Rectangle
	var bestArea int64
	for ; len(cards) >= 4; cards = cards[4:] {
		r, ok := cardRect(cards)
		if !ok {
			continue
		}
		if area := overlapArea(r, mon); area > bestArea {
			best, bestArea = r, area
		}
	}
	return best, bestArea > 0
}

// applyStruts takes from mon what the _NET_WM_STRUT_PARTIAL values reserve.
// A strut is measured from an edge of the root window, not of the monitor, so
// a panel on an inner monitor edge reaches across the monitors before it. A
// strut that would cover the whole of mon is one of those, or is wrong, and
// is ignored.
func applyStruts(mon image.Rectangle, root image.Point, struts [][]uint32) image.Rectangle {
	wa := mon
	for _, s := range struts {
		if len(s) < strutCards {
			continue
		}
		var v [strutCards]int
		ok := true
		for i := range v {
			ok = ok && s[i] <= maxX11Dim
			v[i] = int(s[i])
		}
		if !ok {
			continue
		}
		left, right, top, bottom := v[0], v[1], v[2], v[3]
		// The start and end coordinates are inclusive.
		if left > 0 && left < mon.Max.X &&
			image.Rect(0, v[4], left, v[5]+1).Overlaps(mon) {
			wa.Min.X = max(wa.Min.X, left)
		}
		if edge := root.X - right; right > 0 && edge > mon.Min.X &&
			image.Rect(edge, v[6], root.X, v[7]+1).Overlaps(mon) {
			wa.Max.X = min(wa.Max.X, edge)
		}
		if top > 0 && top < mon.Max.Y &&
			image.Rect(v[8], 0, v[9]+1, top).Overlaps(mon) {
			wa.Min.Y = max(wa.Min.Y, top)
		}
		if edge := root.Y - bottom; bottom > 0 && edge > mon.Min.Y &&
			image.Rect(v[10], edge, v[11]+1, root.Y).Overlaps(mon) {
			wa.Max.Y = min(wa.Max.Y, edge)
		}
	}
	// Opposing struts can cross. Test the fields: Rectangle methods assume
	// Min <= Max.
	if wa.Min.X >= wa.Max.X || wa.Min.Y >= wa.Max.Y {
		return mon
	}
	return wa
}

// onDesktop reports whether a window with this _NET_WM_DESKTOP value is on
// desktop. A window that does not say counts, because a panel under a bare
// window manager often sets no desktop.
func onDesktop(cards []uint32, desktop uint32) bool {
	return len(cards) == 0 || cards[0] == desktop || cards[0] == allDesktops
}

// cardinals reads up to length words of a property, or nil.
func (p *platformState) cardinals(win xproto.Window, name string, typ xproto.Atom, offset, length uint32) []uint32 {
	atom := internAtom(p.conn, name)
	if atom == 0 {
		return nil
	}
	r, err := xproto.GetProperty(p.conn, false, win, atom, typ, offset, length).Reply()
	if err != nil || r == nil || r.Format != 32 {
		return nil
	}
	return x11Cards(r.Value)
}

// monitorList turns the RandR monitors into rects. primary is the index of the
// one marked primary, or -1: a bare window manager often marks none, and then
// no monitor may claim to be it. With no usable monitor the root window is the
// one monitor, and so the primary one.
func monitorList(infos []randr.MonitorInfo, rootRect image.Rectangle) (rects []image.Rectangle, primary int) {
	primary = -1
	for _, m := range infos {
		if m.Width == 0 || m.Height == 0 {
			continue
		}
		if m.Primary {
			primary = len(rects)
		}
		x, y := int(m.X), int(m.Y)
		rects = append(rects,
			image.Rect(x, y, x+int(m.Width), y+int(m.Height)))
	}
	if len(rects) == 0 {
		return []image.Rectangle{rootRect}, 0
	}
	return rects, primary
}

// monitorRects lists the monitors. RandR 1.5 has the list; an older server, or
// none, is one monitor the size of the root window.
func (p *platformState) monitorRects(rootRect image.Rectangle) ([]image.Rectangle, int) {
	var infos []randr.MonitorInfo
	if p.haveRandr {
		// randr.Init does not negotiate the version, and GetMonitors is a
		// protocol error until the client has asked for 1.5.
		v, err := randr.QueryVersion(p.conn, 1, 5).Reply()
		if err == nil && v != nil &&
			(v.MajorVersion > 1 || v.MajorVersion == 1 && v.MinorVersion >= 5) {
			r, err := randr.GetMonitors(p.conn, p.root, true).Reply()
			if err == nil && r != nil {
				infos = r.Monitors
			}
		}
	}
	return monitorList(infos, rootRect)
}

// workArea is mon without the panels, from the first source that answers:
// _GTK_WORKAREAS_D<desktop> (per monitor), _NET_WORKAREA (one rect for the
// whole screen, so only with one monitor), the struts, then mon itself.
func (p *platformState) workArea(mon image.Rectangle, root image.Point, monitors int) image.Rectangle {
	var desktop uint32
	if c := p.cardinals(p.root, "_NET_CURRENT_DESKTOP",
		xproto.AtomCardinal, 0, 1); len(c) == 1 && c[0] < maxX11Desktops {
		desktop = c[0]
	}
	gtk := p.cardinals(p.root, "_GTK_WORKAREAS_D"+strconv.FormatUint(uint64(desktop), 10),
		xproto.AtomCardinal, 0, 4*maxX11WorkAreas)
	if r, ok := gtkWorkArea(gtk, mon); ok {
		return r.Intersect(mon)
	}
	if monitors == 1 {
		if r, ok := cardRect(p.cardinals(p.root, "_NET_WORKAREA",
			xproto.AtomCardinal, 4*desktop, 4)); ok {
			if wa := r.Intersect(mon); !wa.Empty() {
				return wa
			}
		}
	}
	return applyStruts(mon, root, p.clientStruts(desktop))
}

// clientStruts reads the struts of the listed windows that are on desktop.
// _NET_CLIENT_LIST holds the windows of every desktop, and a work area belongs
// to one. The requests go out together, so a busy desktop costs one round trip,
// not one per window.
func (p *platformState) clientStruts(desktop uint32) [][]uint32 {
	clients := p.cardinals(p.root, "_NET_CLIENT_LIST",
		xproto.AtomWindow, 0, maxX11Clients)
	strutAtom := internAtom(p.conn, "_NET_WM_STRUT_PARTIAL")
	if strutAtom == 0 {
		return nil
	}
	// Zero when the atom cannot be read: then every window counts.
	desktopAtom := internAtom(p.conn, "_NET_WM_DESKTOP")
	strutCookies := make([]xproto.GetPropertyCookie, len(clients))
	desktopCookies := make([]xproto.GetPropertyCookie, len(clients))
	for i, win := range clients {
		strutCookies[i] = xproto.GetProperty(p.conn, false, xproto.Window(win),
			strutAtom, xproto.AtomCardinal, 0, strutCards)
		if desktopAtom != 0 {
			desktopCookies[i] = xproto.GetProperty(p.conn, false,
				xproto.Window(win), desktopAtom, xproto.AtomCardinal, 0, 1)
		}
	}
	var struts [][]uint32
	for i := range clients {
		// A window can close between the list and the reads.
		r, err := strutCookies[i].Reply()
		var on []uint32
		if desktopAtom != 0 {
			d, derr := desktopCookies[i].Reply()
			if derr == nil && d != nil && d.Format == 32 {
				on = x11Cards(d.Value)
			}
		}
		if err != nil || r == nil || r.Format != 32 ||
			len(r.Value) < 4*strutCards || !onDesktop(on, desktop) {
			continue
		}
		struts = append(struts, x11Cards(r.Value))
	}
	return struts
}

// WindowScreen reports the monitor the window is mostly on. ok is false on
// Wayland, where a client does not know where its window is.
func (n *nativePlatform) WindowScreen() (gui.Screen, bool) {
	p := n.plat()
	if p.wl != nil || p.conn == nil {
		return gui.Screen{}, false
	}
	t, err := xproto.TranslateCoordinates(p.conn, p.window, p.root, 0, 0).Reply()
	if err != nil || t == nil {
		return gui.Screen{}, false
	}
	// The setup data holds the size at connect time; a monitor plugged in
	// since then changes it.
	g, err := xproto.GetGeometry(p.conn, xproto.Drawable(p.root)).Reply()
	if err != nil || g == nil {
		return gui.Screen{}, false
	}
	// The client size is asked for too: physW and physH change only when the
	// ConfigureNotify is read, so they can lag behind the origin above.
	wg, err := xproto.GetGeometry(p.conn, xproto.Drawable(p.window)).Reply()
	if err != nil || wg == nil {
		return gui.Screen{}, false
	}
	root := image.Pt(int(g.Width), int(g.Height))
	monitors, primary := p.monitorRects(image.Rectangle{Max: root})
	x, y := int(t.DstX), int(t.DstY)
	i := pickMonitor(image.Rect(x, y, x+int(wg.Width), y+int(wg.Height)), monitors)
	return gui.Screen{
		Bounds:   monitors[i],
		WorkArea: p.workArea(monitors[i], root, len(monitors)),
		// The factor that sizes the window: Xft.dpi, else the RandR DPI
		// (pickDPIScale).
		DesktopScale: p.dpiScale(),
		Primary:      i == primary,
	}, true
}

// WindowFrameInsets reports _NET_FRAME_EXTENTS. A window that asked for no
// frame reads as zeros when the window manager says nothing.
func (n *nativePlatform) WindowFrameInsets() (gui.Insets, bool) {
	p := n.plat()
	if p.wl != nil || p.conn == nil || p.iconified() {
		return gui.Insets{}, false
	}
	in, ok := p.frameExtents()
	return in, ok || p.noFrame
}
