package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The X11 and Wayland backends put held mouse buttons in a key event's
// Modifiers. A grid key pressed while a button is held still works:
// only keyboard modifiers count (#1490).
func TestGridKeysWithAMouseButtonHeld(t *testing.T) {
	held := gg.ModLMB
	key := func(w *gg.Window, code gg.KeyCode, mods gg.Modifier) {
		t.Helper()
		if err := w.TestFocus("g"); err != nil {
			t.Fatal(err)
		}
		e := gg.Event{Type: gg.EventKeyDown, KeyCode: code, Modifiers: mods}
		w.EventFn(&e)
		w.TestRender(nil)
	}
	t.Run("F2", func(t *testing.T) {
		w := escWindow(t)
		key(w, gg.KeyF2, held)
		if got := dataGridEditingRowID("g", w); got != "1" {
			t.Errorf("editing row %q, want 1", got)
		}
	})
	t.Run("Insert", func(t *testing.T) {
		w := escWindow(t)
		key(w, gg.KeyInsert, held)
		state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
		if len(state.DraftRowIDs) != 1 {
			t.Errorf("new rows %d, want 1", len(state.DraftRowIDs))
		}
	})
	t.Run("Escape", func(t *testing.T) {
		w := gg.NewWindow(gg.WindowCfg{})
		defer w.Close()
		dataGridSetEditingRow("g1", "r1", w)
		e := &gg.Event{KeyCode: gg.KeyEscape, Modifiers: held}
		if !dataGridHandleEscapeKey(dataGridKeydownContext{gridID: "g1"}, e, w) {
			t.Error("Escape not handled")
		}
	})
	t.Run("Down", func(t *testing.T) {
		w := gg.NewWindow(gg.WindowCfg{})
		defer w.Close()
		var selected GridSelection
		kc := dataGridKeydownContext{
			gridID:      "g1",
			rows:        []GridRow{{ID: "a"}, {ID: "b"}},
			pageIndices: []int{0, 1},
			selection:   GridSelection{ActiveRowID: "a", SelectedRowIDs: map[string]bool{"a": true}},
			onSelectionChange: func(sel GridSelection, _ gg.EventCtx) {
				selected = sel
			},
		}
		e := &gg.Event{KeyCode: gg.KeyDown, Modifiers: held}
		dataGridOnKeydown(kc, e, w)
		if selected.ActiveRowID != "b" {
			t.Errorf("active row %q, want b", selected.ActiveRowID)
		}
	})
	t.Run("Alt+Home", func(t *testing.T) {
		e := &gg.Event{KeyCode: gg.KeyHome, Modifiers: gg.ModAlt | held}
		if got, ok := dataGridNextPageIndexForKey(3, 5, e); !ok || got != 0 {
			t.Errorf("got (%d, %v), want (0, true)", got, ok)
		}
	})
}
