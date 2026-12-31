package main

import (
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:       &App{Decoration: gui.DecorationNone},
		Width:       440,
		Height:      280,
		Decorations: gui.DecorationNone,
	})
	// Both window-gesture calls are no-ops with a nil native platform.
	w.StartWindowDrag()
	w.StartWindowResize(gui.EdgeBottomRight)
	_ = mainView(w).GenerateLayout(w)
}

func TestHiddenTitlebarLabel(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:       &App{Decoration: gui.DecorationHiddenTitlebar},
		Width:       440,
		Height:      280,
		Decorations: gui.DecorationHiddenTitlebar,
	})
	_ = mainView(w).GenerateLayout(w)
}

// find returns the first layout whose ID ends in suffix.
func find(l *gui.Layout, suffix string) *gui.Layout {
	if l.Shape != nil && strings.HasSuffix(l.Shape.ID, suffix) {
		return l
	}
	for i := range l.Children {
		if f := find(&l.Children[i], suffix); f != nil {
			return f
		}
	}
	return nil
}

// TestGripDotsFitInsideGrip arranges a real frame and checks that the dot
// rows sit inside the grip's padding. The grip is fixed size, so dots that
// are too big spill past it instead of growing it, and GenerateLayout alone
// cannot show that.
func TestGripDotsFitInsideGrip(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:       &App{Decoration: gui.DecorationNone},
		Width:       440,
		Height:      280,
		Decorations: gui.DecorationNone,
	})
	root := w.TestRender(mainView)

	grip := find(root, ":grip")
	row := find(root, ":grip_row")
	if grip == nil || row == nil {
		t.Fatal("grip or grip_row shape not found")
	}
	// The row sits inside the window, and the grip inside its row. A row
	// that keeps the theme padding has no room for the fixed-size grip,
	// which then spills out of the row and off the window's bottom edge.
	rs, gs := row.Shape, grip.Shape
	if rs.X < 0 || rs.Y < 0 || rs.X+rs.Width > 440 || rs.Y+rs.Height > 280 {
		t.Errorf("grip_row (%v,%v %vx%v) is outside the 440x280 window",
			rs.X, rs.Y, rs.Width, rs.Height)
	}
	if gs.X < rs.X || gs.Y < rs.Y ||
		gs.X+gs.Width > rs.X+rs.Width || gs.Y+gs.Height > rs.Y+rs.Height {
		t.Errorf("grip (%v,%v %vx%v) spills out of grip_row (%v,%v %vx%v)",
			gs.X, gs.Y, gs.Width, gs.Height, rs.X, rs.Y, rs.Width, rs.Height)
	}
	if gs.Width != gripSize || gs.Height != gripSize {
		t.Errorf("grip is %vx%v, want %vx%v", gs.Width, gs.Height, gripSize, gripSize)
	}
	if len(grip.Children) != 3 {
		t.Fatalf("grip has %d dot rows, want 3", len(grip.Children))
	}

	// Every descendant must lie inside the grip's own rectangle.
	gx, gy := grip.Shape.X, grip.Shape.Y
	gr, gb := gx+grip.Shape.Width, gy+grip.Shape.Height
	// A dot must also be visible: a fill unlike the grip's own, and a
	// corner radius small enough that the renderer still draws it. The
	// theme radius is wider than a dot and draws nothing.
	dots := 0
	var check func(l *gui.Layout)
	check = func(l *gui.Layout) {
		s := l.Shape
		if s.Width == gripDot && s.Height == gripDot && s.Color.IsSet() {
			dots++
			if s.Color == grip.Shape.Color {
				t.Errorf("dot %v,%v has the grip's own fill %v", s.X, s.Y, s.Color)
			}
			if s.Radius > gripDot/2 {
				t.Errorf("dot radius %v is over half the dot size %v", s.Radius, gripDot)
			}
		}
		if s.X < gx || s.Y < gy || s.X+s.Width > gr || s.Y+s.Height > gb {
			t.Errorf("shape %q (%v,%v %vx%v) spills out of grip (%v,%v)-(%v,%v)",
				s.ID, s.X, s.Y, s.Width, s.Height, gx, gy, gr, gb)
		}
		for i := range l.Children {
			check(&l.Children[i])
		}
	}
	for i := range grip.Children {
		check(&grip.Children[i])
	}
	if dots != 6 {
		t.Errorf("found %d dots, want 6", dots)
	}
}

// TestHeaderIsTitleBarStrip arranges a real frame. The header stands in for
// the title bar, so it spans the window's top edge (macOS measures the traffic
// light inset from there), and the window buttons sit centered inside it.
func TestHeaderIsTitleBarStrip(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:       &App{Decoration: gui.DecorationNone},
		Width:       520,
		Height:      280,
		Decorations: gui.DecorationNone,
	})
	root := w.TestRender(mainView)

	header := find(root, ":header")
	if header == nil {
		t.Fatal("header shape not found")
	}
	hs := header.Shape
	if hs.X != 0 || hs.Y != 0 || hs.Width != 520 {
		t.Errorf("header (%v,%v width %v), want (0,0 width 520)",
			hs.X, hs.Y, hs.Width)
	}
	controls := find(header, ":controls")
	if controls == nil || len(controls.Children) != 3 {
		t.Fatal("controls row with 3 buttons not found")
	}
	for i := range controls.Children {
		b := controls.Children[i].Shape
		above, below := b.Y-hs.Y, hs.Y+hs.Height-(b.Y+b.Height)
		if above < 0 || below < 0 || above-below > 1 || below-above > 1 {
			t.Errorf("button %d: %v above, %v below, want centered", i, above, below)
		}
	}
}

// TestHeaderRightPadding checks that gui.WindowControls can sit flush in the
// corner of a hidden title bar, while the app's own buttons keep a margin.
func TestHeaderRightPadding(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	for _, tc := range []struct {
		name       string
		decoration gui.WindowDecoration
		flush      bool
	}{
		{"none", gui.DecorationNone, false},
		{"hidden titlebar", gui.DecorationHiddenTitlebar, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				State:       &App{Decoration: tc.decoration},
				Width:       520,
				Height:      280,
				Decorations: tc.decoration,
			})
			header := find(w.TestRender(mainView), ":header")
			if header == nil {
				t.Fatal("header shape not found")
			}
			right := header.Shape.Padding.Right
			if (right == 0) != tc.flush {
				t.Errorf("header right padding %v, want flush=%v", right, tc.flush)
			}
		})
	}
}

// titlebarPlatform counts the window gestures. The nil NativePlatform it
// embeds is never called for the rest, except for the methods below.
type titlebarPlatform struct {
	gui.NativePlatform
	drags, maxes int
}

func (p *titlebarPlatform) StartWindowDrag()                                 { p.drags++ }
func (p *titlebarPlatform) MaximizeWindow()                                  { p.maxes++ }
func (p *titlebarPlatform) SetSystemAppearanceCallback(func(gui.Appearance)) {}
func (p *titlebarPlatform) A11yDestroy()                                     {}

func TestHeaderDoubleClickMaximizes(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:       &App{Decoration: gui.DecorationNone},
		Width:       520,
		Height:      280,
		Decorations: gui.DecorationNone,
	})
	np := &titlebarPlatform{}
	w.SetNativePlatform(np)
	w.TestRender(mainView)
	w.TestStep(0) // a manual clock, so the two clicks are quick
	// The center of the header is under the window buttons, so the presses
	// aim at the title text at its left end.
	for range 2 {
		for _, kind := range []gui.EventType{gui.EventMouseDown, gui.EventMouseUp} {
			w.EventFn(&gui.Event{
				Type: kind, MouseButton: gui.MouseLeft,
				MouseX: 20, MouseY: headerHeight / 2,
			})
		}
		w.TestStep(10 * time.Millisecond)
	}
	if np.drags != 1 || np.maxes != 1 {
		t.Errorf("drags, maximizes = %d, %d, want 1, 1", np.drags, np.maxes)
	}
}

func (p *titlebarPlatform) A11yInit(func(action, index int))  {}
func (p *titlebarPlatform) A11ySync([]gui.A11yNode, int, int) {}
func (p *titlebarPlatform) A11yAnnounce(string)               {}
func (p *titlebarPlatform) WindowPosition() (int, int, bool)  { return 0, 0, true }
