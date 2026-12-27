//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"slices"

	"github.com/go-gui-org/go-gui/gui/backend/internal/wl"
)

// Scale on older compositors.
//
// A compositor tells a window its scale in one of two ways go-gui reads
// first: wp_fractional_scale_v1 (sway, mutter, KWin) or
// wl_surface.preferred_buffer_scale (wl_surface v6). Older compositors,
// among them Muffin 6.6 (Cinnamon) and weston 13, offer neither. There the
// client is expected to work the scale out itself: each wl_output sends
// its integer scale, and wl_surface.enter and .leave say which outputs the
// window is on. Without this, a window on a 2× output renders at 1× and
// the compositor stretches it, so the content is blurred inside a libdecor
// frame that is sharp (libdecor does this itself).
//
// The window takes the highest scale of the outputs it is on, as GTK and
// SDL do: a window spanning a 1× and a 2× output is sharp on the 2× one
// and downscaled on the other. A window on no output keeps its scale.

// wlOutputVersion is the highest wl_output version bound: v2 adds done
// (changes apply as one), v3 the release destructor, v4 the name and
// description events.
const wlOutputVersion = 4

// wlOutput is one bound wl_output: the integer scale it last reported, and
// what it says about its monitor (wayland_screen_linux.go).
type wlOutput struct {
	proxy   wl.Output
	name    uint32 // registry global name, to notice its removal
	version uint32
	// scale is the applied scale; pending holds one sent before done
	// (v2+), 0 when none is pending.
	scale, pending int32
	// xdg is the xdg-output, which gives the logical rect. Zero when the
	// compositor has no manager. xdgVersion is the manager's version.
	xdg        wl.ZxdgOutputV1
	xdgVersion uint32
	// info is the applied description of the monitor. next collects the
	// events of a batch and keeps the values no event changed.
	info, next wlOutputInfo
	// xdgRect is the rect the xdg-output last sent. It moves to next when its
	// batch allows (xdgRectEvent, xdgDone).
	xdgRect wlRect
}

// addOutput binds a wl_output global. Every output is bound, also one
// plugged in later, so a window that moves onto it can be told its scale.
func (d *wlDisplay) addOutput(name, version uint32) {
	o := &wlOutput{name: name, version: min(version, wlOutputVersion), scale: 1}
	o.proxy = wl.Output{Proxy: d.registry.Bind(name, &wl.OutputInterface, o.version)}
	o.proxy.SetHandlers(wl.OutputHandlers{
		Geometry: func(_, _, _, _, _ int32, vendor, model string, _ int32) {
			d.outputGeometry(o, vendor, model)
		},
		Name:        func(s string) { d.outputName(o, s) },
		Description: func(s string) { d.outputDescription(o, s) },
		Scale:       func(factor int32) { d.outputScaleEvent(o, factor) },
		Done:        func() { d.outputDone(o) },
	})
	d.outputs[name] = o
	d.addXdgOutput(o)
}

// addXdgOutput asks for the output's logical rect. It does nothing without a
// manager: the outputs of the first round trip are bound before the manager
// is, and get theirs then.
func (d *wlDisplay) addXdgOutput(o *wlOutput) {
	if !d.xdgOutputMgr.Valid() || o.xdg.Valid() {
		return
	}
	o.xdgVersion = d.xdgOutputMgr.Version()
	o.xdg = d.xdgOutputMgr.GetXdgOutput(o.proxy)
	o.xdg.SetHandlers(wl.ZxdgOutputV1Handlers{
		LogicalPosition: func(x, y int32) { d.xdgPosition(o, x, y) },
		LogicalSize:     func(w, h int32) { d.xdgSize(o, w, h) },
		Name:            func(s string) { d.xdgName(o, s) },
		Description:     func(s string) { d.xdgDescription(o, s) },
		Done:            func() { d.xdgDone(o) },
	})
}

// outputFor returns the tracked output behind a proxy an event named, or
// nil. An output bound by someone else on the connection (libdecor's
// plugin binds its own) is not tracked; the compositor sends an enter for
// each binding, so go-gui's own one arrives too.
func (d *wlDisplay) outputFor(px wl.Output) *wlOutput {
	for _, o := range d.outputs {
		if o.proxy.Ptr() == px.Ptr() {
			return o
		}
	}
	return nil
}

// outputScaleEvent handles wl_output.scale. From v2 the change waits for
// done, which ends a batch of output events; v1 has no done.
func (d *wlDisplay) outputScaleEvent(o *wlOutput, factor int32) {
	o.pending = factor
	if o.version < 2 {
		d.outputDone(o)
	}
}

// outputDone handles wl_output.done: applies the monitor's description, and
// a pending scale, which rescales the windows on the output.
func (d *wlDisplay) outputDone(o *wlOutput) {
	d.applyOutputInfo(o)
	if o.pending == 0 {
		return
	}
	o.scale, o.pending = o.pending, 0
	for _, b := range d.wins {
		if ww := b.plat.wl; slices.Contains(ww.outputs, o) {
			ww.applyOutputScale()
		}
	}
}

// removeOutput forgets an unplugged output. The compositor sends no leave
// for it, so it is dropped from every window here.
func (d *wlDisplay) removeOutput(o *wlOutput) {
	// Deleted before the windows leave it: a rescale there runs app code,
	// which must not find the output in Screens.
	d.changeOutputs(func() {
		delete(d.outputs, o.name)
		for _, b := range d.wins {
			b.plat.wl.leaveOutput(o)
		}
	})
	o.destroy()
	d.screensChanged()
}

// destroy frees the output's proxies, with release where the version has it
// so the compositor frees its side too. The xdg-output goes first: it was
// made from the wl_output.
func (o *wlOutput) destroy() {
	if o.xdg.Valid() {
		o.xdg.Destroy()
		o.xdg = wl.ZxdgOutputV1{}
	}
	if !o.proxy.Valid() {
		return
	}
	if o.version >= 3 {
		o.proxy.Release()
	} else {
		o.proxy.DestroyProxy()
	}
	o.proxy = wl.Output{}
}

// enterOutput handles wl_surface.enter for a tracked output.
func (ww *wlWindow) enterOutput(o *wlOutput) {
	if slices.Contains(ww.outputs, o) {
		return
	}
	check := ww.watchMonitor()
	ww.outputs = append(ww.outputs, o)
	check()
	ww.applyOutputScale()
}

// leaveOutput handles wl_surface.leave, and an output's removal.
func (ww *wlWindow) leaveOutput(o *wlOutput) {
	i := slices.Index(ww.outputs, o)
	if i < 0 {
		return
	}
	check := ww.watchMonitor()
	ww.outputs = slices.Delete(ww.outputs, i, i+1)
	check()
	ww.applyOutputScale()
}

// watchMonitor notes what Window.Screen answers now. The func it returns
// rebuilds the view if the answer is different by then. No event reports that,
// and the first view is built before the surface is on any output.
func (ww *wlWindow) watchMonitor() (check func()) {
	before, beforeOK := ww.screen()
	return func() {
		after, ok := ww.screen()
		if w := ww.b.plat.w; w != nil && (ok != beforeOK || after != before) {
			w.InvalidateLayout()
		}
	}
}

// changeOutputs runs change, which edits the outputs, between a watchMonitor
// of every window and its check. All note their answer first, because change
// alters what each of them reads.
func (d *wlDisplay) changeOutputs(change func()) {
	checks := make([]func(), 0, len(d.wins))
	for _, b := range d.wins {
		checks = append(checks, b.plat.wl.watchMonitor())
	}
	change()
	for _, check := range checks {
		check()
	}
}

// applyOutputScale sets the window's scale from its outputs, on a
// compositor that sends no scale of its own (outputScale).
func (ww *wlWindow) applyOutputScale() {
	if !ww.outputScale {
		return
	}
	s := wlOutputsScale(ww.outputs)
	if s == 0 {
		return // on no output: keep the scale
	}
	ww.resize(ww.logW, ww.logH, s*120)
	ww.dirty = true
}

// wlOutputsScale is the highest scale of outs, each at least 1 and at most
// wlMaxScale120/120, or 0 when outs is empty.
func wlOutputsScale(outs []*wlOutput) int32 {
	var s int32
	for _, o := range outs {
		s = max(s, min(max(o.scale, 1), wlMaxScale120/120))
	}
	return s
}
