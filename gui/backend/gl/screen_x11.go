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
	"slices"
	"strconv"

	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/edid"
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

// originMonitor is the index of the monitor that contains at, or -1.
func originMonitor(at image.Point, monitors []image.Rectangle) int {
	return slices.IndexFunc(monitors, at.In)
}

// scalePerMonitor reports whether each monitor can give the window its own
// scale. It answers for the scale the window has now: after a live change of
// Xft.dpi, that stays until the window rescales.
func (p *platformState) scalePerMonitor() bool {
	return p.perMonitorDPI() && !p.scaleFromXft
}

// scaleMonitor is the index of the monitor the window's scale comes from, or
// -1. That is the monitor under the window's corner when the scale was read,
// which is not always the one pickMonitor returns. It does not ask the server:
// the window can be elsewhere before its ConfigureNotify is read.
func (p *platformState) scaleMonitor(monitors []image.Rectangle) int {
	return originMonitor(p.scaleAt, monitors)
}

// noteScaleRead records where the window's scale was just read, and reports
// whether Screens may now give that scale to another entry, or compute the
// others another way, although the scale itself is the same. The test repeats
// the lookup of scaleMonitor on the monitors of the last Screens read, so both
// agree where monitors overlap or the point is on none. It does not use the CRTC:
// after a live layout change, that read can name a monitor the window's CRTC
// never was.
func (p *platformState) noteScaleRead(at image.Point, crtc randr.Crtc,
	fromXft bool) bool {
	changed := fromXft != p.scaleFromXft || !fromXft && originMonitor(at, p.ownerRects) != p.owner
	p.scaleAt, p.curCrtc, p.scaleFromXft = at, crtc, fromXft
	return changed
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
	rects, primary = dropMirrors(rects, primary)
	if len(rects) == 0 {
		return []image.Rectangle{rootRect}, 0
	}
	return rects, primary
}

// dropMirrors removes a monitor with the same bounds as an earlier one:
// mirrored outputs can appear twice. It edits rects in place. When the primary
// one is dropped, the one that stays is primary.
func dropMirrors(rects []image.Rectangle, primary int) ([]image.Rectangle, int) {
	kept, keptPrimary := rects[:0], -1
	for i, r := range rects {
		j := slices.Index(kept, r)
		if j < 0 {
			j = len(kept)
			kept = append(kept, r)
		}
		if i == primary {
			keptPrimary = j
		}
	}
	return kept, keptPrimary
}

// monitorOutput is the output that describes the monitor at rect. dropMirrors
// keeps only rects, so the RandR monitor is found again by its bounds: the
// primary one first, and only one that has an output.
func monitorOutput(infos []randr.MonitorInfo, rect image.Rectangle) (randr.Output, bool) {
	var out randr.Output
	found := false
	for _, m := range infos {
		x, y := int(m.X), int(m.Y)
		if len(m.Outputs) == 0 ||
			image.Rect(x, y, x+int(m.Width), y+int(m.Height)) != rect {
			continue
		}
		if m.Primary {
			return m.Outputs[0], true
		}
		if !found {
			out, found = m.Outputs[0], true
		}
	}
	return out, found
}

// maxEDIDWords is the part of the EDID property that is read, in 4-byte words:
// the 128 bytes of the base block.
const maxEDIDWords = 32

// describeOutput fills the descriptive fields from the output of the monitor
// at rect. An output with no EDID, as on Xvfb or a virtual machine, gives only
// its name.
func (p *platformState) describeOutput(infos []randr.MonitorInfo,
	rect image.Rectangle, s *gui.Screen) {
	out, ok := monitorOutput(infos, rect)
	if !ok {
		return
	}
	// A zero timestamp is CurrentTime.
	info, err := randr.GetOutputInfo(p.conn, out, 0).Reply()
	if err == nil && info != nil {
		s.Connector = edid.Clean(string(info.Name))
	}
	atom := internAtom(p.conn, "EDID")
	if atom == 0 {
		return
	}
	r, err := randr.GetOutputProperty(p.conn, out, atom, xproto.AtomAny,
		0, maxEDIDWords, false, false).Reply()
	if err != nil || r == nil || r.Format != 8 {
		return
	}
	if e, ok := edid.Parse(r.Data); ok {
		s.Name, s.Maker, s.Model, s.Serial = e.Name, e.Maker, e.Model, e.Serial
	}
}

// monitorRects lists the monitors. RandR 1.5 has the list; an older server, or
// none, is one monitor the size of the root window. infos is the RandR list,
// which monitorOutput searches.
func (p *platformState) monitorRects(rootRect image.Rectangle) (
	rects []image.Rectangle, primary int, infos []randr.MonitorInfo) {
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
	rects, primary = monitorList(infos, rootRect)
	return rects, primary, infos
}

// workAreaSource is what the root window says about work areas, read once
// for all monitors.
type workAreaSource struct {
	p       *platformState
	gtk     []uint32
	struts  [][]uint32
	netArea []uint32
	desktop uint32
	// haveStruts is set once the struts were read.
	haveStruts bool
}

func (p *platformState) workAreaSource(monitors int) workAreaSource {
	src := workAreaSource{p: p}
	if c := p.cardinals(p.root, "_NET_CURRENT_DESKTOP",
		xproto.AtomCardinal, 0, 1); len(c) == 1 && c[0] < maxX11Desktops {
		src.desktop = c[0]
	}
	src.gtk = p.cardinals(p.root, gtkWorkAreasName(src.desktop),
		xproto.AtomCardinal, 0, 4*maxX11WorkAreas)
	// _NET_WORKAREA is one rect for the whole screen, so it says nothing
	// about one of several monitors.
	if monitors == 1 {
		src.netArea = p.cardinals(p.root, "_NET_WORKAREA",
			xproto.AtomCardinal, 4*src.desktop, 4)
	}
	return src
}

func gtkWorkAreasName(desktop uint32) string {
	return "_GTK_WORKAREAS_D" + strconv.FormatUint(uint64(desktop), 10)
}

// area is mon without the panels, from the first source that answers:
// _GTK_WORKAREAS_D<desktop> (per monitor), _NET_WORKAREA, the struts, then mon
// itself. The struts cost one request per window, so they are read only when
// a monitor needs them.
func (s *workAreaSource) area(mon image.Rectangle, root image.Point) image.Rectangle {
	if r, ok := gtkWorkArea(s.gtk, mon); ok {
		return r.Intersect(mon)
	}
	if r, ok := cardRect(s.netArea); ok {
		if wa := r.Intersect(mon); !wa.Empty() {
			return wa
		}
	}
	if !s.haveStruts {
		s.struts, s.haveStruts = s.p.clientStruts(s.desktop), true
	}
	return applyStruts(mon, root, s.struts)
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

// WindowScreen reports the monitor the window is mostly on. A Wayland client
// does not know where its window is, so there it is a monitor the window is
// on (wayland_screen_linux.go).
func (n *nativePlatform) WindowScreen() (gui.Screen, bool) {
	p := n.plat()
	if p.wl != nil {
		return p.wl.screen()
	}
	if p.conn == nil {
		return gui.Screen{}, false
	}
	root, ok := p.rootSize()
	if !ok {
		return gui.Screen{}, false
	}
	win, ok := p.windowRect()
	if !ok {
		return gui.Screen{}, false
	}
	monitors, primary, infos := p.monitorRects(image.Rectangle{Max: root})
	i := pickMonitor(win, monitors)
	src := p.workAreaSource(len(monitors))
	// The factor that sizes the window: Xft.dpi, else the RandR DPI
	// (pickDPIScale).
	s := x11Screen(&src, monitors[i], root, i == primary, p.dpiScale())
	p.describeOutput(infos, monitors[i], &s)
	return s, true
}

func x11Screen(src *workAreaSource, mon image.Rectangle, root image.Point,
	primary bool, scale float32) gui.Screen {
	return gui.Screen{
		Bounds:       mon,
		WorkArea:     src.area(mon, root),
		DesktopScale: scale,
		Primary:      primary,
	}
}

// windowRect is the client area in root coordinates.
func (p *platformState) windowRect() (image.Rectangle, bool) {
	t, err := xproto.TranslateCoordinates(p.conn, p.window, p.root, 0, 0).Reply()
	if err != nil || t == nil {
		return image.Rectangle{}, false
	}
	// The size is asked for too: physW and physH change only when the
	// ConfigureNotify is read, so they can lag behind the origin above.
	g, err := xproto.GetGeometry(p.conn, xproto.Drawable(p.window)).Reply()
	if err != nil || g == nil {
		return image.Rectangle{}, false
	}
	x, y := int(t.DstX), int(t.DstY)
	return image.Rect(x, y, x+int(g.Width), y+int(g.Height)), true
}

// x11ScreenScale is DesktopScale for monitor i. own is the monitor that set the
// window's scale (scaleMonitor), or -1. That one keeps the window's scale: the
// window draws at it until a move, also after Xft.dpi changed. So at rest on one
// monitor, its entry equals WindowScreen. at reads the scale a window takes on
// monitor i, and is used only where each monitor can have its own.
func x11ScreenScale(i, own int, window float32, perMonitor bool,
	at func() float32) float32 {
	if i == own || !perMonitor {
		return window
	}
	return at()
}

// rootSize asks for the size of the root window. The setup data holds the size
// at connect time; a monitor plugged in since then changes it.
func (p *platformState) rootSize() (image.Point, bool) {
	g, err := xproto.GetGeometry(p.conn, xproto.Drawable(p.root)).Reply()
	if err != nil || g == nil {
		return image.Point{}, false
	}
	return image.Pt(int(g.Width), int(g.Height)), true
}

// WindowScreens lists all monitors. On X11, where the window's scale
// comes from the RandR DPI, each other monitor has the scale a window takes
// there. With Xft.dpi all have the window's scale.
func (n *nativePlatform) WindowScreens() []gui.Screen {
	p := n.plat()
	if p.wl != nil {
		return p.wl.screens()
	}
	if p.conn == nil {
		return nil
	}
	root, ok := p.rootSize()
	if !ok {
		return nil
	}
	monitors, primary, infos := p.monitorRects(image.Rectangle{Max: root})
	own := p.scaleMonitor(monitors)
	p.ownerRects, p.owner = monitors, own
	src := p.workAreaSource(len(monitors))
	list := make([]gui.Screen, len(monitors))
	for i, m := range monitors {
		scale := x11ScreenScale(i, own, p.dpiScale(), p.scalePerMonitor(),
			func() float32 {
				c := m.Min.Add(m.Max).Div(2)
				return randrOnlyScale(p.conn, p.root, int32(c.X), int32(c.Y))
			})
		list[i] = x11Screen(&src, m, root, i == primary, scale)
		p.describeOutput(infos, m, &list[i])
	}
	return list
}

// x11ScreenAtoms are the root window properties that change the monitor list.
type x11ScreenAtoms struct {
	workArea, currentDesktop, gtkWorkAreas xproto.Atom
}

func (a x11ScreenAtoms) signals(atom xproto.Atom) bool {
	return atom != 0 && (atom == a.workArea || atom == a.currentDesktop ||
		atom == a.gtkWorkAreas)
}

// watchScreens asks for the events that can change the monitor list. The event
// mask is per client, so it takes nothing from the window manager.
func (p *platformState) watchScreens() {
	p.screenAtoms.workArea = internAtom(p.conn, "_NET_WORKAREA")
	p.screenAtoms.currentDesktop = internAtom(p.conn, "_NET_CURRENT_DESKTOP")
	p.internGTKWorkAreas()
	xproto.ChangeWindowAttributes(p.conn, p.root, xproto.CwEventMask,
		[]uint32{xproto.EventMaskPropertyChange | xproto.EventMaskStructureNotify})
	if p.haveRandr {
		randr.SelectInput(p.conn, p.root, randr.NotifyMaskScreenChange)
	}
}

// internGTKWorkAreas finds the atom of the current desktop's work areas.
func (p *platformState) internGTKWorkAreas() {
	var desktop uint32
	if c := p.cardinals(p.root, "_NET_CURRENT_DESKTOP",
		xproto.AtomCardinal, 0, 1); len(c) == 1 && c[0] < maxX11Desktops {
		desktop = c[0]
	}
	p.screenAtoms.gtkWorkAreas = internAtom(p.conn, gtkWorkAreasName(desktop))
}

// rootPropertyChanged signals gui when a work area property changed.
func (b *Backend) rootPropertyChanged(atom xproto.Atom) {
	if !b.plat.screenAtoms.signals(atom) {
		return
	}
	if atom == b.plat.screenAtoms.currentDesktop {
		b.plat.internGTKWorkAreas()
	}
	gui.DispatchScreensChanged(b.plat.w)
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
