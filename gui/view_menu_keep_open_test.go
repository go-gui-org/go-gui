package gui

import "testing"

// keepOpenRec records what a menu under test did.
type keepOpenRec struct {
	picked  []string
	dismiss []DismissReason
	ran     int // runs of the KeepOpen item's own Action
}

// keepOpenHost is one of the widgets that show a menu, opened and ready for a
// pick. menuID keys the selection and holds the focus while the menu is open.
type keepOpenHost struct {
	w      *Window
	rec    *keepOpenRec
	menuID string
}

// open reports whether the menu's items are still in the tree.
func (h keepOpenHost) open() bool { return len(h.w.ResolveID("plain")) == 1 }

// id returns the effective ID of the item with the given leaf.
func (h keepOpenHost) id(t *testing.T, leaf string) string {
	t.Helper()
	ids := h.w.ResolveID(leaf)
	if len(ids) != 1 {
		t.Fatalf("item %q: resolved to %v, want one", leaf, ids)
	}
	return ids[0]
}

// selectItem moves the highlight, as the arrow keys would.
func (h keepOpenHost) selectItem(itemID string) {
	StateMap[string, string](h.w, nsMenu, capModerate).Set(h.menuID, itemID)
	h.w.InvalidateLayout()
	h.w.settle()
}

var keepOpenKinds = []string{"menubutton", "contextmenu", "menubar"}

// newKeepOpenHost renders a menu of the given kind with a KeepOpen check item,
// a plain item and a submenu, and opens it. extra changes the two items that
// hold the menu open: the KeepOpen one and the submenu one.
func newKeepOpenHost(t *testing.T, kind string, extra func(*MenuItemCfg)) keepOpenHost {
	t.Helper()
	rec := &keepOpenRec{}
	w := NewTestWindow(t, WindowCfg{State: new(string)})
	items := func() []MenuItemCfg {
		tick := MenuItemCheck("tick", "Tick", false)
		tick.KeepOpen = true
		tick.Action = func(*MenuItemCfg, EventCtx) { rec.ran++ }
		if extra != nil {
			extra(&tick)
		}
		more := MenuSubmenu("more", "More", []MenuItemCfg{
			MenuItemText("inner", "Inner"),
		})
		if extra != nil {
			extra(&more)
		}
		return []MenuItemCfg{tick, MenuItemText("plain", "Plain"), more}
	}
	action := func(id string, _ EventCtx) { rec.picked = append(rec.picked, id) }
	view := func(w *Window) View {
		var content View
		switch kind {
		case "menubutton":
			content = MenuButton(w, MenuButtonCfg{
				ID: "m", Label: "Menu", Items: items(), Action: action,
				OverlayCfg: OverlayCfg{
					OnDismiss: func(r DismissReason, _ *Window) {
						rec.dismiss = append(rec.dismiss, r)
					},
				},
			})
		case "contextmenu":
			content = ContextMenu(w, ContextMenuCfg{
				ID: "m", Items: items(), Action: action,
			})
		default:
			content = Menubar(w, MenubarCfg{
				ID:     "m",
				Items:  []MenuItemCfg{MenuSubmenu("file", "File", items())},
				Action: action,
			})
		}
		return Row(ContainerCfg{ID: "pane", Sizing: FillFill, Content: []View{
			content,
			Button(ButtonCfg{ID: "other", Label: "Other"}),
		}})
	}
	w.TestRender(view)
	h := keepOpenHost{w: w, rec: rec}
	switch kind {
	case "menubutton":
		if err := w.TestClick(ScopeID(ScopeID("pane", "m"), "button")); err != nil {
			t.Fatal(err)
		}
		h.menuID = ScopeID(ScopeID("pane", "m"), "popup")
	case "contextmenu":
		h.menuID = ScopeID(ScopeID("pane", "m"), "popup")
		StateMap[string, contextMenuState](w, nsContextMenu, capFew).
			Set(ScopeID("pane", "m"), contextMenuState{Open: true})
		w.SetFocus(h.menuID)
		w.InvalidateLayout()
		w.settle()
	default:
		h.menuID = ScopeID("pane", "m")
		w.SetFocus(h.menuID)
		h.selectItem("file")
	}
	if !h.open() {
		t.Fatalf("%s: menu did not open", kind)
	}
	return h
}

// keepOpenPicks are the ways to pick the item with the given leaf.
var keepOpenPicks = []struct {
	name string
	pick func(t *testing.T, h keepOpenHost, leaf string)
}{
	{"click", func(t *testing.T, h keepOpenHost, leaf string) {
		if err := h.w.TestClick(h.id(t, leaf)); err != nil {
			t.Fatal(err)
		}
	}},
	{"enter", func(t *testing.T, h keepOpenHost, leaf string) {
		h.selectItem(leaf)
		if err := h.w.TestKey(h.menuID, KeyEnter, ModNone); err != nil {
			t.Fatal(err)
		}
	}},
	{"space", func(t *testing.T, h keepOpenHost, leaf string) {
		h.selectItem(leaf)
		if err := h.w.TestKey(h.menuID, KeySpace, ModNone); err != nil {
			t.Fatal(err)
		}
	}},
	{"a11y", func(t *testing.T, h keepOpenHost, leaf string) {
		ly, ok := h.w.layout.FindByID(h.id(t, leaf))
		if !ok {
			t.Fatalf("item %q not rendered", leaf)
		}
		ly.Shape.events.OnClick(EventCtx{ly,
			&Event{Type: EventMouseDown, a11yPress: true}, h.w})
		h.w.InvalidateLayout()
		h.w.settle()
	}},
}

func TestMenuItemKeepOpen(t *testing.T) {
	for _, kind := range keepOpenKinds {
		for _, p := range keepOpenPicks {
			t.Run(kind+"/"+p.name, func(t *testing.T) {
				h := newKeepOpenHost(t, kind, nil)
				// Two picks in one visit.
				for n := 1; n <= 2; n++ {
					p.pick(t, h, "tick")
					if h.rec.ran != n || len(h.rec.picked) != n {
						t.Fatalf("pick %d: ran %d, picked %v",
							n, h.rec.ran, h.rec.picked)
					}
					if !h.open() {
						t.Fatalf("pick %d closed the menu", n)
					}
					if !h.w.IsFocus(h.menuID) {
						t.Fatalf("pick %d: focus %q", n, h.w.FocusID())
					}
				}
				if got := StateReadOr(h.w, nsMenu, h.menuID, ""); got != "tick" {
					t.Errorf("highlight = %q, want tick", got)
				}
				if len(h.rec.dismiss) != 0 {
					t.Errorf("dismiss = %v, want none", h.rec.dismiss)
				}
				// A plain sibling still closes the menu.
				p.pick(t, h, "plain")
				if h.open() {
					t.Error("plain item left the menu open")
				}
			})
		}
	}
}

// An action that moves or clears focus still closes a menu that the item
// would otherwise hold open, KeepOpen and submenu items alike.
func TestMenuItemStayOpenClosesWhenFocusMoves(t *testing.T) {
	moves := map[string]func(*Window){
		"move":  func(w *Window) { w.SetFocus(ScopeID("pane", "other")) },
		"clear": func(w *Window) { w.ClearFocus() },
	}
	for _, kind := range keepOpenKinds {
		for name, move := range moves {
			for _, leaf := range []string{"tick", "more"} {
				for _, p := range keepOpenPicks {
					t.Run(kind+"/"+name+"/"+leaf+"/"+p.name, func(t *testing.T) {
						h := newKeepOpenHost(t, kind, func(it *MenuItemCfg) {
							it.Action = func(_ *MenuItemCfg, ctx EventCtx) {
								move(ctx.Window)
							}
						})
						p.pick(t, h, leaf)
						if h.open() {
							t.Error("menu stayed open")
						}
					})
				}
			}
		}
	}
}

// A held Enter or Space toggles once: the menu stays open now, so each key
// repeat would otherwise flip the tick again.
func TestMenuItemKeepOpenIgnoresKeyRepeat(t *testing.T) {
	for _, kind := range keepOpenKinds {
		for _, key := range []KeyCode{KeyEnter, KeySpace} {
			h := newKeepOpenHost(t, kind, nil)
			h.selectItem("tick")
			if err := h.w.TestKey(h.menuID, key, ModNone); err != nil {
				t.Fatal(err)
			}
			repeat := Event{Type: EventKeyDown, KeyCode: key, KeyRepeat: true}
			h.w.EventFn(&repeat)
			h.w.settle()
			if h.rec.ran != 1 || !repeat.IsHandled || !h.open() {
				t.Errorf("%s key %v: ran %d, handled %v, open %v", kind, key,
					h.rec.ran, repeat.IsHandled, h.open())
			}
		}
	}
}

// A submenu item keeps every menu open, the context menu included.
func TestMenuSubmenuItemKeepsMenuOpen(t *testing.T) {
	for _, kind := range keepOpenKinds {
		for _, p := range keepOpenPicks {
			t.Run(kind+"/"+p.name, func(t *testing.T) {
				h := newKeepOpenHost(t, kind, nil)
				p.pick(t, h, "more")
				if !h.open() {
					t.Fatal("submenu item closed the menu")
				}
			})
		}
	}
}

// A context menu saves the focus that the right press took, and gives it back
// when the menu closes. An action of a stay-open item that moves the focus
// itself must win over that restore. A ClearFocus follows the plain item's
// rule: it holds from ContextMenuCfg.Action, while after an item's own Action
// the menu gives the saved focus back.
func TestContextMenuStayOpenFocusMoveWins(t *testing.T) {
	for _, leaf := range []string{"tick", "more"} {
		for _, c := range []struct {
			fromItem, clear bool
			want            string
		}{
			{fromItem: true, want: ScopeID("pane", "other")},
			{fromItem: false, want: ScopeID("pane", "other")},
			{fromItem: true, clear: true, want: ScopeID("pane", "prev")},
			{fromItem: false, clear: true, want: ""},
		} {
			fromItem := c.fromItem
			w := NewTestWindow(t, WindowCfg{State: new(string)})
			move := func(ctx EventCtx) {
				if c.clear {
					ctx.Window.ClearFocus()
					return
				}
				ctx.Window.SetFocus(ScopeID("pane", "other"))
			}
			view := func(w *Window) View {
				tick := MenuItemCheck("tick", "Tick", false)
				tick.KeepOpen = true
				more := MenuSubmenu("more", "More", []MenuItemCfg{
					MenuItemText("inner", "Inner"),
				})
				cfg := ContextMenuCfg{ID: "m", Content: []View{
					Rectangle(RectangleCfg{
						Sizing: FixedFixed, Width: 40, Height: 40,
					}),
				}}
				if fromItem {
					itemMove := func(_ *MenuItemCfg, ctx EventCtx) { move(ctx) }
					tick.Action, more.Action = itemMove, itemMove
				} else {
					cfg.Action = func(_ string, ctx EventCtx) { move(ctx) }
				}
				cfg.Items = []MenuItemCfg{tick, more}
				return Row(ContainerCfg{ID: "pane", Sizing: FillFill,
					Content: []View{
						Button(ButtonCfg{ID: "prev", Label: "Prev"}),
						ContextMenu(w, cfg),
						Button(ButtonCfg{ID: "other", Label: "Other"}),
					}})
			}
			w.TestRender(view)
			if err := w.TestFocus(ScopeID("pane", "prev")); err != nil {
				t.Fatal(err)
			}
			area, ok := w.layout.FindByID(ScopeID("pane", "m"))
			if !ok {
				t.Fatal("no context menu wrapper")
			}
			x, y := area.Shape.X+5, area.Shape.Y+5
			for _, typ := range []EventType{EventMouseDown, EventMouseUp} {
				w.EventFn(&Event{Type: typ, MouseButton: MouseRight,
					MouseX: x, MouseY: y})
				w.settle()
			}
			h := keepOpenHost{w: w, menuID: ScopeID(ScopeID("pane", "m"), "popup")}
			if !w.IsFocus(h.menuID) {
				t.Fatalf("right press did not open: focus %q", w.FocusID())
			}
			if err := w.TestClick(h.id(t, leaf)); err != nil {
				t.Fatal(err)
			}
			if w.FocusID() != c.want {
				t.Errorf("%s fromItem=%v clear=%v: focus %q, want %q",
					leaf, fromItem, c.clear, w.FocusID(), c.want)
			}
		}
	}
}

// The keyboard drops the selection with the key press itself. A later frame
// would drop it too, but only after a menubar had drawn its submenu again.
func TestMenuKeyPickDropsSelectionWhenFocusMoves(t *testing.T) {
	for _, leaf := range []string{"tick", "more"} {
		for _, key := range []KeyCode{KeyEnter, KeySpace} {
			h := newKeepOpenHost(t, "menubar", func(it *MenuItemCfg) {
				it.Action = func(_ *MenuItemCfg, ctx EventCtx) {
					ctx.Window.SetFocus(ScopeID("pane", "other"))
				}
			})
			h.selectItem(leaf)
			// No settle: the state must be right before the next frame.
			h.w.EventFn(&Event{Type: EventKeyDown, KeyCode: key})
			if got := StateReadOr(h.w, nsMenu, h.menuID, ""); got != "" {
				t.Errorf("%s key %v: selection %q, want none", leaf, key, got)
			}
		}
	}
}

// OutsideDisabled stops the popover from closing on a focus loss by itself. A
// KeepOpen item still keeps its contract: an action that moves or clears the
// focus closes the menu.
func TestMenuButtonKeepOpenFocusMoveWithOutsideDisabled(t *testing.T) {
	moves := map[string]func(*Window){
		"move":  func(w *Window) { w.SetFocus(ScopeID("pane", "other")) },
		"clear": func(w *Window) { w.ClearFocus() },
	}
	for name, move := range moves {
		var dismiss []DismissReason
		w := NewTestWindow(t, WindowCfg{State: new(string)})
		w.TestRender(func(w *Window) View {
			tick := MenuItemCheck("tick", "Tick", false)
			tick.KeepOpen = true
			tick.Action = func(_ *MenuItemCfg, ctx EventCtx) { move(ctx.Window) }
			return Row(ContainerCfg{ID: "pane", Sizing: FillFill, Content: []View{
				MenuButton(w, MenuButtonCfg{ID: "m", Label: "Menu",
					Items: []MenuItemCfg{tick},
					OverlayCfg: OverlayCfg{
						OutsideDisabled: true,
						OnDismiss: func(r DismissReason, _ *Window) {
							dismiss = append(dismiss, r)
						},
					},
				}),
				Button(ButtonCfg{ID: "other", Label: "Other"}),
			}})
		})
		base := ScopeID("pane", "m")
		if err := w.TestClick(ScopeID(base, "button")); err != nil {
			t.Fatal(err)
		}
		h := keepOpenHost{w: w, menuID: ScopeID(base, "popup")}
		if err := w.TestClick(h.id(t, "tick")); err != nil {
			t.Fatal(err)
		}
		if MenuButtonIsOpen(base, w) {
			t.Errorf("%s: menu stayed open", name)
		}
		if len(dismiss) != 1 || dismiss[0] != DismissOutside {
			t.Errorf("%s: dismiss = %v, want [DismissOutside]", name, dismiss)
		}
	}
}

// The highlight can move while the key is held, by the pointer. The repeats
// still belong to the one press, whatever item they would now pick.
func TestMenuKeyRepeatPicksNothingElse(t *testing.T) {
	for _, kind := range keepOpenKinds {
		h := newKeepOpenHost(t, kind, nil)
		h.selectItem("tick")
		if err := h.w.TestKey(h.menuID, KeyEnter, ModNone); err != nil {
			t.Fatal(err)
		}
		h.selectItem("plain")
		h.w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEnter, KeyRepeat: true})
		h.w.settle()
		if len(h.rec.picked) != 1 || !h.open() {
			t.Errorf("%s: picked %v, open %v", kind, h.rec.picked, h.open())
		}
	}
}

// With OutsideDisabled the library closes the menu itself, and only when the
// focus really left it. An action that dismisses the menu has closed it already,
// and one that focuses a control inside the panel has not left.
func TestMenuButtonKeepOpenOutsideDisabledStaysSilent(t *testing.T) {
	base := ScopeID("pane", "m")
	cases := []struct {
		name string
		act  func(*Window)
		open bool
	}{
		{"dismiss", func(w *Window) { MenuButtonDismiss(base, w) }, false},
		{"focus inside", func(w *Window) {
			w.SetFocus(ScopeID(ScopeID(base, "popup"), "inside"))
		}, true},
	}
	for _, c := range cases {
		var dismiss []DismissReason
		w := NewTestWindow(t, WindowCfg{State: new(string)})
		w.TestRender(func(w *Window) View {
			tick := MenuItemCheck("tick", "Tick", false)
			tick.KeepOpen = true
			tick.Action = func(_ *MenuItemCfg, ctx EventCtx) { c.act(ctx.Window) }
			return Row(ContainerCfg{ID: "pane", Sizing: FillFill, Content: []View{
				MenuButton(w, MenuButtonCfg{ID: "m", Label: "Menu",
					Items: []MenuItemCfg{tick},
					OverlayCfg: OverlayCfg{
						OutsideDisabled: true,
						OnDismiss: func(r DismissReason, _ *Window) {
							dismiss = append(dismiss, r)
						},
					},
				}),
			}})
		})
		if err := w.TestClick(ScopeID(base, "button")); err != nil {
			t.Fatal(err)
		}
		h := keepOpenHost{w: w, menuID: ScopeID(base, "popup")}
		ly, ok := w.layout.FindByID(h.id(t, "tick"))
		if !ok {
			t.Fatal("no tick item")
		}
		// The activate of a screen reader runs the item with no frame after
		// it, so the focus the action set is still there to be judged.
		ly.Shape.events.OnClick(EventCtx{ly,
			&Event{Type: EventMouseDown, a11yPress: true}, w})
		if got := MenuButtonIsOpen(base, w); got != c.open {
			t.Errorf("%s: open %v, want %v", c.name, got, c.open)
		}
		if len(dismiss) != 0 {
			t.Errorf("%s: dismiss = %v, want none", c.name, dismiss)
		}
	}
}
