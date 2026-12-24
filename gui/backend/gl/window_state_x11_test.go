//go:build linux && !js && !android

package gl

import (
	"encoding/binary"
	"testing"

	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
)

func TestNetWMStateHas(t *testing.T) {
	t.Parallel()
	var value []byte
	value = binary.LittleEndian.AppendUint32(value, 11)
	value = binary.LittleEndian.AppendUint32(value, 22)

	for _, c := range []struct {
		value []byte
		atom  xproto.Atom
		want  bool
	}{
		{value, 11, true},
		{value, 22, true},
		{value, 33, false},
		{nil, 11, false},
		{value[:3], 11, false}, // a short value holds no atom
	} {
		if got := netWMStateHas(c.value, c.atom); got != c.want {
			t.Errorf("netWMStateHas(%v, %d) = %v, want %v",
				c.value, c.atom, got, c.want)
		}
	}
}

// A window manager refuses to fullscreen a window whose hints forbid
// the size, so the ceiling goes while fullscreen and the floor stays.
func TestHintLimitsDropCeilingInFullscreen(t *testing.T) {
	t.Parallel()
	p := &platformState{limits: gui.SizeLimits{
		MinW: 10, MinH: 20, MaxW: 300, MaxH: 400,
	}}
	if got := p.hintLimits(); got != p.limits {
		t.Errorf("windowed limits = %+v, want %+v", got, p.limits)
	}
	p.fullscreen = true
	want := gui.SizeLimits{MinW: 10, MinH: 20}
	if got := p.hintLimits(); got != want {
		t.Errorf("fullscreen limits = %+v, want %+v", got, want)
	}
}

func TestFrameExtentsOf(t *testing.T) {
	t.Parallel()
	var value []byte
	for _, v := range []uint32{1, 2, 20, 4} { // left, right, top, bottom
		value = binary.LittleEndian.AppendUint32(value, v)
	}
	want := gui.Insets{Left: 1, Right: 2, Top: 20, Bottom: 4}
	if got, ok := frameExtentsOf(32, value); !ok || got != want {
		t.Errorf("extents = %+v, %v, want %+v, true", got, ok, want)
	}
	// No property, a short one, and a hostile width.
	hostile := binary.LittleEndian.AppendUint32(value[:12:12], 1<<31)
	for _, bad := range [][]byte{nil, value[:15], hostile} {
		if got, ok := frameExtentsOf(32, bad); ok || got != (gui.Insets{}) {
			t.Errorf("frameExtentsOf(%v) = %+v, %v, want none", bad, got, ok)
		}
	}
	// CARDINAL does not require 32-bit words.
	if got, ok := frameExtentsOf(8, value); ok || got != (gui.Insets{}) {
		t.Errorf("format 8: %+v, %v, want none", got, ok)
	}
}

// Minimized is either report: a window manager that unmaps, or mutter's
// state property on a window it keeps mapped.
func TestIconified(t *testing.T) {
	t.Parallel()
	if (&platformState{}).iconified() {
		t.Error("iconified = true for a shown window")
	}
	if !(&platformState{unmapped: true}).iconified() {
		t.Error("iconified = false for an unmapped window")
	}
	if !(&platformState{stateHidden: true}).iconified() {
		t.Error("iconified = false for a hidden-state window")
	}
}

// With no connection and no backend, every call must be a no-op.
func TestWindowStateNoConnection(t *testing.T) {
	t.Parallel()
	for _, n := range []*nativePlatform{{b: &Backend{}}, {}} {
		n.MinimizeWindow()
		n.MaximizeWindow()
		n.RestoreWindow()
		n.SetWindowFullscreen(true)
		n.ResizeWindow(10, 10)
		n.MoveWindow(1, 1)
		if _, _, ok := n.WindowPosition(); ok {
			t.Error("WindowPosition ok = true with no connection")
		}
	}
}
