//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"image"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
)

// Monitors on Wayland (#1417, docs/specs/screen-information.md).
//
// wl_output describes a monitor, and xdg-output gives its rect in the
// compositor's logical space, the space window sizes are in. So DesktopScale
// is 1. No protocol gives a work area or a primary monitor. Without an
// xdg-output manager no output has a rect, and none is listed.

// maxOutputText caps a text from the compositor, in bytes.
const maxOutputText = 128

// wlOutputInfo is what an output says about its monitor. The texts are
// cleaned when they arrive.
type wlOutputInfo struct {
	wlRect      // logical rect
	maker       string
	model       string
	name        string
	description string
}

// wlRect is a logical position and size as the compositor sends them.
type wlRect struct{ x, y, w, h int32 }

// bounds is the logical rect. ok is false until a size arrived, and for a
// rect no real monitor has.
func (i *wlOutputInfo) bounds() (image.Rectangle, bool) {
	in := func(v, lo int32) bool { return v >= lo && v <= maxX11Dim }
	if !in(i.w, 1) || !in(i.h, 1) || !in(i.x, -maxX11Dim) || !in(i.y, -maxX11Dim) {
		return image.Rectangle{}, false
	}
	x, y := int(i.x), int(i.y)
	return image.Rect(x, y, x+int(i.w), y+int(i.h)), true
}

func (d *wlDisplay) outputGeometry(o *wlOutput, vendor, model string) {
	o.next.maker, o.next.model = pnpMaker(vendor), cleanOutputText(model)
	d.outputEvent(o)
}

func (d *wlDisplay) outputName(o *wlOutput, s string) {
	o.next.name = cleanOutputText(s)
	d.outputEvent(o)
}

func (d *wlDisplay) outputDescription(o *wlOutput, s string) {
	o.next.description = cleanOutputText(s)
	d.outputEvent(o)
}

// xdgName and xdgDescription handle the deprecated xdg-output pair. From
// wl_output v4 the same texts arrive on the wl_output, and those are used.
func (d *wlDisplay) xdgName(o *wlOutput, s string) {
	if o.version < 4 {
		d.outputName(o, s)
	}
}

func (d *wlDisplay) xdgDescription(o *wlOutput, s string) {
	if o.version < 4 {
		d.outputDescription(o, s)
	}
}

func (d *wlDisplay) xdgPosition(o *wlOutput, x, y int32) {
	o.xdgRect.x, o.xdgRect.y = x, y
	d.xdgRectEvent(o)
}

func (d *wlDisplay) xdgSize(o *wlOutput, w, h int32) {
	o.xdgRect.w, o.xdgRect.h = w, h
	d.xdgRectEvent(o)
}

// xdgRectEvent stages a new rect. From manager v3 it joins the wl_output
// batch. Below v3 it waits for xdgDone, so that a wl_output.done in between
// cannot publish a position without its size.
func (d *wlDisplay) xdgRectEvent(o *wlOutput) {
	if o.xdgVersion >= 3 {
		o.next.wlRect = o.xdgRect
		d.outputEvent(o)
	}
}

// xdgDone ends a batch for a manager below v3. From v3 the compositor ends it
// with wl_output.done.
func (d *wlDisplay) xdgDone(o *wlOutput) {
	if o.xdgVersion < 3 {
		o.next.wlRect = o.xdgRect
		d.applyOutputInfo(o)
	}
}

// outputEvent applies at once on wl_output v1, which has no done.
func (d *wlDisplay) outputEvent(o *wlOutput) {
	if o.version < 2 {
		d.applyOutputInfo(o)
	}
}

func (d *wlDisplay) applyOutputInfo(o *wlOutput) {
	if o.info == o.next {
		return
	}
	d.changeOutputs(func() { o.info = o.next })
	d.screensChanged()
}

// screensChanged tells every window that the monitors may have changed. gui
// compares the lists and merges a burst of calls.
func (d *wlDisplay) screensChanged() {
	for _, b := range d.wins {
		gui.DispatchScreensChanged(b.plat.w)
	}
}

// screens lists the monitors in the order of their registry global names.
// Mirrored outputs have equal rects and are one entry, the first one's.
func (d *wlDisplay) screens() []gui.Screen {
	var list []gui.Screen
	for _, name := range slices.Sorted(maps.Keys(d.outputs)) {
		info := &d.outputs[name].info
		r, ok := info.bounds()
		if !ok || slices.ContainsFunc(list,
			func(s gui.Screen) bool { return s.Bounds == r }) {
			continue
		}
		label := info.description
		if label == "" {
			label = info.model
		}
		list = append(list, gui.Screen{
			Bounds:       r,
			DesktopScale: 1,
			Name:         label,
			Connector:    info.name,
			Maker:        info.maker,
		})
	}
	return list
}

func (ww *wlWindow) screens() []gui.Screen { return ww.d.screens() }

// screen is the first monitor the surface entered and has not left. So a
// window dragged across an edge keeps its monitor until it is off it. ok is
// false for a window on no output, such as before its first frame.
func (ww *wlWindow) screen() (gui.Screen, bool) {
	for _, o := range ww.outputs {
		r, ok := o.info.bounds()
		if !ok {
			continue
		}
		// From the list, so that a mirrored output gives the same entry.
		for _, s := range ww.d.screens() {
			if s.Bounds == r {
				return s, true
			}
		}
	}
	return gui.Screen{}, false
}

// pnpMaker keeps a maker that is a three-letter PNP code, the form
// gui.Screen.Maker has. Compositors also send a full company name here.
func pnpMaker(s string) string {
	if len(s) != 3 || strings.ContainsFunc(s,
		func(r rune) bool { return r < 'A' || r > 'Z' }) {
		return ""
	}
	return strings.Clone(s)
}

// cleanOutputText keeps the printable UTF-8 of a compositor's text, at most
// maxOutputText bytes, with no space at the ends. The result is a copy: the
// event's string is valid only during the call.
func cleanOutputText(s string) string {
	var b strings.Builder
	for _, r := range s { // an invalid byte decodes as RuneError
		if r == utf8.RuneError || !unicode.IsPrint(r) {
			continue
		}
		if b.Len()+utf8.RuneLen(r) > maxOutputText {
			break
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
