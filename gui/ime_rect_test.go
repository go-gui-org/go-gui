package gui

import "testing"

// imeRectWindow builds a window that shows one view in a full-size column,
// with a spy that records the caret rect the platform receives.
func imeRectWindow(
	t *testing.T, focusID string, build func() View,
) (*Window, *imeRectSpyPlatform) {
	t.Helper()
	w := NewWindow(WindowCfg{State: new(int), Width: 400, Height: 200})
	t.Cleanup(w.WindowCleanup)
	spy := &imeRectSpyPlatform{}
	w.SetNativePlatform(spy)
	w.viewGenerator = func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{build()},
		})
	}
	w.SetFocus(focusID)
	imeRectFrame(w)
	return w, spy
}

func imeRectFrame(w *Window) {
	w.markLayoutRefresh(refreshTest)
	w.FrameFn()
}

// wantRectAtCaret checks that the reported rect is the drawn caret.
func wantRectAtCaret(t *testing.T, w *Window, spy *imeRectSpyPlatform) {
	t.Helper()
	if spy.calls == 0 {
		t.Fatal("no IME rect reported")
	}
	if !w.caretCmd.ok {
		t.Fatal("no caret recorded")
	}
	c := w.renderers[w.caretCmd.idx]
	got := [4]int32{spy.x, spy.y, spy.w, spy.h}
	want := [4]int32{imeCoord(c.X), imeCoord(c.Y), imeCoord(c.W), imeCoord(c.H)}
	if got != want {
		t.Fatalf("IME rect = %v, want the caret %v", got, want)
	}
}

// An input method that draws its own preedit sends none, so the caret rect
// must reach it before any composition (#1679).
func TestIMERectReportedWithoutPreedit(t *testing.T) {
	cases := []struct {
		name string
		cfg  InputCfg
	}{
		{"empty", InputCfg{ID: "field"}},
		{"text", InputCfg{ID: "field", Text: "hello"}},
		{"placeholder", InputCfg{ID: "field", Placeholder: "name"}},
		{"password", InputCfg{ID: "field", Text: "secret", IsPassword: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, spy := imeRectWindow(t, "field",
				func() View { return Input(c.cfg) })
			wantRectAtCaret(t, w, spy)
		})
	}
}

func TestIMERectFollowsCaret(t *testing.T) {
	w, spy := imeRectWindow(t, "field", func() View {
		return Input(InputCfg{ID: "field", Text: "hello"})
	})
	setCaret := func(pos int) {
		sm := StateMap[string, inputState](w, nsInput, capMany)
		is, _ := sm.Get("field")
		is.CursorPos = pos
		sm.Set("field", is)
		imeRectFrame(w)
	}
	setCaret(0)
	wantRectAtCaret(t, w, spy)
	start := spy.x
	setCaret(5)
	wantRectAtCaret(t, w, spy)
	if spy.x <= start {
		t.Fatalf("IME rect x = %d, want right of %d", spy.x, start)
	}
}

// The caret command is in the frame of the transform; the platform gets
// the window position.
func TestIMERectInsideTransform(t *testing.T) {
	build := func(tr Transform) func() View {
		return func() View {
			return Column(ContainerCfg{
				Width:     200,
				Height:    60,
				Sizing:    FixedFixed,
				Transform: tr,
				Content:   []View{Input(InputCfg{ID: "field"})},
			})
		}
	}
	_, plain := imeRectWindow(t, "field", build(Transform{}))
	_, moved := imeRectWindow(t, "field", build(Translate(120, 40)))
	if moved.calls == 0 {
		t.Fatal("no IME rect reported")
	}
	if moved.x != plain.x+120 || moved.y != plain.y+40 {
		t.Fatalf("IME rect = (%d, %d), want (%d, %d)",
			moved.x, moved.y, plain.x+120, plain.y+40)
	}
}

// The blink state hides the caret, not the position of it.
func TestIMERectReportedWhileBlinkOff(t *testing.T) {
	w, spy := imeRectWindow(t, "field",
		func() View { return Input(InputCfg{ID: "field"}) })
	spy.calls = 0
	w.viewState.inputCursorOn.Store(false)
	imeRectFrame(w)
	wantRectAtCaret(t, w, spy)
}

// Only a field that can take a composition has a position to report.
func TestIMERectNotReported(t *testing.T) {
	cases := []struct {
		name    string
		focusID string
		build   func() View
	}{
		{"read-only input", "field", func() View {
			return Input(InputCfg{ID: "field", Text: "a", ReadOnly: true})
		}},
		{"selectable text", "label", func() View {
			return Text(TextCfg{ID: "label", Text: "a", Focusable: true})
		}},
		{"unfocused input", "other", func() View {
			return Column(ContainerCfg{Content: []View{
				Input(InputCfg{ID: "field", Text: "a"}),
				Button(ButtonCfg{ID: "other", Label: "go"}),
			}})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, spy := imeRectWindow(t, c.focusID, c.build)
			if spy.calls != 0 {
				t.Fatalf("IMESetRect calls = %d, want 0", spy.calls)
			}
		})
	}
}

// While Go-Gui draws the preedit, the caret inside it is the one reported.
func TestIMERectComposingUsesPreeditCaret(t *testing.T) {
	w, spy := imeRectWindow(t, "field", func() View {
		return Input(InputCfg{ID: "field", Text: "ab"})
	})
	w.textMeasurer = &blockStubMeasurer{}
	imeRectFrame(w)
	before := spy.x
	w.EventFn(&Event{
		Type: EventIMEComposition, IMEText: "nihao", IMEStart: 5,
	})
	spy.calls = 0
	imeRectFrame(w)
	if spy.calls != 1 {
		t.Fatalf("IMESetRect calls = %d, want 1", spy.calls)
	}
	if spy.x <= before {
		t.Fatalf("IME rect x = %d, want right of %d", spy.x, before)
	}
}
