package gui

import "testing"

// Tests for DialogCfg.ClickOutsideDismiss (#1724). The window is 800x600 and the
// dialog sits in its middle, so (10, 10) is outside the card.

// outsideState counts what reached the app and the dialog callbacks.
type outsideState struct {
	cancels int
	downs   int
	ups     int
}

// outsideDialog renders an app that counts its presses and releases, then opens
// cfg over it.
func outsideDialog(t *testing.T, cfg DialogCfg) (*Window, *outsideState) {
	t.Helper()
	st := &outsideState{}
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID:        "app",
			Sizing:    FillFill,
			OnClick:   func(ctx EventCtx) { st.downs++; ctx.Consume() },
			OnMouseUp: func(EventCtx) { st.ups++ },
		})
	})
	cfg.OnCancelNo = func(*Window) { st.cancels++ }
	w.Dialog(cfg)
	w.TestRender(nil)
	return w, st
}

// pressRelease presses and releases btn at (x, y), with a frame after each.
func pressRelease(w *Window, btn MouseButton, x, y float32) {
	pressAt(w, btn, x, y)
	releaseAt(w, btn, x, y)
	w.TestRender(nil)
}

func TestDialogClickOutside(t *testing.T) {
	cases := []struct {
		name      string
		cfg       DialogCfg
		btn       MouseButton
		wantOpen  bool
		wantCalls int
	}{
		{"off keeps the dialog", DialogCfg{Title: "t"}, MouseLeft, true, 0},
		{"on closes it", DialogCfg{Title: "t", ClickOutsideDismiss: true},
			MouseLeft, false, 1},
		{"over a curtain", DialogCfg{Title: "t", ClickOutsideDismiss: true,
			CurtainColor: RGBA(0, 0, 0, 120)}, MouseLeft, false, 1},
		{"independent of Escape", DialogCfg{Title: "t", ClickOutsideDismiss: true,
			EscapeDisabled: true}, MouseLeft, false, 1},
		{"right press", DialogCfg{Title: "t", ClickOutsideDismiss: true},
			MouseRight, true, 0},
		{"drawer ignores it", DialogCfg{DialogType: DialogDrawer,
			ClickOutsideDismiss: true}, MouseLeft, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, st := outsideDialog(t, c.cfg)
			pressRelease(w, c.btn, 10, 10)
			if got := w.DialogIsVisible(); got != c.wantOpen {
				t.Errorf("dialog open = %v, want %v", got, c.wantOpen)
			}
			if st.cancels != c.wantCalls {
				t.Errorf("OnCancelNo ran %d times, want %d", st.cancels, c.wantCalls)
			}
			if st.downs != 0 || st.ups != 0 {
				t.Errorf("app got %d presses and %d releases, want none",
					st.downs, st.ups)
			}
		})
	}
}

// A press on the card, and on anything drawn above the dialog, is not outside.
func TestDialogClickOutsideKeepsInsidePresses(t *testing.T) {
	custom := func(*Window) View {
		return Select(SelectCfg{ID: "sel", Items: []string{"a", "b", "c", "d"},
			OnSelect: func([]string, EventCtx) {}})
	}
	cfg := DialogCfg{DialogType: DialogCustom, CustomView: custom,
		ClickOutsideDismiss: true}

	t.Run("card", func(t *testing.T) {
		w, _ := outsideDialog(t, cfg)
		s := popupShape(reservedDialogID)(t, w)
		pressRelease(w, MouseLeft, s.X+1, s.Y+1)
		if !w.DialogIsVisible() {
			t.Error("a press inside the card closed the dialog")
		}
	})

	t.Run("dropdown below the card", func(t *testing.T) {
		w, _ := outsideDialog(t, cfg)
		openDropdown(nsSelect, w.ResolveID("sel")[0])(w)
		w.InvalidateLayout()
		w.settle()
		card := popupShape(reservedDialogID)(t, w)
		drop := popupShape(ScopeID(w.ResolveID("sel")[0], "dropdown"))(t, w)
		x, y := drop.X+drop.Width/2, drop.Y+drop.Height-2
		if y <= card.Y+card.Height {
			t.Fatal("the dropdown does not reach past the card")
		}
		pressRelease(w, MouseLeft, x, y)
		if !w.DialogIsVisible() {
			t.Error("a press on the dropdown closed the dialog")
		}
	})

	t.Run("toast", func(t *testing.T) {
		w, _ := outsideDialog(t, cfg)
		w.Toast(ToastCfg{Title: "Saved", Duration: toastPersistent})
		w.TestStep(0) // switch to the manual clock
		w.TestStep(toastEnterDuration * 4)
		w.TestRender(nil)
		s := popupShape(toastBtnID(1, "dismiss"))(t, w)
		pressRelease(w, MouseLeft, s.X+s.Width/2, s.Y+s.Height/2)
		if !w.DialogIsVisible() {
			t.Error("a press on a toast closed the dialog")
		}
	})
}

// A finger tap outside the card dismisses too.
func TestDialogClickOutsideTouchTap(t *testing.T) {
	w, st := outsideDialog(t, DialogCfg{Title: "t", ClickOutsideDismiss: true})
	w.EventFn(touchEvent(EventTouchesBegan, 1, 10, 10))
	w.settle()
	w.EventFn(touchEvent(EventTouchesEnded, 1, 10, 10))
	w.settle()
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Error("tap outside left the dialog open")
	}
	if st.cancels != 1 || st.downs != 0 || st.ups != 0 {
		t.Errorf("cancels %d, app presses %d, releases %d; want 1, 0, 0",
			st.cancels, st.downs, st.ups)
	}
}

// The finger that closed a modal belongs to it until it lifts: the app under it
// gets no tap, no pan and no long press.
func TestModalDismissSwallowsTouch(t *testing.T) {
	dialog := func(w *Window) {
		w.Dialog(DialogCfg{Title: "t", ClickOutsideDismiss: true})
	}
	drawer := func(w *Window) { w.Drawer(DrawerCfg{Size: 200}) }
	for _, m := range []struct {
		name string
		open func(*Window)
	}{{"dialog", dialog}, {"drawer", drawer}} {
		for _, g := range []string{"tap", "pan", "long press"} {
			t.Run(m.name+" "+g, func(t *testing.T) {
				var gestures int
				w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
				rows := make([]View, 60)
				for i := range rows {
					rows[i] = Text(TextCfg{Text: "row"})
				}
				w.TestRender(func(*Window) View {
					return Column(ContainerCfg{
						ID:         "list",
						Sizing:     FillFill,
						Scrollable: true,
						OnGesture:  func(EventCtx) { gestures++ },
						Content:    rows,
					})
				})
				// Reduced motion closes the drawer on the press itself.
				w.nativePlatform = flipReducedMotionPlatform{}
				m.open(w)
				w.TestRender(nil)

				w.EventFn(touchEvent(EventTouchesBegan, 1, 700, 300))
				w.settle()
				if w.DialogIsVisible() {
					t.Fatal("touch outside left the modal open")
				}
				y := float32(300)
				switch g {
				case "pan":
					for range 5 {
						y -= 30
						w.EventFn(touchEvent(EventTouchesMoved, 1, 700, y))
						w.settle()
					}
				case "long press":
					w.TestStep(0)
					w.TestStep(gestureLongPressDur * 2)
				}
				w.EventFn(touchEvent(EventTouchesEnded, 1, 700, y))
				w.settle()
				w.TestRender(nil)

				if gestures != 0 {
					t.Errorf("app got %d gestures, want none", gestures)
				}
				if _, off, _ := w.TestScrollOffset("list"); off != 0 {
					t.Errorf("app list scrolled to %v", off)
				}
				if w.viewState.mouseButtonsHeld != 0 {
					t.Error("the touch left a button held")
				}
				// The next touch is the app's again.
				w.EventFn(touchEvent(EventTouchesBegan, 2, 700, 300))
				w.EventFn(touchEvent(EventTouchesEnded, 2, 700, 300))
				w.settle()
				if gestures == 0 {
					t.Error("the next tap reached no one")
				}
			})
		}
	}
}

// A press that a mouse lock takes belongs to the lock: it must not close the
// dialog, or the drag never gets its release.
func TestDialogClickOutsideLeavesLockedPress(t *testing.T) {
	w, st := outsideDialog(t, DialogCfg{Title: "t", ClickOutsideDismiss: true})
	ups := 0
	w.MouseLock(MouseLockCfg{
		MouseDown: func(ctx EventCtx) { ctx.Consume() },
		MouseUp:   func(EventCtx) { ups++; w.MouseUnlock() },
	})
	pressRelease(w, MouseLeft, 10, 10)
	if !w.DialogIsVisible() || st.cancels != 0 {
		t.Error("a locked press closed the dialog")
	}
	if ups != 1 {
		t.Errorf("lock got %d releases, want 1", ups)
	}
}

// Each press that closes a modal keeps its release and, from a finger, the rest
// of the touch: the dialog's own button, the palette backdrop and the roller
// backdrop, not only a press outside a dialog.
func TestDismissPressStaysWithTheModal(t *testing.T) {
	// point returns where to press to close the modal that open made.
	cases := []struct {
		name  string
		view  func(*Window) View
		open  func(*Window)
		point func(*testing.T, *Window) (float32, float32)
		// isOpen reports the modal still up, so a miss cannot pass.
		isOpen func(*Window) bool
	}{
		{
			name:   "dialog button",
			isOpen: (*Window).DialogIsVisible,
			open:   func(w *Window) { w.Dialog(DialogCfg{Title: "t", FocusID: "ok"}) },
			point: func(t *testing.T, w *Window) (float32, float32) {
				s := popupShape(w.ResolveID("ok")[0])(t, w)
				return s.X + s.Width/2, s.Y + s.Height/2
			},
		},
		{
			name:   "palette backdrop",
			isOpen: paletteOpen,
			view: func(*Window) View {
				return CommandPalette(CommandPaletteCfg{ID: "cp"})
			},
			open:  func(w *Window) { CommandPaletteShow("cp", w) },
			point: func(*testing.T, *Window) (float32, float32) { return 10, 500 },
		},
		{
			name:   "roller done",
			isOpen: rollerOpen,
			view:   func(*Window) View { return DatePicker(DatePickerCfg{ID: "dp"}) },
			open:   openDatePickerRoller,
			point: func(t *testing.T, w *Window) (float32, float32) {
				s := popupShape(ScopeID("dp", "done"))(t, w)
				return s.X + s.Width/2, s.Y + s.Height/2
			},
		},
		{
			name:   "roller backdrop",
			isOpen: rollerOpen,
			view:   func(*Window) View { return DatePicker(DatePickerCfg{ID: "dp"}) },
			open:   openDatePickerRoller,
			point: func(t *testing.T, w *Window) (float32, float32) {
				s := popupShape(ScopeID("dp", "backdrop"))(t, w)
				return s.X + 1, s.Y + 1
			},
		},
	}
	for _, c := range cases {
		for _, input := range []string{"mouse", "touch"} {
			t.Run(c.name+" "+input, func(t *testing.T) {
				ups, gestures := 0, 0
				w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
				w.TestRender(func(w *Window) View {
					content := []View{}
					if c.view != nil {
						content = append(content, c.view(w))
					}
					return Column(ContainerCfg{
						Sizing:    FillFill,
						OnMouseUp: func(EventCtx) { ups++ },
						OnGesture: func(EventCtx) { gestures++ },
						Content:   content,
					})
				})
				c.open(w)
				w.InvalidateLayout()
				w.settle()
				w.TestRender(nil)
				x, y := c.point(t, w)
				ups, gestures = 0, 0
				if input == "mouse" {
					pressRelease(w, MouseLeft, x, y)
				} else {
					w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
					w.settle()
					w.EventFn(touchEvent(EventTouchesEnded, 1, x, y))
					w.settle()
				}
				if c.isOpen(w) {
					t.Fatal("the press left the modal open")
				}
				if ups != 0 || gestures != 0 {
					t.Errorf("app got %d releases and %d gestures, want none",
						ups, gestures)
				}
			})
		}
	}
}

// Losing window focus forgets dropped presses. A swallowed finger that lifts
// after that still gives the app no release.
func TestSwallowedTouchSurvivesUnfocus(t *testing.T) {
	w, st := outsideDialog(t, DialogCfg{Title: "t", ClickOutsideDismiss: true})
	w.EventFn(touchEvent(EventTouchesBegan, 1, 10, 10))
	w.settle()
	w.EventFn(&Event{Type: EventUnfocused})
	w.settle()
	w.EventFn(touchEvent(EventTouchesEnded, 1, 10, 10))
	w.settle()
	if st.ups != 0 {
		t.Errorf("app got %d releases, want none", st.ups)
	}
}

// A dialog that replaced another since the last frame has no place yet: a press
// hit-tested against the old card must not cancel it.
func TestDialogClickOutsideWaitsForItsFrame(t *testing.T) {
	cfg := DialogCfg{Title: "t", ClickOutsideDismiss: true}
	w, st := outsideDialog(t, cfg)
	cfg.OnCancelNo = func(*Window) { st.cancels += 100 }
	w.Dialog(cfg)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 10, MouseY: 10})
	if !w.DialogIsVisible() || st.cancels != 0 {
		t.Error("a press closed a dialog that was never drawn")
	}
}

func paletteOpen(w *Window) bool { return StateReadOr(w, nsCmdPalette, "cp", false) }

func rollerOpen(w *Window) bool {
	st, _ := StateMap[string, datePickerState](w, nsDatePicker, capModerate).Get("dp")
	return st.ShowYearMonthPicker
}

// A press inside a scrollable is held until the finger shows a tap, a pan or a
// long press. When the press then closes the modal, the gesture that sent it
// goes nowhere either.
func TestHeldPressThatClosesAModalSendsNoGesture(t *testing.T) {
	items := make([]CommandPaletteItem, 60)
	for i := range items {
		items[i] = CommandPaletteItem{ID: ScopeIDN("", "i", i), Label: "item"}
	}
	palette := func(*Window) View {
		return CommandPalette(CommandPaletteCfg{ID: "cp", Items: items})
	}
	showPalette := func(w *Window) { CommandPaletteShow("cp", w) }
	rowPoint := func(t *testing.T, w *Window) (float32, float32) {
		s := popupShape("cp")(t, w)
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	drawer := func(w *Window) {
		w.Drawer(DrawerCfg{Content: func(*Window) View {
			content := []View{Button(ButtonCfg{ID: "close", Label: "Close",
				OnClick: func(ctx EventCtx) {
					ctx.Window.DialogDismiss()
					ctx.Consume()
				}})}
			for range 60 {
				content = append(content, Text(TextCfg{Text: "row"}))
			}
			return Column(ContainerCfg{Content: content})
		}})
	}
	buttonPoint := func(t *testing.T, w *Window) (float32, float32) {
		s := popupShape(w.ResolveID("close")[0])(t, w)
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	cases := []struct {
		name    string
		view    func(*Window) View
		open    func(*Window)
		point   func(*testing.T, *Window) (float32, float32)
		isOpen  func(*Window) bool
		gesture string
	}{
		{"palette tap", palette, showPalette, rowPoint, paletteOpen, "tap"},
		{"palette cross pan", palette, showPalette, rowPoint, paletteOpen, "pan"},
		{"palette long press", palette, showPalette, rowPoint, paletteOpen,
			"long press"},
		{"drawer long press", nil, drawer, buttonPoint,
			(*Window).DialogIsVisible, "long press"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ups, gestures := 0, 0
			w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
			w.TestRender(func(w *Window) View {
				content := []View{}
				if c.view != nil {
					content = append(content, c.view(w))
				}
				return Column(ContainerCfg{
					Sizing:    FillFill,
					OnMouseUp: func(EventCtx) { ups++ },
					OnGesture: func(EventCtx) { gestures++ },
					Content:   content,
				})
			})
			w.nativePlatform = flipReducedMotionPlatform{}
			c.open(w)
			w.InvalidateLayout()
			w.settle()
			w.TestRender(nil)
			x, y := c.point(t, w)
			w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
			w.settle()
			if !w.viewState.gesture.pressHeld {
				t.Fatal("the press was not held: the test covers nothing")
			}
			ups, gestures = 0, 0
			switch c.gesture {
			case "pan":
				x += 60
				w.EventFn(touchEvent(EventTouchesMoved, 1, x, y))
				w.settle()
			case "long press":
				w.TestStep(0)
				w.TestStep(gestureLongPressDur * 2)
			}
			w.EventFn(touchEvent(EventTouchesEnded, 1, x, y))
			w.settle()
			if c.isOpen(w) {
				t.Fatal("the press left the modal open")
			}
			if ups != 0 || gestures != 0 {
				t.Errorf("app got %d releases and %d gestures, want none", ups, gestures)
			}
		})
	}
}

// dragDismiss records what reached the drag that a dismissing press started.
type dragDismiss struct {
	moves, ups, gestures int
	moveX, upX           float32
}

// startDragDismiss opens a dialog whose button closes it and takes the mouse
// lock, and returns the middle of that button.
func startDragDismiss(t *testing.T) (*Window, *dragDismiss, float32, float32) {
	t.Helper()
	d := &dragDismiss{}
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:    FillFill,
			OnGesture: func(EventCtx) { d.gestures++ },
		})
	})
	// A lock callback's event is at the window position.
	lock := MouseLockCfg{
		MouseMove: func(c EventCtx) { d.moves++; d.moveX = c.Event.MouseX },
		MouseUp: func(c EventCtx) {
			d.ups++
			d.upX = c.Event.MouseX
			c.Window.MouseUnlock()
		},
	}
	w.Dialog(DialogCfg{DialogType: DialogCustom, CustomView: func(*Window) View {
		return Button(ButtonCfg{ID: "drag", Label: "Drag me",
			OnClick: func(ctx EventCtx) {
				ctx.Window.DialogDismiss()
				ctx.Window.MouseLock(lock)
				ctx.Consume()
			}})
	}})
	w.TestRender(nil)
	s := popupShape(w.ResolveID("drag")[0])(t, w)
	return w, d, s.X + s.Width/2, s.Y + s.Height/2
}

// A press that closes a modal and starts a drag keeps its drag: the lock it
// took gets the moves and the release where the pointer is, and the app under it
// gets nothing else.
func TestDismissPressThatTakesTheLockKeepsIt(t *testing.T) {
	for _, input := range []string{"mouse", "touch", "touch lifting further"} {
		t.Run(input, func(t *testing.T) {
			w, d, x, y := startDragDismiss(t)
			lift := x + 40
			if input == "mouse" {
				pressAt(w, MouseLeft, x, y)
				w.EventFn(&Event{Type: EventMouseMove, MouseX: x + 40, MouseY: y})
				w.settle()
				releaseAt(w, MouseLeft, lift, y)
			} else {
				if input == "touch lifting further" {
					lift = x + 70
				}
				w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
				w.settle()
				w.EventFn(touchEvent(EventTouchesMoved, 1, x+40, y))
				w.settle()
				w.EventFn(touchEvent(EventTouchesEnded, 1, lift, y))
				w.settle()
			}
			if d.moves == 0 || d.ups != 1 {
				t.Errorf("lock got %d moves and %d releases, want some and 1",
					d.moves, d.ups)
			}
			if d.moveX != x+40 || d.upX != lift {
				t.Errorf("moved at %v and released at %v, want %v and %v",
					d.moveX, d.upX, x+40, lift)
			}
			if w.mouseIsLocked() {
				t.Error("the drag outlived the release")
			}
			if d.gestures != 0 {
				t.Errorf("app got %d gestures, want none", d.gestures)
			}
		})
	}
}

// A lock with no MouseUp cannot take the release, so it stays dropped and does
// not fall through to the app under the closed modal.
func TestDismissPressWithAMoveOnlyLockDropsTheRelease(t *testing.T) {
	for _, input := range []string{"mouse", "touch"} {
		t.Run(input, func(t *testing.T) {
			ups := 0
			w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
			w.TestRender(func(*Window) View {
				return Column(ContainerCfg{
					Sizing:    FillFill,
					OnMouseUp: func(EventCtx) { ups++ },
				})
			})
			w.Dialog(DialogCfg{DialogType: DialogCustom, CustomView: func(*Window) View {
				return Button(ButtonCfg{ID: "drag", Label: "Drag me",
					OnClick: func(ctx EventCtx) {
						ctx.Window.DialogDismiss()
						ctx.Window.MouseLock(MouseLockCfg{
							MouseMove: func(EventCtx) {},
						})
						ctx.Consume()
					}})
			}})
			w.TestRender(nil)
			s := popupShape(w.ResolveID("drag")[0])(t, w)
			x, y := s.X+s.Width/2, s.Y+s.Height/2
			if input == "mouse" {
				pressRelease(w, MouseLeft, x, y)
			} else {
				w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
				w.settle()
				w.EventFn(touchEvent(EventTouchesEnded, 1, x, y))
				w.settle()
			}
			if ups != 0 {
				t.Errorf("app got %d releases, want none", ups)
			}
		})
	}
}

// A lock that was already there when the finger went down, replaced by the press
// with a drag of its own, belongs to that finger.
func TestDismissDragThatReplacesAnEarlierLock(t *testing.T) {
	moves, ups := 0, 0
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.Dialog(DialogCfg{Title: "t"})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill})
	})
	w.MouseLock(MouseLockCfg{MouseDown: func(ctx EventCtx) {
		ctx.Window.DialogDismiss()
		ctx.Window.MouseLock(MouseLockCfg{
			MouseMove: func(EventCtx) { moves++ },
			MouseUp: func(c EventCtx) {
				ups++
				c.Window.MouseUnlock()
			},
		})
	}})
	w.EventFn(touchEvent(EventTouchesBegan, 1, 10, 500))
	w.settle()
	w.EventFn(touchEvent(EventTouchesMoved, 1, 50, 500))
	w.settle()
	w.EventFn(touchEvent(EventTouchesEnded, 1, 50, 500))
	w.settle()
	if moves != 1 || ups != 1 {
		t.Errorf("lock got %d moves and %d releases, want 1 and 1", moves, ups)
	}
}

// A drag that replaced an earlier lock is this finger's on every path, with no
// modal involved: a second finger cancels it, and a finger held and then moved
// drives it.
func TestDragThatReplacesAnEarlierLockIsTheFingers(t *testing.T) {
	for _, c := range []struct {
		name        string
		moves, ups  int
		secondTouch bool
	}{
		{name: "second finger", secondTouch: true},
		{name: "long press then move", moves: 1, ups: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			moves, ups := 0, 0
			w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
			w.TestRender(func(*Window) View {
				return Column(ContainerCfg{Sizing: FillFill})
			})
			w.MouseLock(MouseLockCfg{MouseDown: func(ctx EventCtx) {
				ctx.Window.MouseLock(MouseLockCfg{
					MouseMove: func(EventCtx) { moves++ },
					MouseUp: func(c EventCtx) {
						ups++
						c.Window.MouseUnlock()
					},
				})
			}})
			w.EventFn(touchEvent(EventTouchesBegan, 1, 10, 500))
			w.settle()
			if c.secondTouch {
				w.EventFn(touchEvent(EventTouchesBegan, 2, 100, 500))
			} else {
				w.TestStep(0)
				w.TestStep(gestureLongPressDur * 2)
				w.EventFn(touchEvent(EventTouchesMoved, 1, 50, 500))
				w.settle()
				w.EventFn(touchEvent(EventTouchesEnded, 1, 50, 500))
			}
			w.settle()
			if moves != c.moves || ups != c.ups {
				t.Errorf("lock got %d moves and %d releases, want %d and %d",
					moves, ups, c.moves, c.ups)
			}
			if w.mouseIsLocked() {
				t.Error("the drag is still locked")
			}
		})
	}
}

// A second finger cancels the drag, as it does for any drag: it must not move to
// that finger or commit on its lift.
func TestDismissDragCancelledBySecondFinger(t *testing.T) {
	w, d, x, y := startDragDismiss(t)
	w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
	w.settle()
	w.EventFn(touchEvent(EventTouchesBegan, 2, x+100, y))
	w.settle()
	w.EventFn(touchEvent(EventTouchesEnded, 1, x, y))
	w.EventFn(touchEvent(EventTouchesMoved, 2, x+120, y))
	w.EventFn(touchEvent(EventTouchesEnded, 2, x+120, y))
	w.settle()
	if d.moves != 0 || d.ups != 0 {
		t.Errorf("lock got %d moves and %d releases, want none", d.moves, d.ups)
	}
	if w.mouseIsLocked() {
		t.Error("the drag was not cancelled")
	}
	if d.gestures != 0 || w.viewState.mouseButtonsHeld != 0 {
		t.Errorf("app got %d gestures, buttons held %#x",
			d.gestures, w.viewState.mouseButtonsHeld)
	}
}

// A press outside the dialog closes the month and year roller inside it too, so
// the dialog does not reopen with the roller up.
func TestDialogClickOutsideClosesTheRoller(t *testing.T) {
	cfg := DialogCfg{DialogType: DialogCustom, ClickOutsideDismiss: true,
		CustomView: func(*Window) View {
			return DatePicker(DatePickerCfg{ID: "dp"})
		}}
	w, _ := outsideDialog(t, cfg)
	id := w.ResolveID("dp")[0]
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s, _ := sm.Get(id)
	s.ShowYearMonthPicker = true
	sm.Set(id, s)
	w.InvalidateLayout()
	w.settle()
	w.TestRender(nil)
	pressRelease(w, MouseLeft, 10, 10)
	if w.DialogIsVisible() {
		t.Fatal("dialog still open")
	}
	if st, _ := sm.Get(id); st.ShowYearMonthPicker {
		t.Error("the roller is still open")
	}
}

// A press that dismisses a dialog gives focus back to the field under it. The
// input method starts inside that press: iOS Safari opens its keyboard only for
// a focus made while it handles the touch.
func TestDialogClickOutsideStartsIMEOnTheRestoredField(t *testing.T) {
	spy := &imeSpyPlatform{}
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
	w.SetNativePlatform(spy)
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{Input(InputCfg{ID: "field"})},
		})
	})
	w.SetFocus("field")
	w.Dialog(DialogCfg{Title: "t", ClickOutsideDismiss: true})
	w.settle()
	w.TestRender(nil)
	before := spy.starts
	// No frame after the press: the start must come from the press itself.
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 10, MouseY: 500})
	if w.FocusID() != "field" {
		t.Fatalf("focus = %q, want the field", w.FocusID())
	}
	if spy.starts != before+1 {
		t.Errorf("IMEStart ran %d times in the press, want 1", spy.starts-before)
	}
}
