package gui

import "testing"

// disabledMenuWindow renders a focused menubar "mb" over items and counts the picks
// that reach MenubarCfg.Action.
func disabledMenuWindow(t *testing.T, items []MenuItemCfg) (*Window, *[]string) {
	t.Helper()
	got := new([]string)
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{Menubar(w, MenubarCfg{
				ID:     "mb",
				Items:  items,
				Action: func(id string, _ EventCtx) { *got = append(*got, id) },
			})},
		})
	})
	w.SetFocus("mb")
	w.settle()
	return w, got
}

// Disabled takes mouse, keyboard and assistive technology away from an item.
func TestMenuItemDisabledIgnoresInput(t *testing.T) {
	ran := 0
	w, got := disabledMenuWindow(t, []MenuItemCfg{
		{ID: "a", Text: "A", Disabled: true,
			Action: func(*MenuItemCfg, EventCtx) { ran++ }},
		{ID: "b", Text: "B"},
	})
	// Press and release through dispatch. TestClick refuses a disabled target before
	// it sends an event, so the events are sent here.
	ly, ok := w.layout.FindByID(ScopeID("mb", "a"))
	if !ok {
		t.Fatal("item not in the tree")
	}
	x, y, err := testHitPoint(ly, ScopeID("mb", "a"))
	if err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.settle()
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.settle()

	// Press every accessibility node that is the disabled item.
	var live []liveNode
	w.a11y.nodes = w.a11y.nodes[:0]
	a11yCollect(&w.layout, -1, &w.a11y.nodes, "", &live)
	pressed := 0
	for i := range w.a11y.nodes {
		l := a11yFindLayout(&w.layout, i)
		if l != nil && l.Shape.ID == "a" {
			a11yActionCallback(w, A11yActionPress, i)
			pressed++
		}
	}
	if pressed == 0 {
		t.Fatal("disabled item is not in the accessibility tree")
	}

	// Enter with the selection forced onto the disabled item.
	sm := StateMap[string, string](w, nsMenu, capModerate)
	w.SetFocus("mb")
	sm.Set("mb", "a")
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEnter})

	if ran != 0 || len(*got) != 0 {
		t.Errorf("disabled item ran: Action %d, menubar %v", ran, *got)
	}

	// The arrows skip it.
	w.SetFocus("mb")
	sm.Set("mb", "b")
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyRight})
	if sel, _ := sm.Get("mb"); sel != "b" {
		t.Errorf("arrow stopped on %q, want b", sel)
	}
}

// Disabled and CanExecute combine with OR: either one disables the item.
func TestMenuItemDisabledOrCanExecute(t *testing.T) {
	cases := []struct {
		name       string
		disabled   bool
		canExecute bool
		want       bool
	}{
		{"enabled", false, true, false},
		{"disabled", true, true, true},
		{"command cannot run", false, false, true},
		{"both", true, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			if err := w.RegisterCommand(Command{
				ID:         "cmd",
				Label:      "Cmd",
				CanExecute: func(*Window) bool { return c.canExecute },
				Execute:    func(*Event, *Window) {},
			}); err != nil {
				t.Fatal(err)
			}
			items := menuItemsResolved(w, []MenuItemCfg{
				{ID: "x", CommandID: "cmd", Disabled: c.disabled},
			})
			if items[0].Disabled != c.want {
				t.Errorf("Disabled = %v, want %v", items[0].Disabled, c.want)
			}
		})
	}
}

// A selected submenu item whose parent becomes disabled must not run, and the
// selection must leave it.
func TestMenuDisabledParentDisablesChildren(t *testing.T) {
	ran := 0
	items := []MenuItemCfg{
		MenuSubmenu("p", "Parent", []MenuItemCfg{
			{ID: "child", Text: "Child",
				Action: func(*MenuItemCfg, EventCtx) { ran++ }},
		}),
		{ID: "b", Text: "B"},
	}
	w, got := disabledMenuWindow(t, items)
	sm := StateMap[string, string](w, nsMenu, capModerate)
	sm.Set("mb", "child")
	items[0].Disabled = true

	// Enter before the next frame.
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEnter})
	if ran != 0 || len(*got) != 0 {
		t.Errorf("child of a disabled item ran: Action %d, menubar %v", ran, *got)
	}

	// The next frame moves the selection.
	w.SetFocus("mb")
	sm.Set("mb", "child")
	w.UpdateWindow()
	w.settle()
	if sel, _ := sm.Get("mb"); sel != "b" {
		t.Errorf("selection %q, want b", sel)
	}
}
