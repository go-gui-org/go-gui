//go:build linux && !js && !android && !(amd64 || arm64)

package gl

import (
	"log"
	"sync"

	"github.com/go-gui-org/go-gui/gui"
)

// The Wayland bindings read event arguments as 8-byte little-endian slots,
// so they build for amd64 and arm64 only (gui/backend/internal/wl). On
// other CPUs X11 is used, and GOGUI_WAYLAND=1 warns once.

// wlWindow is never created here; the type keeps platformState's field.
type wlWindow struct{}

var wlUnsupportedOnce sync.Once

func tryWayland(*gui.Window) (*Backend, bool) {
	if waylandForced() {
		wlUnsupportedOnce.Do(func() {
			log.Printf("gl: GOGUI_WAYLAND=1 is not supported on this CPU, using X11")
		})
	}
	return nil, false
}

func runAppWayland(*gui.App, []*gui.Window) (bool, error) {
	_, _ = tryWayland(nil)
	return false, nil
}

func (b *Backend) runWayland(*gui.Window) {}

func (p *platformState) destroyWayland() {}

// waylandKeepAwake reports that there is no Wayland display, so
// SetKeepAwake uses D-Bus.
func waylandKeepAwake(bool) bool { return false }

// The X11 entry points branch to these when p.wl is set, which never
// happens here.
func (*wlWindow) screen() (gui.Screen, bool)  { return gui.Screen{}, false }
func (*wlWindow) screens() []gui.Screen       { return nil }
func (*wlWindow) activate()                   {}
func (*wlWindow) minimize()                   {}
func (*wlWindow) maximize()                   {}
func (*wlWindow) restore()                    {}
func (*wlWindow) setFullscreen(bool)          {}
func (*wlWindow) resizeTo(_, _ int32)         {}
func (*wlWindow) moveResize(uint32)           {}
func (*wlWindow) titlebarDark(bool)           {}
func (*wlWindow) imeStart()                   {}
func (*wlWindow) imeStop()                    {}
func (*wlWindow) imeSetRect(_, _, _, _ int32) {}
