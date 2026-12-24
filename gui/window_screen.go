package gui

import "image"

// window_screen.go — the monitor around a window, and the window's frame
// (issue #1417, docs/specs/screen-information.md).
//
// Both calls ask the OS each time and nothing is cached: the answer changes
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
