//go:build linux && !android

package gl

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/atspi"
)

func (n *nativePlatform) A11yInit(cb func(int, int)) {
	// Fresh bridge per init, as before: initializing twice must not
	// stack a second live bus connection onto the first.
	n.A11yDestroy()
	n.a11y = &atspi.Bridge{}
	n.a11y.Init(cb)
	// The window can have a title and the focus before the first frame makes
	// the bridge.
	if n.b != nil && n.b.plat.w != nil {
		n.b.plat.a11y.Store(n.a11y)
		n.a11y.SetTitle(n.b.plat.w.Config.Title)
		n.a11y.SetActive(n.b.plat.focused)
	}
}

func (n *nativePlatform) A11ySync(nodes []gui.A11yNode, count, focusedIdx int) {
	if n.a11y != nil {
		if count < 0 {
			count = 0
		}
		if count > len(nodes) {
			count = len(nodes)
		}
		n.a11y.Sync(nodes, count, focusedIdx)
	}
}

func (n *nativePlatform) A11yDestroy() {
	if n.a11y != nil {
		if n.b != nil {
			n.b.plat.a11y.CompareAndSwap(n.a11y, nil)
		}
		n.a11y.Destroy()
		n.a11y = nil
	}
}

func (n *nativePlatform) A11yAnnounce(text string) {
	if n.a11y != nil {
		n.a11y.Announce(text)
	}
}

// a11ySetFocused records whether the window has the keyboard. A screen reader
// reads only the window that it is told is active. Main thread.
func (b *Backend) a11ySetFocused(focused bool) {
	b.plat.focused = focused
	if a := b.plat.a11y.Load(); a != nil {
		a.SetActive(focused)
	}
}

// a11ySetTitle gives the accessibility bridge the window's new title.
func (b *Backend) a11ySetTitle(title string) {
	if a := b.plat.a11y.Load(); a != nil {
		a.SetTitle(title)
	}
}
