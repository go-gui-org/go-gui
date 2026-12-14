//go:build darwin && arm64 && !ios

package metal

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
)

// TestFramePumpNestedMode is a compile-time guard only; the real check
// needs Cocoa on the initial main thread and runs from TestMain via
// runMainThreadTests → runFramePumpMainThreadTests.
func TestFramePumpNestedMode(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Cocoa requires main thread; tested via TestMain")
	}
}

// runFramePumpMainThreadTests verifies the nested-runloop frame pump:
// the timer must be armed only while the main runloop runs in a nested
// mode — it must fire (and reach Go) there, also across many short runs
// of the mode, must not exist at all in NSDefaultRunLoopMode where the
// backend's own event loop owns frame timing, and must be retired by
// Destroy.
//
// Regression test for windows freezing — no repaint, no command flush,
// no terminal reflow on resize — for as long as a modal dialog or open
// menu keeps a nested AppKit runloop on the main thread. Also guards
// issue #406: the 60 Hz timer must not wake the run loop in the default
// mode, where its only act used to be an early return.
//
// Panics on failure, matching runMainThreadTests.
// Like runMainThreadTests, it has no testing.T, so its window defers
// WindowCleanup in place of gui.NewTestWindow (#1529).
func runFramePumpMainThreadTests() {
	w := gui.NewWindow(gui.WindowCfg{
		State:  new(int),
		Width:  200,
		Height: 200,
	})
	defer w.WindowCleanup()
	w.SetView(func(_ *gui.Window) gui.View {
		return gui.Rectangle(gui.RectangleCfg{
			Width:  100,
			Height: 50,
			Color:  gui.Green,
		})
	})
	b, err := New(w)
	if err != nil {
		panic("frame pump: metal.New: " + err.Error())
	}

	// metalAppFinishLaunch registers the mode observer, not a timer.
	testActivateNow()
	if testFramePumpActive() {
		panic("frame pump: timer armed outside a nested mode (issue #406)")
	}

	// The mode check runs on each run-loop entry and each timer tick,
	// so it must not allocate. It is measured inside a run of each mode:
	// with no run loop running there is no current mode, and the check
	// returns before its isEqualToString: send.
	testModeCheck("NSModalPanelRunLoopMode", appKitString("NSModalPanelRunLoopMode"), true)
	testModeCheck("NSDefaultRunLoopMode", objs.defaultMode, false)

	// Nested mode: the pump must run. 200 ms is ~12 ticks at 60 Hz, so
	// this does not depend on precise timer scheduling.
	before := framePumpCount.Load()
	testRunModalMode(200)
	if framePumpCount.Load() == before {
		panic("frame pump: no frames pumped in NSModalPanelRunLoopMode")
	}

	// Short runs: a modal or menu loop runs the mode once per event, so
	// the mode is entered and exited every few milliseconds while the
	// user moves the mouse. The pump must keep firing across those runs.
	// 5 ms runs are shorter than the 16.7 ms interval, so a timer that
	// starts again on each entry never fires (issue #1392).
	before = framePumpCount.Load()
	testRunModalModeSlices(200, 5)
	if framePumpCount.Load() == before {
		panic("frame pump: no frames pumped across short nested runs (issue #1392)")
	}

	// A second nested mode over the first (menu over a modal dialog)
	// must keep the pump armed — only the exit of the last nested mode
	// may retire the timer.
	if testNestedModesPumpStaysArmed() {
		panic("frame pump: timer disarmed while a nested mode was still active")
	}

	// Default mode: the pump must not exist, let alone pump. Frames
	// doubled here would double every frame the Go loop renders.
	before = framePumpCount.Load()
	testRunDefaultMode(200)
	if got := framePumpCount.Load(); got != before {
		panic("frame pump: pumped in NSDefaultRunLoopMode — frames doubled")
	}
	if testFramePumpActive() {
		panic("frame pump: timer left armed after returning to the default mode")
	}

	// A default-mode run inside a modal run (a modal callback that runs
	// the default mode) returns to the modal run with no entry for it. The
	// timer must stay armed through it, and frames must flow after it.
	var armedAfter bool
	var mid uint64
	ran := testRunInMode(appKitString("NSModalPanelRunLoopMode"), 100, func() {
		testRunDefaultMode(20)
		armedAfter = testFramePumpActive()
		// Count only the frames after the inner run has returned: frames
		// from before it, or from inside it, do not show that the modal
		// run pumps again.
		mid = framePumpCount.Load()
	})
	if !ran {
		panic("frame pump: one-shot timer did not fire in the modal mode")
	}
	if !armedAfter {
		panic("frame pump: timer disarmed by a default-mode run inside a modal run")
	}
	if framePumpCount.Load() <= mid {
		panic("frame pump: no frames pumped after a default-mode run inside a modal run")
	}
	// Back in no run loop: the modal run is over, so the next default
	// mode entry must retire the timer.
	testRunDefaultMode(20)
	if testFramePumpActive() {
		panic("frame pump: timer left armed after the modal run ended")
	}

	// A timer that fires outside a nested mode disarms itself and pumps
	// nothing. That happens when a nested mode returns to a default mode
	// run that was already active, so no entry disarms the timer. The
	// first case fires it in such a default mode run, the second with no
	// run loop running, where there is no current mode.
	before = framePumpCount.Load()
	ran = testRunInMode(objs.defaultMode, 50, func() {
		framePumpArm()
		framePumpFire()
	})
	if !ran {
		panic("frame pump: one-shot timer did not fire in NSDefaultRunLoopMode")
	}
	if framePumpCount.Load() != before {
		panic("frame pump: timer pumped in a default mode run")
	}
	if testFramePumpActive() {
		panic("frame pump: timer fired in a default mode run and stayed armed")
	}
	framePumpArm()
	framePumpFire()
	if framePumpCount.Load() != before {
		panic("frame pump: timer pumped with no current mode")
	}
	if testFramePumpActive() {
		panic("frame pump: timer fired with no current mode and stayed armed")
	}

	// Destroy must retire the observer; a live pump would keep pumping
	// frames for windows that no longer exist.
	b.Destroy()
	if testFramePumpActive() {
		panic("frame pump: timer still valid after Destroy")
	}
}

// testModeCheck runs mode and checks, from inside that run, that
// framePumpInNestedMode returns want and does not allocate. Panics on
// failure, matching runMainThreadTests.
func testModeCheck(name string, mode objc.ID, want bool) {
	var got bool
	var allocs float64
	ran := testRunInMode(mode, 50, func() {
		got = framePumpInNestedMode()
		allocs = testing.AllocsPerRun(100, func() { framePumpInNestedMode() })
	})
	if !ran {
		panic("frame pump: one-shot timer did not fire in " + name)
	}
	if got != want {
		panic(fmt.Sprintf("frame pump: framePumpInNestedMode in %s = %v, want %v", name, got, want))
	}
	if allocs != 0 {
		panic(fmt.Sprintf("frame pump: framePumpInNestedMode allocates %v times in %s", allocs, name))
	}
}
