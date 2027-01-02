//go:build windows && !js

package gl

import (
	"runtime"
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestRouteMessageSuppressesEraseBkgndBeforeAttach(t *testing.T) {
	t.Parallel()
	b := &Backend{}
	res, handled := b.routeMessage(wmEraseBkgnd, 0, 0)
	if !handled || res != 1 {
		t.Fatalf("routeMessage(wmEraseBkgnd) with w == nil = (%d, %v), want (1, true)", res, handled)
	}
}

func TestIsDarkColor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    gui.Color
		want bool
	}{
		{"unset", gui.Color{}, false},
		{"transparent black", gui.RGBA(0, 0, 0, 0), false},
		{"black", gui.Black, true},
		{"dark theme bg", gui.Hex(0x1e1e1e), true},
		{"mid-dark gray 100", gui.RGB(100, 100, 100), true},
		{"threshold dark gray 115", gui.RGB(115, 115, 115), true},
		{"mid-light gray 128", gui.RGB(128, 128, 128), false},
		{"light gray 176", gui.RGB(176, 176, 176), false},
		{"white", gui.White, false},
		{"warm light bg", gui.Hex(0xfaf6ee), false},
	}
	for _, tc := range cases {
		if got := isDarkColor(tc.c); got != tc.want {
			t.Errorf("%s (%v): isDarkColor = %v, want %v", tc.name, tc.c, got, tc.want)
		}
	}
}

func TestFinishWin32WindowCloaksVisibleOnly(t *testing.T) {
	for _, tc := range []struct {
		name        string
		hideBefore  bool
		wantCloaks  []bool
		wantFlag    bool
		wantVisible bool
	}{
		{"visible window cloaked before ShowWindow", false, []bool{true}, true, true},
		{"hidden window not cloaked", true, nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newPlacedWindow(t)
			hwnd := b.plat.hwnd
			w := b.plat.w
			if tc.hideBefore {
				w.Hide()
			}

			var cloakCalls []bool
			var visibleAtCloak bool
			oldDwm := dwmSetBool
			dwmSetBool = func(h, attr uintptr, v bool) bool {
				if h == hwnd && attr == dwmwaCloak {
					cloakCalls = append(cloakCalls, v)
					visibleAtCloak = windowStyle(hwnd)&wsVisible != 0
				}
				return true
			}
			t.Cleanup(func() { dwmSetBool = oldDwm })

			finishWin32Window(w, b)

			if !slices.Equal(cloakCalls, tc.wantCloaks) {
				t.Fatalf("dwmwaCloak calls = %v, want %v", cloakCalls, tc.wantCloaks)
			}
			if visibleAtCloak {
				t.Error("window was already visible when dwmwaCloak was applied")
			}
			if b.plat.cloakedForFirstFrame != tc.wantFlag {
				t.Errorf("cloakedForFirstFrame = %v, want %v", b.plat.cloakedForFirstFrame, tc.wantFlag)
			}
			if gotVisible := windowStyle(hwnd)&wsVisible != 0; gotVisible != tc.wantVisible {
				t.Errorf("wsVisible = %v, want %v", gotVisible, tc.wantVisible)
			}
		})
	}
}

func TestRealPresentWin32AndCloakLifecycle(t *testing.T) {
	openSoftCloaked := func(t *testing.T, withView bool) (*Backend, *gui.Window, *[]string) {
		t.Helper()
		runtime.LockOSThread()
		t.Cleanup(runtime.UnlockOSThread)

		w := gui.NewTestWindow(t, gui.WindowCfg{Width: 320, Height: 200})
		w.Hide()
		var rep windowReports
		b, err := newSoftWin32(w, &rep, nil)
		if err != nil {
			t.Skipf("newSoftWin32 unavailable: %v", err)
		}
		t.Cleanup(func() { b.Destroy() })
		b.attachWin32(w)
		if withView {
			w.SetView(func(_ *gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{})
			})
		} else {
			for w.FrameFn() {
			}
		}

		hwnd := b.plat.hwnd
		var order []string
		oldFlush, oldDwm := dwmFlush, dwmSetBool
		dwmFlush = func() {
			if !b.plat.cloakedForFirstFrame {
				t.Error("uncloaked before dwmFlush ran")
			}
			order = append(order, "flush")
		}
		dwmSetBool = func(h, attr uintptr, v bool) bool {
			if h == hwnd && attr == dwmwaCloak && !v {
				order = append(order, "uncloak")
			}
			return true
		}
		t.Cleanup(func() {
			dwmFlush, dwmSetBool = oldFlush, oldDwm
		})
		b.plat.cloakedForFirstFrame = true
		return b, w, &order
	}

	t.Run("real soft present flushes and uncloaks", func(t *testing.T) {
		b, w, order := openSoftCloaked(t, true)
		if !b.stepWin32Frame(w) {
			t.Fatal("stepWin32Frame = false, want true")
		}
		want := []string{"flush", "uncloak"}
		if !slices.Equal(*order, want) {
			t.Fatalf("order = %v, want %v", *order, want)
		}
		if b.plat.cloakedForFirstFrame {
			t.Error("cloakedForFirstFrame still true after real presentWin32")
		}
		// Subsequent frames do not flush or uncloak again.
		w.InvalidateRender()
		b.stepWin32Frame(w)
		if !slices.Equal(*order, want) {
			t.Fatalf("second frame ran extra cloak ops: %v", *order)
		}
	})

	t.Run("failed soft present retries then uncloaks after cap", func(t *testing.T) {
		b, w, order := openSoftCloaked(t, true)
		b.physW, b.physH = 0, 0 // force sp.present to fail

		for attempt := 1; attempt < maxCloakPresentFailures; attempt++ {
			if b.stepWin32Frame(w) {
				t.Fatalf("attempt %d: stepWin32Frame = true, want false so loop yields instead of tight-spinning", attempt)
			}
			if !b.plat.cloakedForFirstFrame {
				t.Fatalf("attempt %d: uncloaked before failure cap", attempt)
			}
			if len(*order) != 0 {
				t.Fatalf("attempt %d: unexpected flush/uncloak %v", attempt, *order)
			}
		}

		// Final failure hits maxCloakPresentFailures and uncloaks without flushing.
		if !b.stepWin32Frame(w) {
			t.Fatal("cap attempt: stepWin32Frame = false, want true once uncloaked")
		}
		if !slices.Equal(*order, []string{"uncloak"}) {
			t.Fatalf("order after failure cap = %v, want [uncloak]", *order)
		}
		if b.plat.cloakedForFirstFrame {
			t.Error("cloakedForFirstFrame still true after failure cap")
		}
	})

	t.Run("FrameFn false uncloaks without flush", func(t *testing.T) {
		b, w, order := openSoftCloaked(t, false)
		if b.stepWin32Frame(w) {
			t.Fatal("stepWin32Frame = true with no dirty frame, want false")
		}
		if !slices.Equal(*order, []string{"uncloak"}) || b.plat.cloakedForFirstFrame {
			t.Fatalf("fallback uncloak failed: order=%v flag=%v", *order, b.plat.cloakedForFirstFrame)
		}
	})

	t.Run("WM_SIZE defers live repaint while cloaked", func(t *testing.T) {
		b, _, order := openSoftCloaked(t, true)
		b.handleMessage(wmSize, 0, 0)
		if !b.plat.cloakedForFirstFrame || len(*order) != 0 {
			t.Fatalf("WM_SIZE uncloaked early: flag=%v order=%v", b.plat.cloakedForFirstFrame, *order)
		}
	})

	t.Run("minimized window stays cloaked on FrameFn false", func(t *testing.T) {
		b, w, order := openSoftCloaked(t, false)
		pShowWindow.Call(b.plat.hwnd, swMinimize)
		if !isIconic(b.plat.hwnd) {
			t.Skip("WM did not minimize test window")
		}
		if b.stepWin32Frame(w) {
			t.Fatal("stepWin32Frame = true while minimized, want false")
		}
		if !b.plat.cloakedForFirstFrame || len(*order) != 0 {
			t.Fatalf("minimized window uncloaked unpainted: flag=%v order=%v", b.plat.cloakedForFirstFrame, *order)
		}
	})

	t.Run("ShowWindow keeps cloak and HideWindow clears it", func(t *testing.T) {
		b, _, order := openSoftCloaked(t, false)
		np := &nativePlatform{b: b}

		np.ShowWindow()
		if !b.plat.cloakedForFirstFrame || len(*order) != 0 {
			t.Fatalf("ShowWindow uncloaked early: flag=%v order=%v", b.plat.cloakedForFirstFrame, *order)
		}

		np.HideWindow()
		if b.plat.cloakedForFirstFrame || !slices.Equal(*order, []string{"uncloak"}) {
			t.Fatalf("HideWindow did not clear cloak: flag=%v order=%v", b.plat.cloakedForFirstFrame, *order)
		}
	})

	t.Run("Destroy does not uncloak before destroying HWND", func(t *testing.T) {
		runtime.LockOSThread()
		t.Cleanup(runtime.UnlockOSThread)

		w := gui.NewTestWindow(t, gui.WindowCfg{Width: 320, Height: 200})
		w.Hide()
		var rep windowReports
		b, err := newSoftWin32(w, &rep, nil)
		if err != nil {
			t.Skipf("newSoftWin32 unavailable: %v", err)
		}
		hwnd := b.plat.hwnd
		b.plat.cloakedForFirstFrame = true

		var uncloaked bool
		oldDwm := dwmSetBool
		dwmSetBool = func(h, attr uintptr, v bool) bool {
			if h == hwnd && attr == dwmwaCloak && !v {
				uncloaked = true
			}
			return true
		}
		t.Cleanup(func() { dwmSetBool = oldDwm })

		b.Destroy()
		if uncloaked {
			t.Error("Destroy uncloaked window before destroying HWND")
		}
	})
}

func TestOpenWin32WindowPresetsImmersiveDarkModeFromBgColor(t *testing.T) {
	type dwmCall struct {
		attr uintptr
		val  bool
	}

	for _, tc := range []struct {
		name      string
		bg        gui.Color
		wantDark  bool
		wantCalls []dwmCall
	}{
		{"dark BgColor pre-sets dark mode", gui.Hex(0x1e1e1e), true, []dwmCall{{attr: dwmwaUseImmersiveDarkMode, val: true}}},
		{"light gray 176 keeps light mode", gui.RGB(176, 176, 176), false, nil},
		{"light BgColor keeps light mode", gui.Hex(0xffffff), false, nil},
		{"unset BgColor keeps light mode", gui.Color{}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime.LockOSThread()
			t.Cleanup(runtime.UnlockOSThread)
			var calls []dwmCall
			oldDwm := dwmSetBool
			dwmSetBool = func(_, attr uintptr, v bool) bool {
				calls = append(calls, dwmCall{attr: attr, val: v})
				return true
			}
			t.Cleanup(func() { dwmSetBool = oldDwm })

			w := gui.NewTestWindow(t, gui.WindowCfg{Width: 320, Height: 200, BgColor: tc.bg})
			var rep windowReports
			b, err := openWin32Window(w, false, &rep)
			if err != nil {
				t.Skipf("openWin32Window unavailable: %v", err)
			}
			t.Cleanup(func() { b.plat.destroy() })

			if b.plat.titlebarDark != tc.wantDark {
				t.Errorf("titlebarDark = %v, want %v", b.plat.titlebarDark, tc.wantDark)
			}
			if !slices.Equal(calls, tc.wantCalls) {
				t.Errorf("DWM calls = %+v, want %+v", calls, tc.wantCalls)
			}
			if tc.wantDark {
				// Explicit TitlebarDark(false) must override the dark BgColor preset.
				(&nativePlatform{b: b}).TitlebarDark(false)
				if b.plat.titlebarDark {
					t.Error("titlebarDark = true after TitlebarDark(false), want false")
				}
				if len(calls) < 2 || calls[len(calls)-1] != (dwmCall{attr: dwmwaUseImmersiveDarkMode, val: false}) {
					t.Errorf("TitlebarDark(false) did not push light mode: calls = %+v", calls)
				}
			}
		})
	}
}
