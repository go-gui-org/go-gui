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
	// Empty on Wayland, which has no way to ask.
	WorkArea image.Rectangle
	// DesktopScale is the number of desktop units in one logical pixel of
	// the window: multiply a WindowSize value by it to get the size in the
	// units of Bounds. It is not Window.BackingScale. On a Retina Mac
	// BackingScale is 2 and DesktopScale is 1.
	DesktopScale float32
	// Primary marks the monitor the OS names as the main one. On X11 the
	// user can leave that unset, and then it is false on every monitor.
	// Wayland has no primary monitor.
	Primary bool

	// The five fields below describe the monitor, for a label or a settings
	// file. An empty field means that no value is available; no field stands
	// in for another. They are not an identity: two monitors can have equal
	// values. Mirrored displays are one Screen, and the fields describe one of
	// them.

	// Name is the monitor's name, as the OS or the monitor gives it.
	Name string
	// Connector is the output the monitor is on, for example "HDMI" or
	// "DP-2". The text differs between platforms. Empty on macOS.
	Connector string
	// Maker is the three-letter manufacturer code, for example "DEL". On
	// Wayland it is empty when the compositor sends a company name instead.
	Maker string
	// Model is the product code as four hex digits, for example "A061".
	// Empty on Wayland.
	Model string
	// Serial is the serial text of the monitor, else its serial number in
	// decimal. macOS gives only the number. Empty on Wayland.
	Serial string
}

// Insets is the width of a border on each side of a rectangle, in OS
// desktop units. It is not Padding, which holds logical pixels.
type Insets struct {
	Top, Right, Bottom, Left int
}

// Screen returns the monitor the window is mostly on. A Wayland client does
// not know where its window is: there it is the first monitor the window
// entered and has not left. ok is false where the OS does not say: on web, iOS
// and Android, on a macOS window that is on no screen, on a Wayland window
// before its first frame or with a compositor that has no xdg-output, on a
// destroyed window, and before the backend attaches. Nil-safe.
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
// minimized window, on Wayland, web, iOS and Android, and on a destroyed
// window. Nil-safe.
func (w *Window) FrameInsets() (Insets, bool) {
	if w == nil || w.destroyed.Load() || w.nativePlatform == nil {
		return Insets{}, false
	}
	return w.nativePlatform.WindowFrameInsets()
}

// Screens lists the monitors, in the order the OS gives. It is nil where the
// OS does not say (web, iOS, Android, and a Wayland compositor without
// xdg-output), on a destroyed window, and before the backend attaches. EventScreensChanged reports a change. Call it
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
	// Not EventFn: the freeze gate was passed above. A second read of the flag
	// could drop the event after the baseline moved, and then nothing sends it.
	w.deliverEvent(&e)
}
