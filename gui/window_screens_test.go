package gui

import (
	"image"
	"testing"
)

// screensPlatform answers WindowScreens with a list the test can change.
type screensPlatform struct {
	noopNativePlatform
	screens []Screen
}

func (p *screensPlatform) WindowScreens() []Screen { return p.screens }

func testScreen(x int) Screen {
	r := image.Rect(x, 0, x+1920, 1080)
	return Screen{Bounds: r, WorkArea: r, DesktopScale: 1, Primary: x == 0}
}

// screensWindow is a window on one monitor that has taken its baseline.
func screensWindow(t *testing.T) (*Window, *screensPlatform, *int) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{})
	np := &screensPlatform{screens: []Screen{testScreen(0)}}
	w.SetNativePlatform(np)
	events := new(int)
	w.OnEvent = func(e *Event, _ *Window) {
		if e.Type == EventScreensChanged {
			*events++
		}
	}
	DispatchScreensChanged(w)
	w.flushCommands()
	return w, np, events
}

func TestScreensPassThroughAndGuards(t *testing.T) {
	t.Parallel()
	w, np, _ := screensWindow(t)
	if got := w.Screens(); len(got) != 1 || got[0] != np.screens[0] {
		t.Errorf("Screens() = %+v, want %+v", got, np.screens)
	}

	destroyed := NewTestWindow(t, WindowCfg{})
	destroyed.SetNativePlatform(np)
	destroyed.destroyed.Store(true)
	for name, w := range map[string]*Window{
		"nil":         nil,
		"no platform": NewTestWindow(t, WindowCfg{}),
		"destroyed":   destroyed,
	} {
		if got := w.Screens(); got != nil {
			t.Errorf("%s: Screens() = %+v, want nil", name, got)
		}
		DispatchScreensChanged(w) // must not panic
	}
}

// The first check stores the baseline, and an equal list is silent.
func TestScreensChangedOnlyOnADifference(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	if *events != 0 {
		t.Fatalf("baseline sent %d events", *events)
	}
	DispatchScreensChanged(w)
	w.flushCommands()
	if *events != 0 {
		t.Fatalf("equal list sent %d events", *events)
	}
	// The window has no focus: the event still arrives.
	w.focused = false
	np.screens = []Screen{testScreen(0), testScreen(1920)}
	DispatchScreensChanged(w)
	w.flushCommands()
	if *events != 1 {
		t.Fatalf("added monitor sent %d events, want 1", *events)
	}
}

// The backend may reuse the slice it returned; the baseline is a copy.
func TestScreensChangedSeesAnInPlaceEdit(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	np.screens[0].WorkArea.Max.Y = 1040
	DispatchScreensChanged(w)
	w.flushCommands()
	if *events != 1 {
		t.Errorf("work area change sent %d events, want 1", *events)
	}
}

func TestScreensChangedBurstMakesOneCheck(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	np.screens = nil
	for range 5 {
		DispatchScreensChanged(w)
	}
	if n := w.pendingCommandCount(); n != 1 {
		t.Errorf("queued %d commands, want 1", n)
	}
	w.flushCommands()
	if *events != 1 {
		t.Errorf("burst sent %d events, want 1", *events)
	}
}

// A change during a time-travel scrub is reported on resume.
func TestScreensChangedWaitsForResume(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	w.frozen.Store(true)
	np.screens = []Screen{testScreen(1920)}
	DispatchScreensChanged(w)
	w.flushCommands()
	if *events != 0 {
		t.Fatalf("frozen window got %d events", *events)
	}
	w.resume()
	w.flushCommands()
	if *events != 1 {
		t.Errorf("resume sent %d events, want 1", *events)
	}
}

// A monitor change between an app's first read and the first check is
// reported: the read is the baseline.
func TestScreensChangedSinceFirstRead(t *testing.T) {
	t.Parallel()
	w := NewTestWindow(t, WindowCfg{})
	np := &screensPlatform{screens: []Screen{testScreen(0)}}
	w.SetNativePlatform(np)
	events := 0
	w.OnEvent = func(e *Event, _ *Window) {
		if e.Type == EventScreensChanged {
			events++
		}
	}
	DispatchScreensChanged(w)
	w.Screens() // as from OnInit, before the queued check runs
	np.screens = []Screen{testScreen(1920)}
	w.flushCommands()
	if events != 1 {
		t.Errorf("sent %d events, want 1", events)
	}
}

// A freeze that lands during the send can have dropped the event, so resume
// sends it again.
func TestScreensChangedFreezeDuringSend(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	count := w.OnEvent
	w.OnEvent = func(e *Event, win *Window) {
		count(e, win)
		if e.Type == EventScreensChanged && *events == 1 {
			win.frozen.Store(true)
		}
	}
	np.screens = []Screen{testScreen(1920)}
	DispatchScreensChanged(w)
	w.flushCommands()
	w.resume()
	w.flushCommands()
	if *events != 2 {
		t.Errorf("sent %d events, want 2", *events)
	}
}

// A freeze and a resume during the send leave the window unfrozen, but the
// event can still have been dropped, so it is sent again.
func TestScreensChangedFreezeAndResumeDuringSend(t *testing.T) {
	t.Parallel()
	w, np, events := screensWindow(t)
	w.history = &snapshotRing{}
	count := w.OnEvent
	w.OnEvent = func(e *Event, win *Window) {
		count(e, win)
		if e.Type == EventScreensChanged && *events == 1 {
			win.Freeze()
			win.resume()
		}
	}
	np.screens = []Screen{testScreen(1920)}
	DispatchScreensChanged(w)
	w.flushCommands()
	w.flushCommands()
	if *events != 2 {
		t.Errorf("sent %d events, want 2", *events)
	}
}
