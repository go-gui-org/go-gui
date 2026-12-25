//go:build !windows && !linux && !js

package gl

import (
	"github.com/go-gui-org/go-gui/gui"
)

type platformState struct{}

func (p *platformState) makeCurrent()                 {}
func (p *platformState) swap()                        {}
func (p *platformState) drawableSize() (int32, int32) { return 0, 0 }
func (p *platformState) dpiScale() float32            { return 1 }
func (p *platformState) setCursor(_ gui.MouseCursor)  {}
func (p *platformState) wake()                        {}
func (p *platformState) destroy()                     {}
func (n *nativePlatform) IMEStart()                   {}
func (n *nativePlatform) IMEStop()                    {}
func (n *nativePlatform) IMESetRect(_, _, _, _ int32) {}

// No window system here to fade a window with.
func (n *nativePlatform) SetWindowOpacity(_ float32) {}

// No window system here to hand a move or resize gesture to.
func (n *nativePlatform) StartWindowDrag()                   {}
func (n *nativePlatform) StartWindowResize(_ gui.WindowEdge) {}

// No window system here to show or hide a window with.
func (n *nativePlatform) ShowWindow() {}
func (n *nativePlatform) HideWindow() {}

// No window system here to place a window in.
func (n *nativePlatform) MinimizeWindow()                  {}
func (n *nativePlatform) MaximizeWindow()                  {}
func (n *nativePlatform) RestoreWindow()                   {}
func (n *nativePlatform) SetWindowFullscreen(_ bool)       {}
func (n *nativePlatform) ResizeWindow(_, _ int)            {}
func (n *nativePlatform) MoveWindow(_, _ int)              {}
func (n *nativePlatform) WindowPosition() (int, int, bool) { return 0, 0, false }

// No monitor or frame to report here.
func (n *nativePlatform) WindowScreen() (gui.Screen, bool) { return gui.Screen{}, false }
func (n *nativePlatform) WindowScreens() []gui.Screen      { return nil }
func (n *nativePlatform) WindowFrameInsets() (gui.Insets, bool) {
	return gui.Insets{}, false
}

// No window frame here to switch to dark.
func (n *nativePlatform) TitlebarDark(_ bool) {}

// New creates a GL backend.  This is a stub for unsupported platforms.
// exportaudit:keep — lowercase new shadows the Go builtin
func New(w *gui.Window) (*Backend, error) { return nil, nil }

// Destroy releases backend resources.  This is a stub for unsupported
// platforms.
func (b *Backend) Destroy() {}

// Run starts the event loop.  This is a stub for unsupported platforms.
func (b *Backend) Run(w *gui.Window) {}
