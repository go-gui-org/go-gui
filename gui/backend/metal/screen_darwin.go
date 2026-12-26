//go:build darwin && arm64 && !ios

package metal

// The monitor around a window and the window's frame (issue #1417,
// docs/specs/screen-information.md). All values are y-down desktop points,
// the space Window.Position reports.

import (
	"image"
	"math"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/edid"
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
	s := gui.Screen{
		Bounds:   flipRect(frame, desktopH),
		WorkArea: flipRect(visible, desktopH),
		// A desktop unit is a point, which is also go-gui's logical pixel.
		DesktopScale: 1,
		Primary:      frame.X == 0 && frame.Y == 0,
	}
	describeScreen(screen, &s)
	return s
}

// What CoreGraphics returns for a display that I/O Kit cannot identify:
// kDisplayVendorIDUnknown ('unkn') and kDisplayProductIDGeneric.
const (
	cgUnknownVendor  = 0x756E6B6E
	cgGenericProduct = 0x717
)

// cgDisplay holds the CoreGraphics calls that describe a display, bound on
// first use. Not a per-frame path, so the allocating RegisterLibFunc form is
// fine.
var cgDisplay struct {
	once   sync.Once
	vendor func(display uint32) uint32
	model  func(display uint32) uint32
	serial func(display uint32) uint32
}

func loadCGDisplay() {
	cgDisplay.once.Do(func() {
		lib := darwinffi.Open(
			"/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		purego.RegisterLibFunc(&cgDisplay.vendor, lib, "CGDisplayVendorNumber")
		purego.RegisterLibFunc(&cgDisplay.model, lib, "CGDisplayModelNumber")
		purego.RegisterLibFunc(&cgDisplay.serial, lib, "CGDisplaySerialNumber")
	})
}

// describeScreen fills the descriptive fields. Connector stays empty: macOS
// has no public call for it. The caller holds an autorelease pool.
func describeScreen(screen objc.ID, s *gui.Screen) {
	// NSString is toll-free bridged to CFString.
	s.Name = darwinffi.GoString(uintptr(
		screen.Send(darwinffi.Sel("localizedName"))))
	number := screen.Send(darwinffi.Sel("deviceDescription")).Send(
		darwinffi.Sel("objectForKey:"), darwinffi.NSString("NSScreenNumber"))
	if number == 0 {
		return
	}
	id := objc.Send[uint32](number, darwinffi.Sel("unsignedIntValue"))
	loadCGDisplay()
	s.Maker, s.Model, s.Serial = cgFields(
		cgDisplay.vendor(id), cgDisplay.model(id), cgDisplay.serial(id))
}

// cgFields turns the CoreGraphics numbers into Screen text. CoreGraphics gives
// the EDID values as numbers, and its own codes where it has none.
func cgFields(vendor, model, serial uint32) (maker, modelText, serialText string) {
	if vendor != cgUnknownVendor && vendor <= math.MaxUint16 {
		maker = edid.Maker(uint16(vendor))
		if model != cgGenericProduct && model <= math.MaxUint16 {
			modelText = edid.Model(uint16(model))
		}
	}
	return maker, modelText, edid.Serial("", serial)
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
