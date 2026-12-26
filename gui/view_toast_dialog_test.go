package gui

import (
	"testing"
	"time"
)

// Tests for #1688: a toast is drawn above an in-window dialog and stays usable.
// They are kept beside view_toast_test.go, not in it, because they all need the
// same frame-driven window setup.

// toastDialogState counts what reached the app and the toast.
type toastDialogState struct {
	appClicks int
	actions   int
}

// toastOverDialogWindow renders an app with one button, opens a dialog with
// open, then shows a persistent toast with an action button (id 1) and runs its
// enter animation to the end. A toast that has not entered has no height.
func toastOverDialogWindow(
	t *testing.T, open func(*Window),
) (*Window, *toastDialogState) {
	t.Helper()
	st := &toastDialogState{}
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID:     "app",
			Sizing: FillFill,
			Content: []View{Button(ButtonCfg{
				ID:      "under",
				Content: []View{Text(TextCfg{Text: "Under"})},
				OnClick: func(ctx EventCtx) {
					st.appClicks++
					ctx.Consume()
				},
			})},
		})
	})
	open(w)
	w.TestRender(nil)
	w.Toast(ToastCfg{
		Title:       "Saved",
		Duration:    toastPersistent,
		ActionLabel: "Undo",
		OnAction: func(ctx EventCtx) {
			st.actions++
			ctx.Consume()
		},
	})
	w.TestStep(0) // switch to the manual clock
	w.TestStep(time.Second)
	w.TestRender(nil)
	if !w.DialogIsVisible() {
		t.Fatal("dialog did not open")
	}
	return w, st
}

// messageDialog opens a message dialog, with a curtain when curtain is set.
func messageDialog(curtain Color) func(*Window) {
	return func(w *Window) {
		w.Dialog(DialogCfg{
			DialogType:   DialogMessage,
			Title:        "Title",
			Body:         "Body",
			CurtainColor: curtain,
		})
	}
}

// toastDialogCases are the in-window modal forms a toast must stay above.
var toastDialogCases = []struct {
	open func(*Window)
	name string
}{
	{name: "dialog with curtain", open: messageDialog(RGBA(0, 0, 0, 128))},
	{name: "dialog without curtain", open: messageDialog(Color{})},
	{name: "drawer", open: func(w *Window) {
		w.Drawer(DrawerCfg{Title: "Drawer", Edge: DrawerEnd})
	}},
}

// toastLayerIndex returns the index of the layer that holds the toast, or -1.
func toastLayerIndex(w *Window) int {
	for i := range w.layout.Children {
		if _, ok := w.layout.Children[i].findByID(toastBtnID(1, "dismiss")); ok {
			return i
		}
	}
	return -1
}

func TestToastLayerAboveDialog(t *testing.T) {
	w, _ := toastOverDialogWindow(t, messageDialog(RGBA(0, 0, 0, 128)))
	d := layerIndex(w, reservedDialogID)
	toast := toastLayerIndex(w)
	// Layers: app, curtain, dialog, toasts.
	if n := len(w.layout.Children); n != 4 || d != 2 || toast != 3 {
		t.Fatalf("layers = %d, dialog = %d, toast = %d, want 4, 2, 3",
			n, d, toast)
	}
}

func TestToastLayerBelowInspector(t *testing.T) {
	requireInspector(t)
	w, _ := toastOverDialogWindow(t, messageDialog(Color{}))
	w.inspectorEnabled = true
	w.TestRender(nil)
	n := len(w.layout.Children)
	if !isInspectorLayer(&w.layout.Children[n-1]) {
		t.Fatal("inspector is not the top layer")
	}
	if toast := toastLayerIndex(w); toast != n-2 {
		t.Fatalf("toast layer = %d, want %d", toast, n-2)
	}
}

func TestToastClicksOverDialog(t *testing.T) {
	for _, tc := range toastDialogCases {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := toastOverDialogWindow(t, tc.open)
			if err := w.TestClick(toastBtnID(1, "dismiss")); err != nil {
				t.Fatal(err)
			}
			if w.toasts[0].phase != toastExiting {
				t.Error("dismiss click did not start the toast exit")
			}
			if !w.DialogIsVisible() || w.dialogCfg.drawerClosing {
				t.Error("dismiss click closed the dialog")
			}

			w, st := toastOverDialogWindow(t, tc.open)
			if err := w.TestClick(toastBtnID(1, "action")); err != nil {
				t.Fatal(err)
			}
			if st.actions != 1 {
				t.Errorf("actions = %d, want 1", st.actions)
			}
			if !w.DialogIsVisible() || w.dialogCfg.drawerClosing {
				t.Error("action click closed the dialog")
			}
		})
	}
}

func TestToastHoverOverDialog(t *testing.T) {
	for _, tc := range toastDialogCases {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := toastOverDialogWindow(t, tc.open)
			// The toast layer is the container, and its first child is
			// the card. Aim at the card's body, left of the buttons: a
			// button handles hover itself.
			card := w.layout.Children[toastLayerIndex(w)].Children[0].Shape
			move := Event{
				Type:   EventMouseMove,
				MouseX: card.X + card.Width/4,
				MouseY: card.Y + card.Height/2,
			}
			w.EventFn(&move)
			w.TestRender(nil)
			if !w.toasts[0].hovered {
				t.Error("pointer over the toast did not set hovered")
			}
		})
	}
}

func TestToastFocusOverDialog(t *testing.T) {
	w, _ := toastOverDialogWindow(t, messageDialog(Color{}))
	dismiss := toastBtnID(1, "dismiss")
	if err := w.TestFocus(dismiss); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	w.TestRender(nil)
	if got := w.FocusID(); got != dismiss {
		t.Fatalf("focus = %q, want %q", got, dismiss)
	}
	if err := w.TestKey(dismiss, KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if w.toasts[0].phase != toastExiting {
		t.Error("Enter did not dismiss the toast")
	}
	if !w.DialogIsVisible() {
		t.Fatal("Enter on the toast closed the dialog")
	}
	// Run the exit to its end: the focused button goes away.
	w.TestStep(time.Second)
	w.TestRender(nil)
	if len(w.toasts) != 0 {
		t.Fatalf("toasts = %d, want 0", len(w.toasts))
	}
	d := layerIndex(w, reservedDialogID)
	if _, ok := w.layout.Children[d].findByID(w.FocusID()); !ok {
		t.Errorf("focus = %q, want a widget in the dialog", w.FocusID())
	}
}

// Tab traversal must cross from the dialog's controls into the toast's.
func TestToastTabReachesToastOverDialog(t *testing.T) {
	w, _ := toastOverDialogWindow(t, messageDialog(Color{}))
	action, dismiss := toastBtnID(1, "action"), toastBtnID(1, "dismiss")
	start := w.FocusID()
	if start == "" || start == action || start == dismiss {
		t.Fatalf("focus = %q, want a dialog control", start)
	}
	// A message dialog has few tab stops, so a short bound is enough.
	for range 5 {
		got, err := w.TestTab(TabForward)
		if err != nil {
			t.Fatal(err)
		}
		if got == action || got == dismiss {
			return
		}
	}
	t.Errorf("Tab did not reach a toast button, focus = %q", w.FocusID())
}

func TestToastEscapeClosesDialog(t *testing.T) {
	w, _ := toastOverDialogWindow(t, messageDialog(Color{}))
	if err := w.TestKey(toastBtnID(1, "dismiss"), KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if w.DialogIsVisible() {
		t.Error("Escape did not close the dialog")
	}
	if w.toasts[0].phase == toastExiting {
		t.Error("Escape dismissed the toast")
	}
}

func TestToastOverDialogKeepsAppBlocked(t *testing.T) {
	w, st := toastOverDialogWindow(t, messageDialog(Color{}))
	btn, ok := w.layout.findByID("app:under")
	if !ok {
		t.Fatal("no app button")
	}
	x := btn.Shape.X + btn.Shape.Width/2
	y := btn.Shape.Y + btn.Shape.Height/2
	for _, typ := range []EventType{EventMouseDown, EventMouseUp} {
		e := Event{Type: typ, MouseButton: MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&e)
		w.TestRender(nil)
	}
	if st.appClicks != 0 {
		t.Errorf("app clicks = %d, want 0", st.appClicks)
	}
}
