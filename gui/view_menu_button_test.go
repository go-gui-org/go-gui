package gui

import (
	"errors"
	"testing"
)

type menuButtonRec struct {
	picked  []string
	dismiss []DismissReason
}

// menuButtonWindow renders a MenuButton inside a "pane" scope. Effective
// IDs: pane:mb (widget), pane:mb:button, pane:mb:popup (menu), and the
// items under the menu.
func menuButtonWindow(t *testing.T, mod func(*MenuButtonCfg)) (*Window, *menuButtonRec) {
	t.Helper()
	rec := &menuButtonRec{}
	w := NewTestWindow(t, WindowCfg{State: new(string)})
	view := func(w *Window) View {
		cfg := MenuButtonCfg{
			ID:    "mb",
			Label: "Actions",
			Items: []MenuItemCfg{
				{ID: "a", Text: "Alpha"},
				{ID: "b", Text: "Beta"},
				{ID: "c", Text: "Gamma", Submenu: []MenuItemCfg{
					{ID: "c1", Text: "Inner"},
				}},
			},
			Action: func(id string, _ EventCtx) { rec.picked = append(rec.picked, id) },
			OverlayCfg: OverlayCfg{
				OnDismiss: func(r DismissReason, _ *Window) {
					rec.dismiss = append(rec.dismiss, r)
				},
			},
		}
		if mod != nil {
			mod(&cfg)
		}
		// A Row, so the open menu hangs below both buttons and covers
		// neither.
		return Row(ContainerCfg{
			ID: "pane", Sizing: FillFill,
			Content: []View{
				MenuButton(w, cfg),
				Button(ButtonCfg{ID: "other", Label: "Other"}),
			},
		})
	}
	w.TestRender(view)
	return w, rec
}

const (
	mbID    = "pane:mb"
	mbBtn   = "pane:mb:button"
	mbPopup = "pane:mb:popup"
)

func TestMenuButtonClickOpensAndSelectsFirst(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("open before any click")
	}
	if err := w.TestClick(mbBtn); err != nil {
		t.Fatal(err)
	}
	if !MenuButtonIsOpen(mbID, w) {
		t.Fatal("click did not open")
	}
	if got := StateReadOr(w, nsMenu, mbPopup, ""); got != "a" {
		t.Fatalf("selected item = %q, want a", got)
	}
	if !w.IsFocus(mbPopup) {
		t.Fatalf("focus = %q, want the menu", w.FocusID())
	}
}

func TestMenuButtonSecondClickCloses(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	if err := w.TestClick(mbBtn); err != nil {
		t.Fatal(err)
	}
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("second click left it open")
	}
}

func TestMenuButtonPickClosesRestoresFocusAndReports(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	if err := w.TestClick(ScopeID(mbPopup, "b")); err != nil {
		t.Fatal(err)
	}
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("pick left the menu open")
	}
	if w.FocusID() != mbBtn {
		t.Fatalf("focus = %q, want the button", w.FocusID())
	}
	if len(rec.picked) != 1 || rec.picked[0] != "b" {
		t.Fatalf("picked = %v", rec.picked)
	}
	if len(rec.dismiss) != 1 || rec.dismiss[0] != DismissSelect {
		t.Fatalf("dismiss = %v, want [DismissSelect]", rec.dismiss)
	}
}

func TestMenuButtonKeyboardPick(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	if err := w.TestKey(mbPopup, KeyDown, ModNone); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey(mbPopup, KeyEnter, ModNone); err != nil {
		t.Fatal(err)
	}
	if len(rec.picked) != 1 || rec.picked[0] != "b" {
		t.Fatalf("picked = %v, want [b]", rec.picked)
	}
	if MenuButtonIsOpen(mbID, w) || w.FocusID() != mbBtn {
		t.Fatalf("open=%v focus=%q", MenuButtonIsOpen(mbID, w), w.FocusID())
	}
}

func TestMenuButtonEscapeClosesAndReports(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	if err := w.TestKey(mbPopup, KeyEscape, ModNone); err != nil {
		t.Fatal(err)
	}
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("Escape left it open")
	}
	if w.FocusID() != mbBtn {
		t.Fatalf("focus = %q, want the button", w.FocusID())
	}
	if len(rec.dismiss) != 1 || rec.dismiss[0] != DismissEscape {
		t.Fatalf("dismiss = %v", rec.dismiss)
	}
}

func TestMenuButtonEscapeDisabledKeepsOpen(t *testing.T) {
	w, rec := menuButtonWindow(t, func(c *MenuButtonCfg) { c.EscapeDisabled = true })
	if err := w.TestClick(mbBtn); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey(mbPopup, KeyDown, ModNone); err != nil {
		t.Fatal(err)
	}
	// Drive the key through the menu's own handler, to see whether it is
	// claimed.
	e := &Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(e)
	w.settle()
	if e.IsHandled {
		t.Fatal("Escape was swallowed")
	}
	if !MenuButtonIsOpen(mbID, w) || len(rec.dismiss) != 0 {
		t.Fatalf("open=%v dismiss=%v", MenuButtonIsOpen(mbID, w), rec.dismiss)
	}
	if got := StateReadOr(w, nsMenu, mbPopup, ""); got != "b" {
		t.Fatalf("selected item = %q, want b", got)
	}
}

func TestMenuButtonDownKeyOpens(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	if err := w.TestFocus(mbBtn); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey(mbBtn, KeyDown, ModNone); err != nil {
		t.Fatal(err)
	}
	if !MenuButtonIsOpen(mbID, w) || !w.IsFocus(mbPopup) {
		t.Fatalf("open=%v focus=%q", MenuButtonIsOpen(mbID, w), w.FocusID())
	}
}

func TestMenuButtonEnterOpens(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	_ = w.TestFocus(mbBtn)
	if err := w.TestKey(mbBtn, KeyEnter, ModNone); err != nil {
		t.Fatal(err)
	}
	if !MenuButtonIsOpen(mbID, w) {
		t.Fatal("Enter did not open")
	}
}

func TestMenuButtonFocusLossClosesAsOutside(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	if err := w.TestClick("pane:other"); err != nil {
		t.Fatal(err)
	}
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("press elsewhere left it open")
	}
	if len(rec.dismiss) != 1 || rec.dismiss[0] != DismissOutside {
		t.Fatalf("dismiss = %v", rec.dismiss)
	}
}

func TestMenuButtonSubmenuItemKeepsOpen(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	_ = w.TestClick(ScopeID(mbPopup, "c"))
	if len(rec.picked) != 1 || rec.picked[0] != "c" {
		t.Fatalf("picked = %v, want [c]: Action runs for a submenu item", rec.picked)
	}
	if !MenuButtonIsOpen(mbID, w) {
		t.Fatal("opening a submenu closed the menu")
	}
	if len(rec.dismiss) != 0 {
		t.Fatalf("dismiss = %v", rec.dismiss)
	}
}

func TestMenuButtonDisabledDoesNotOpen(t *testing.T) {
	w, _ := menuButtonWindow(t, func(c *MenuButtonCfg) { c.Disabled = true })
	// The harness refuses a disabled target. Seeing that error proves the
	// click reached the button and was not lost to a wrong ID.
	if err := w.TestClick(mbBtn); !errors.Is(err, ErrTestDisabled) {
		t.Fatalf("click error = %v, want ErrTestDisabled", err)
	}
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("disabled button opened")
	}
}

func TestMenuButtonDisabledWhileOpenCloses(t *testing.T) {
	disabled := false
	w, _ := menuButtonWindow(t, func(c *MenuButtonCfg) { c.Disabled = disabled })
	if err := w.TestClick(mbBtn); err != nil {
		t.Fatal(err)
	}
	if !MenuButtonIsOpen(mbID, w) {
		t.Fatal("did not open")
	}
	disabled = true
	// A new pass with the button now disabled.
	w.InvalidateLayout()
	w.settle()
	w.settle()
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("menu stayed open on a disabled button")
	}
	if _, err := w.testTarget(mbPopup); err == nil {
		t.Fatal("menu panel is still built")
	}
}

func TestMenuButtonPickAfterShowFromCodeFocusesButton(t *testing.T) {
	w, rec := menuButtonWindow(t, nil)
	// Something else holds focus when code opens the menu.
	if err := w.TestFocus("pane:other"); err != nil {
		t.Fatal(err)
	}
	MenuButtonShow(mbID, w)
	w.settle()
	if err := w.TestClick(ScopeID(mbPopup, "a")); err != nil {
		t.Fatal(err)
	}
	if len(rec.picked) != 1 {
		t.Fatalf("picked = %v", rec.picked)
	}
	if w.FocusID() != mbBtn {
		t.Fatalf("focus = %q, want the button", w.FocusID())
	}
}

func TestMenuButtonReopenStartsAtFirstItem(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	_ = w.TestClick(mbBtn)
	_ = w.TestKey(mbPopup, KeyDown, ModNone)
	_ = w.TestKey(mbPopup, KeyEscape, ModNone)
	_ = w.TestClick(mbBtn)
	if got := StateReadOr(w, nsMenu, mbPopup, ""); got != "a" {
		t.Fatalf("selected item = %q, want a", got)
	}
}

func TestMenuButtonShowAndDismissFromCode(t *testing.T) {
	w, _ := menuButtonWindow(t, nil)
	MenuButtonShow(mbID, w)
	w.settle()
	if !MenuButtonIsOpen(mbID, w) {
		t.Fatal("Show did not open")
	}
	MenuButtonDismiss(mbID, w)
	w.settle()
	if MenuButtonIsOpen(mbID, w) {
		t.Fatal("Dismiss did not close")
	}
}

// An item Action that clears focus does not leave the widget Action with
// no focused control.
func TestMenuButtonPickRestoresFocusAfterItemClearsIt(t *testing.T) {
	var focusInAction string
	w, _ := menuButtonWindow(t, func(c *MenuButtonCfg) {
		c.Items = []MenuItemCfg{{
			ID: "a", Text: "Alpha",
			Action: func(_ *MenuItemCfg, ctx EventCtx) { ctx.Window.ClearFocus() },
		}}
		c.Action = func(_ string, ctx EventCtx) { focusInAction = ctx.Window.FocusID() }
	})
	_ = w.TestClick(mbBtn)
	if err := w.TestClick(ScopeID(mbPopup, "a")); err != nil {
		t.Fatal(err)
	}
	if focusInAction != mbBtn || w.FocusID() != mbBtn {
		t.Fatalf("focus in Action = %q, after = %q, want the button",
			focusInAction, w.FocusID())
	}
}

// Enter on an item bound to a command runs the command, as a click does.
func TestMenuButtonKeyboardRunsCommandItem(t *testing.T) {
	ran := 0
	w, rec := menuButtonWindow(t, func(c *MenuButtonCfg) {
		c.Items = []MenuItemCfg{{ID: "save", CommandID: "save-cmd"}}
	})
	if err := w.RegisterCommand(Command{
		ID: "save-cmd", Label: "Save",
		Execute: func(*Event, *Window) { ran++ },
	}); err != nil {
		t.Fatal(err)
	}
	_ = w.TestClick(mbBtn)
	if err := w.TestKey(mbPopup, KeyEnter, ModNone); err != nil {
		t.Fatal(err)
	}
	if ran != 1 || len(rec.picked) != 1 {
		t.Fatalf("command ran %d times, picked %v", ran, rec.picked)
	}
}

// FloatZIndex reaches the menu panel.
func TestMenuButtonFloatZIndexReachesPanel(t *testing.T) {
	w, _ := menuButtonWindow(t, func(c *MenuButtonCfg) { c.FloatZIndex = 10 })
	_ = w.TestClick(mbBtn)
	ly, err := w.testTarget(mbPopup)
	if err != nil {
		t.Fatal(err)
	}
	if got := ly.Shape.FloatZIndex; got != 10 {
		t.Fatalf("panel FloatZIndex = %d, want 10", got)
	}
}
