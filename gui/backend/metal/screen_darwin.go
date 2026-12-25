//go:build darwin && arm64 && !ios

package metal

// The monitor around a window and the window's frame (issue #1417,
// docs/specs/screen-information.md). All values are y-down desktop points,
// the space Window.Position reports.

import (
	"image"
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// flipRect turns an AppKit rect (y-up, origin at the bottom left of the
// primary screen) into y-down desktop coordinates, given the height of the
// primary screen. Edges round inward, so a fractional work area never
// reaches under the menu bar or the Dock.
func flipRect(r nsRect, desktopH float64) image.Rectangle {
	top := desktopH - (r.Y + r.H)
	return image.Rect(
		int(math.Ceil(r.X)), int(math.Ceil(top)),
		int(math.Floor(r.X+r.W)), int(math.Floor(top+r.H)),
	)
}

// frameInsets is how far frame extends past content, both in AppKit's y-up
// space.
func frameInsets(frame, content nsRect) gui.Insets {
	return gui.Insets{
		Top:    int(math.Round((frame.Y + frame.H) - (content.Y + content.H))),
		Right:  int(math.Round((frame.X + frame.W) - (content.X + content.W))),
		Bottom: int(math.Round(content.Y - frame.Y)),
		Left:   int(math.Round(content.X - frame.X)),
	}
}

// metalWindowScreen reports NSWindow.screen, which is nil while the window
// is off every screen.
func metalWindowScreen(w *macWindow) (gui.Screen, bool) {
	if w == nil || w.ns == 0 {
		return gui.Screen{}, false
	}
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	screen := w.ns.Send(darwinffi.Sel("screen"))
	if screen == 0 {
		return gui.Screen{}, false
	}
	return screenOf(screen, desktopHeight()), true
}

// metalScreens lists NSScreen.screens. It needs no window.
func metalScreens() []gui.Screen {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	screens := darwinffi.Class("NSScreen").Send(darwinffi.Sel("screens"))
	n := objc.Send[uint](screens, darwinffi.Sel("count"))
	if n == 0 {
		return nil
	}
	desktopH := desktopHeight()
	list := make([]gui.Screen, 0, n)
	for i := range n {
		list = append(list, screenOf(
			screens.Send(darwinffi.Sel("objectAtIndex:"), i), desktopH))
	}
	return list
}

// screenOf describes one NSScreen. The caller holds an autorelease pool.
func screenOf(screen objc.ID, desktopH float64) gui.Screen {
	frame := msgRect(screen, sels.frame)
	visible := msgRect(screen, darwinffi.Sel("visibleFrame"))
	// The primary screen is the one at the origin of AppKit's desktop, the
	// first entry of NSScreen.screens.
	return gui.Screen{
		Bounds:   flipRect(frame, desktopH),
		WorkArea: flipRect(visible, desktopH),
		// A desktop unit is a point, which is also go-gui's logical pixel.
		DesktopScale: 1,
		Primary:      frame.X == 0 && frame.Y == 0,
	}
}

// metalWindowFrameInsets measures the frame against the content rect that
// Window.Position uses.
func metalWindowFrameInsets(w *macWindow) (gui.Insets, bool) {
	if w == nil || w.ns == 0 || w.isMiniaturized() {
		return gui.Insets{}, false
	}
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	frame := msgRect(w.ns, sels.frame)
	content := objc.Send[nsRect](w.ns,
		darwinffi.Sel("contentRectForFrameRect:"), frame)
	return frameInsets(frame, content), true
}
