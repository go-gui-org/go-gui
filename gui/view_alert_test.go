package gui

import "testing"

// alertTestWindow renders an empty app, then opens d, then renders again.
func alertTestWindow(t *testing.T, open func(*Window)) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View { return Column(ContainerCfg{ID: "root"}) })
	open(w)
	w.TestRender(nil)
	return w
}

// findGlyph returns the first text shape in l whose text is glyph.
func findGlyph(l *Layout, glyph string) *Shape {
	if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text == glyph {
		return l.Shape
	}
	for i := range l.Children {
		if s := findGlyph(&l.Children[i], glyph); s != nil {
			return s
		}
	}
	return nil
}

func TestDialogCurtainLayerUnderDialog(t *testing.T) {
	curtain := RGBA(0, 0, 0, 120)
	w := alertTestWindow(t, func(w *Window) {
		w.Dialog(DialogCfg{DialogType: DialogMessage, Title: "x", CurtainColor: curtain})
	})
	layers := w.layout.Children
	d := dialogLayerIndex(layers)
	if d < 1 {
		t.Fatalf("dialog layer index = %d, want a layer under it", d)
	}
	c := layers[d-1].Shape
	if c.Color != curtain {
		t.Errorf("curtain color = %v, want %v", c.Color, curtain)
	}
	if c.Width != 400 || c.Height != 300 || c.X != 0 || c.Y != 0 {
		t.Errorf("curtain box = %v,%v %vx%v, want the whole window",
			c.X, c.Y, c.Width, c.Height)
	}
	// The curtain is paint only: events route from the dialog up.
	// With the dialog on top the route is the dialog layer itself.
	if got := dialogRoute(w); got == nil || got.Shape != layers[d].Shape {
		t.Error("dialogRoute must start at the dialog, not the curtain")
	}
}

func TestDialogNoCurtainByDefault(t *testing.T) {
	w := alertTestWindow(t, func(w *Window) {
		w.Dialog(DialogCfg{DialogType: DialogMessage, Title: "x"})
	})
	layers := w.layout.Children
	d := dialogLayerIndex(layers)
	if d < 0 {
		t.Fatal("no dialog layer")
	}
	for i := range d {
		if s := layers[i].Shape; s != nil && s.Float && s.Width == 400 && s.Height == 300 {
			t.Errorf("layer %d is a window-sized float, want no curtain", i)
		}
	}
}

func TestAlertEscapeDismisses(t *testing.T) {
	var calls int
	w := alertTestWindow(t, func(w *Window) {
		w.Alert(AlertCfg{Title: "Disk full", Body: "b", OnDismiss: func(*Window) { calls++ }})
	})
	if !w.DialogIsVisible() {
		t.Fatal("alert did not open")
	}
	if w.dialogCfg.DialogType != DialogAlert || !w.dialogCfg.CurtainColor.IsSet() {
		t.Fatalf("alert cfg = type %v curtain set %v", w.dialogCfg.DialogType,
			w.dialogCfg.CurtainColor.IsSet())
	}
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestRender(nil)
	if w.DialogIsVisible() || calls != 1 {
		t.Errorf("visible = %v, OnDismiss calls = %d, want closed and 1",
			w.DialogIsVisible(), calls)
	}
}

func TestAlertCurtainColorOverride(t *testing.T) {
	c := RGB(10, 20, 30)
	w := alertTestWindow(t, func(w *Window) { w.Alert(AlertCfg{CurtainColor: c}) })
	if w.dialogCfg.CurtainColor != c {
		t.Errorf("curtain = %v, want %v", w.dialogCfg.CurtainColor, c)
	}
}

func TestAlertIconPerLevel(t *testing.T) {
	cases := []struct {
		level NativeAlertLevel
		glyph string
	}{
		{AlertInfo, IconInfo},
		{AlertWarning, IconWarning},
		{AlertCritical, IconStop},
	}
	for _, tc := range cases {
		w := alertTestWindow(t, func(w *Window) {
			w.Alert(AlertCfg{Title: "t", Level: tc.level})
		})
		layers := w.layout.Children
		d := dialogLayerIndex(layers)
		s := findGlyph(&layers[d], tc.glyph)
		if s == nil {
			t.Errorf("level %d: glyph %q not drawn", tc.level, tc.glyph)
			continue
		}
		if want := alertIcon(tc.level).Color; s.TC.TextStyle.Color != want {
			t.Errorf("level %d: icon color = %v, want %v",
				tc.level, s.TC.TextStyle.Color, want)
		}
		if s.A11YRole != AccessRoleNone {
			t.Errorf("level %d: icon is in the a11y tree (role %v)", tc.level, s.A11YRole)
		}
	}
}

func TestAlertIconWithoutTitle(t *testing.T) {
	w := alertTestWindow(t, func(w *Window) { w.Alert(AlertCfg{Body: "b"}) })
	layers := w.layout.Children
	if findGlyph(&layers[dialogLayerIndex(layers)], IconInfo) == nil {
		t.Error("an alert with no title must still draw its icon")
	}
}

// TestDialogDefaultsComeFromTargetWindowTheme is the regression test for the
// review on #1624: Dialog (and so Alert) took its fill and text styles from
// DefaultDialogStyle, the mirror of whichever window installed last. A window
// pinned to its own theme must get that theme's styles.
func TestDialogDefaultsComeFromTargetWindowTheme(t *testing.T) {
	saved := DefaultDialogStyle
	t.Cleanup(func() { DefaultDialogStyle = saved })

	w := NewTestWindow(t, WindowCfg{})
	w.SetTheme(ThemeLight)
	want := w.Theme().dialogStyle.Colors.Base
	// Another window's frame left its theme in the mirror.
	foreign := RGB(1, 2, 3)
	DefaultDialogStyle.Colors.Base = foreign
	if want == foreign {
		t.Fatal("test needs distinct colors")
	}

	w.Alert(AlertCfg{Title: "t"})
	if got := w.dialogCfg.Color; got != want {
		t.Errorf("alert fill = %v, want the window theme's %v", got, want)
	}
	w.Dialog(DialogCfg{Title: "t"})
	if got := w.dialogCfg.Color; got != want {
		t.Errorf("dialog fill = %v, want the window theme's %v", got, want)
	}
}

// Escape closes an alert and puts focus back on what held it when the alert
// opened (#1575). Dialog saves the ID and DialogDismiss restores it.
func TestAlertEscapeRestoresFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "root", Content: []View{
			Button(ButtonCfg{ID: "opener"}),
		}})
	})
	w.SetFocus(ScopeID("root", "opener"))
	w.Alert(AlertCfg{Title: "Disk full", Body: "b"})
	w.TestRender(nil)
	if w.FocusID() == ScopeID("root", "opener") {
		t.Fatal("alert did not take focus")
	}
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Fatal("alert still visible after Escape")
	}
	if got := w.FocusID(); got != ScopeID("root", "opener") {
		t.Errorf("focus = %q, want %q", got, ScopeID("root", "opener"))
	}
}
