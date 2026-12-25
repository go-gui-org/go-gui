package gui

import (
	"image"
	"slices"
	"sync/atomic"
)

// window_screen.go — the monitor around a window, and the window's frame
// (issue #1417, docs/specs/screen-information.md).
//
// Every call asks the OS each time and nothing is cached: the answer changes
// when the window moves to another monitor, when the taskbar or Dock moves,
// and when the user changes the display settings. Read it where you use it,
// and do not keep it. The thread rule is that of Position: UI thread or
// Window.QueueCommand.

// Screen describes one monitor.
type Screen struct {
	// Bounds is the whole monitor in OS desktop units, the units
	// Window.Position reports.
	Bounds image.Rectangle
	// WorkArea is Bounds without the taskbar, menu bar, Dock and panels.
	WorkArea image.Rectangle
	// DesktopScale is the number of desktop units in one logical pixel of
	// the window: multiply a WindowSize value by it to get the size in the
	// units of Bounds. It is not Window.BackingScale. On a Retina Mac
	// BackingScale is 2 and DesktopScale is 1.
	DesktopScale float32
	// Primary marks the monitor the OS names as the main one. On X11 the
	// user can leave that unset, and then it is false on every monitor.
	Primary bool
}

// Insets is the width of a border on each side of a rectangle, in OS
// desktop units. It is not Padding, which holds logical pixels.
type Insets struct {
	Top, Right, Bottom, Left int
}

// Screen returns the monitor the window is mostly on. ok is false where the
// OS does not say: on Wayland, web, iOS and Android, on a macOS window that
// is on no screen, on a destroyed window, and before the backend attaches.
// Nil-safe.
func (w *Window) Screen() (Screen, bool) {
	if w == nil || w.destroyed.Load() || w.nativePlatform == nil {
		return Screen{}, false
	}
	return w.nativePlatform.WindowScreen()
}

// FrameInsets returns how far the window's frame extends past the content
// area on each side, in OS desktop units. So the frame's left edge is the x
// of Position minus Left. On Windows the frame includes the invisible resize
// border. A frameless window reports zeros with ok true. ok is false on a
// minimized window, and where Screen has no answer for the platform.
// Nil-safe.
func (w *Window) FrameInsets() (Insets, bool) {
	if w == nil || w.destroyed.Load() || w.nativePlatform == nil {
		return Insets{}, false
	}
	return w.nativePlatform.WindowFrameInsets()
}

// Screens lists the monitors, in the order the OS gives. It is nil where the
// OS does not say (Wayland, web, iOS and Android), on a destroyed window, and
// before the backend attaches. EventScreensChanged reports a change. Call it
// on the UI thread. Nil-safe.
func (w *Window) Screens() []Screen {
	if w == nil || w.destroyed.Load() || w.nativePlatform == nil {
		return nil
	}
	list := w.nativePlatform.WindowScreens()
	// A read before the first check, from OnInit for one, is the baseline:
	// a change after it is then reported. A copy, because a platform may
	// reuse the slice it returns.
	if !w.screenWatch.known {
		w.screenWatch.last, w.screenWatch.known = slices.Clone(list), true
	}
	return list
}

// screenWatch is what EventScreensChanged compares against.
type screenWatch struct {
	// last is a copy of the list at the last check. UI thread only.
	last []Screen
	// known is false until a check or a read stored a baseline. UI thread only.
	known bool
	// pending is set while a check is in the command queue.
	pending atomic.Bool
}

// DispatchScreensChanged tells the window that the monitors may have changed.
// The window reads Screens and sends EventScreensChanged only if the list
// differs from the last one, so a backend can call it for any OS signal that
// might mean a change. The baseline is the list of the first check, or of an
// earlier Screens call. Storing it sends nothing.
//
// Intended for backend use. The check is queued, so it does not run inside the
// OS callback, and a burst of signals makes one check. Safe from any
// goroutine, and for a nil window (no-op).
func DispatchScreensChanged(w *Window) {
	if w == nil || w.destroyed.Load() ||
		!w.screenWatch.pending.CompareAndSwap(false, true) {
		return
	}
	w.QueueCommand(func(win *Window) { win.checkScreens() })
}

// checkScreens compares the monitors with the last list and reports a change.
func (w *Window) checkScreens() {
	// Cleared first: a signal from inside the handler queues a new check.
	w.screenWatch.pending.Store(false)
	// A frozen window drops events, so the old baseline stays and resume
	// checks again.
	freezes := w.freezeCount.Load()
	if w.destroyed.Load() || w.frozen.Load() {
		return
	}
	prev := w.screenWatch.last
	// With no baseline yet, this read stores one.
	known := w.screenWatch.known
	list := w.Screens()
	if !known || slices.Equal(list, prev) {
		return
	}
	// A copy: a platform may reuse the slice it returns.
	w.screenWatch.last = slices.Clone(list)
	e := Event{Type: EventScreensChanged}
	w.EventFn(&e)
	// Freeze can be called from another goroutine, and then EventFn drops the
	// event. The old baseline makes resume send it, also when the window has
	// resumed by now: resume queued a check. If the freeze came after the
	// delivery, the app gets it twice, which is harmless: it has no data.
	if w.frozen.Load() || w.freezeCount.Load() != freezes {
		w.screenWatch.last = prev
	}
}
