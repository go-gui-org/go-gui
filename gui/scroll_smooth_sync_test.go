package gui

import (
	"math"
	"testing"
	"time"
)

// Tests for the frame-synchronous smooth-scroll step (#1388): FrameFn
// steps the eases by the real time since the last step, and the
// background tick yields while it does.

// syncClock switches a bare test window to the manual clock and returns
// a function that moves it forward. The sync step and the background
// tick both read the window clock, so a test controls both with it.
func syncClock(w *Window) func(time.Duration) {
	w.manualBase = time.Unix(1_000, 0)
	w.manualClock.Store(true)
	return func(d time.Duration) { w.manualOffset.Add(int64(d)) }
}

// bgTick runs one background tick of the smoother at the window clock
// with dt, then runs the commands it queued, as the main loop would.
// It reports what Update returned.
func bgTick(w *Window, dt time.Duration) bool {
	deferred := make([]queuedCommand, 0, 2)
	ac := newAnimationCommands(&deferred)
	ac.now = w.clockNow()
	updated := w.scrollSmooth.Update(w, float32(dt.Seconds()), &ac)
	for i := range deferred {
		if deferred[i].windowFn != nil {
			deferred[i].windowFn(w)
		}
	}
	return updated
}

// easedAfter is where a wheel ease from 0 toward target is after it
// ran for d in total: the exponential ease has no memory, so any split
// of d into steps gives the same value.
func easedAfter(target float32, d time.Duration) float32 {
	return target * float32(1-math.Exp(-d.Seconds()/float64(scrollSmoothTau)))
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-3 }

func TestScrollSyncDT(t *testing.T) {
	t0 := time.Unix(1_000, 0)
	cases := []struct {
		name     string
		lastStep time.Time
		now      time.Time
		want     float32
		wantOK   bool
	}{
		{"first step takes the nominal cycle", time.Time{}, t0,
			float32(animationCycle.Seconds()), true},
		{"under the floor skips", t0, t0.Add(500 * time.Microsecond), 0, false},
		{"zero elapsed skips", t0, t0, 0, false},
		{"real elapsed time", t0, t0.Add(8 * time.Millisecond), 0.008, true},
		{"capped after a stall", t0, t0.Add(200 * time.Millisecond),
			float32(scrollSyncMaxStep.Seconds()), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := scrollSyncDT(c.lastStep, c.now)
			if ok != c.wantOK || !near(got, c.want) {
				t.Fatalf("scrollSyncDT = %v, %v; want %v, %v", got, ok, c.want, c.wantOK)
			}
		})
	}
}

func TestScrollSyncOwns(t *testing.T) {
	t0 := time.Unix(1_000, 0)
	if scrollSyncOwns(time.Time{}, t0) {
		t.Error("no FrameFn visit yet, but the sync path owns the stepping")
	}
	if !scrollSyncOwns(t0, t0.Add(scrollSyncStale-time.Millisecond)) {
		t.Error("a recent visit does not own the stepping")
	}
	if scrollSyncOwns(t0, t0.Add(scrollSyncStale)) {
		t.Error("a stale visit still owns the stepping")
	}
}

// The first frame after the arm moves the content: the sync step at the
// start of FrameFn applies before the frame builds, with no wait for a
// background tick to queue the value.
func TestScrollSyncFirstStepNoLag(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	got, _ := w.scrollY().Get("s")
	if want := easedAfter(-200, animationCycle); !near(got, want) {
		t.Fatalf("offset after the first frame = %v, want %v", got, want)
	}
	if !w.layoutPending() {
		t.Fatal("a sync step that moved the offset did not ask for a layout")
	}
}

// Each frame steps the ease once, though the background tick also runs
// every frame: the tick yields to the sync path, and the sync path
// measures from the tick's step, so no time is stepped twice.
func TestScrollSyncOneStepPerFrame(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	const frame = 8 * time.Millisecond // 120 Hz
	const frames = 5
	for i := range frames {
		advance(frame)
		stepped := bgTick(w, frame)
		// Frame 1: no FrameFn visit yet, so the tick steps, and the sync
		// step right after it finds no time left to step. From then on
		// the tick yields.
		if want := i == 0; stepped != want {
			t.Fatalf("frame %d: background tick stepped = %v, want %v", i+1, stepped, want)
		}
		w.stepScrollSmoothSync()
	}
	got, _ := w.scrollY().Get("s")
	if want := easedAfter(-200, frames*frame); !near(got, want) {
		t.Fatalf("offset after %d frames = %v, want %v (one step per frame)", frames, got, want)
	}
}

// When the frames stop, the background tick takes the stepping back
// after scrollSyncStale, so an ease never stalls.
func TestScrollSyncFallbackWhenFramesStop(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	after, _ := w.scrollY().Get("s")

	advance(50 * time.Millisecond)
	if bgTick(w, 16*time.Millisecond) {
		t.Fatal("background tick stepped while FrameFn owns the stepping")
	}
	if v, _ := w.scrollY().Get("s"); v != after {
		t.Fatalf("offset moved from %v to %v while the tick yields", after, v)
	}

	advance(scrollSyncStale) // well past scrollSyncStale since the visit
	if !bgTick(w, 16*time.Millisecond) {
		t.Fatal("background tick did not take over after the frames stopped")
	}
	if v, _ := w.scrollY().Get("s"); v >= after {
		t.Fatalf("offset %v did not move on from %v after the fallback", v, after)
	}
}

// A hidden window draws no frames: its sync step does nothing, and the
// background tick steps even right after a FrameFn visit.
func TestScrollSyncOccludedLeavesTickStepping(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	w.occluded.Store(true)
	before, _ := w.scrollY().Get("s")
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	if v, _ := w.scrollY().Get("s"); v != before {
		t.Fatalf("hidden window's sync step moved the offset to %v", v)
	}
	if !bgTick(w, 8*time.Millisecond) {
		t.Fatal("background tick yielded on a hidden window")
	}
}

// Driven only by the sync path, an ease reaches its target exactly,
// stops, and drops its entries. Once stopped, a frame asks for nothing.
func TestScrollSyncSettlesAndRetires(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	ss := w.scrollSmooth
	prev := float32(0)
	frames := 0
	for ; frames < 100 && !ss.stopped; frames++ {
		advance(16 * time.Millisecond)
		w.stepScrollSmoothSync()
		v, _ := w.scrollY().Get("s")
		if v > prev || v < -200 {
			t.Fatalf("frame %d: offset %v after %v (not monotonic toward -200)", frames, v, prev)
		}
		prev = v
	}
	if !ss.stopped {
		t.Fatal("ease did not stop in 100 frames")
	}
	if v, _ := w.scrollY().Get("s"); v != -200 {
		t.Fatalf("final offset = %v, want -200", v)
	}
	if len(ss.entries) != 0 {
		t.Fatalf("%d entries kept after the ease retired", len(ss.entries))
	}
	if frames < 3 || frames > 40 {
		t.Fatalf("settled in %d frames, want an ease of 3..40", frames)
	}
	w.refresh.Store(0)
	advance(16 * time.Millisecond)
	w.stepScrollSmoothSync()
	if w.refreshPending() {
		t.Fatal("a stopped ease asked for a frame")
	}
}

// A new ease after a stopped one starts with the nominal first step, not
// with a dt measured from the old ease's last step.
func TestScrollSyncRearmResetsStepTimes(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	scrollSmoothBy(w, layout, scrollAxisY, -200)
	for range 100 {
		if w.scrollSmooth.stopped {
			break
		}
		advance(16 * time.Millisecond)
		w.stepScrollSmoothSync()
	}
	advance(time.Second)
	if !scrollSmoothBy(w, layout, scrollAxisY, -100) {
		t.Fatal("second ease did not arm")
	}
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	got, _ := w.scrollY().Get("s")
	if want := -200 + easedAfter(-100, animationCycle); !near(got, want) {
		t.Fatalf("offset after the re-armed first frame = %v, want %v", got, want)
	}
}

// A fling stepped by the sync path stops on the scroll edge it reaches,
// as on the background path (TestFlingStopsAtEdge).
func TestScrollSyncFlingStopsAtEdge(t *testing.T) {
	w := panWindow()
	advance := syncClock(w)
	ly, _ := findScrollLayout(w, "1")
	maxOffset := scrollMaxOffsetY(ly)
	w.scrollY().Set("1", maxOffset+5) // 5 px from the end
	if !scrollMomentumStart(w, "1", scrollAxisY, -3000) {
		t.Fatal("fling toward the end did not start")
	}
	advance(16 * time.Millisecond)
	w.stepScrollSmoothSync()
	if got := offsetY(w); got != maxOffset {
		t.Fatalf("offset after one frame = %v, want the edge %v", got, maxOffset)
	}
	if flingArmed(w) {
		t.Fatal("fling still running on the edge")
	}
	for range 10 {
		advance(16 * time.Millisecond)
		w.stepScrollSmoothSync()
	}
	if got := offsetY(w); got != maxOffset {
		t.Fatalf("offset left the edge: %v, want %v", got, maxOffset)
	}
	if !w.scrollSmooth.stopped {
		t.Fatal("fling on the edge did not stop")
	}
}

// Under TestStep the frame's sync step runs too: the ease moves one step
// per TestStep and the sync path claims the stepping (the gap #1383
// left, where the manual clock skipped it).
func TestStepReachesScrollSync(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID:         "list",
			Scrollable: true,
			Sizing:     FixedFixed,
			Width:      100,
			Height:     100,
			Content: []View{Rectangle(RectangleCfg{
				Sizing: FixedFixed, Width: 100, Height: 1000,
			})},
		})
	})
	// Switch to the manual clock before the arm: an arm on the live
	// clock starts the wall-clock animation goroutine, which could tick
	// the ease once before the first TestStep stops it.
	w.TestStep(0)
	ly, ok := findScrollLayout(w, "list")
	if !ok {
		t.Fatal("scroll container not found")
	}
	if !scrollSmoothBy(w, ly, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	// The theme's multiplier and the range clamp set the target; read it.
	w.animMu.Lock()
	target := w.scrollSmooth.findEntry("list", scrollAxisY).target
	w.animMu.Unlock()
	const frames = 4
	stepFor(w, frames)
	w.animMu.Lock()
	lastSync := w.scrollSmooth.lastSync
	w.animMu.Unlock()
	if lastSync.IsZero() {
		t.Fatal("TestStep's FrameFn did not reach the sync step")
	}
	got, _ := w.scrollY().Get("list")
	if want := easedAfter(target, frames*stepFrame); !near(got, want) {
		t.Fatalf("offset after %d steps = %v, want %v", frames, got, want)
	}
}

// A frame that comes too soon to step still asks for the next frame
// while the ease runs. Without the ask, a backend that idles when
// FrameFn draws nothing (Metal) would block, and the background tick,
// which yields to the visit, would not wake it: the ease would stop for
// scrollSyncStale.
func TestScrollSyncSkippedFrameKeepsFramesGoing(t *testing.T) {
	layout, w := makeScrollLayout("s", 100, 100, 100, 1000)
	advance := syncClock(w)
	if !scrollSmoothBy(w, layout, scrollAxisY, -200) {
		t.Fatal("ease did not arm")
	}
	advance(8 * time.Millisecond)
	w.stepScrollSmoothSync()
	stepped, _ := w.scrollY().Get("s")

	w.refresh.Store(0)
	advance(scrollSyncMinStep / 2)
	w.stepScrollSmoothSync()
	if v, _ := w.scrollY().Get("s"); v != stepped {
		t.Fatalf("a frame under the floor stepped: %v, want %v", v, stepped)
	}
	if !w.layoutPending() {
		t.Fatal("a skipped frame during an ease did not ask for the next frame")
	}
}
