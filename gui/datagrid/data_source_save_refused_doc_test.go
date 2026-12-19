package datagrid_test

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// This test runs the block under "When saving fails" in the guide
// widget_data_source.md: the text of the source's error reaches the
// app's banner through OnCRUDError (#1605).

// guideRetype opens the editor of the selected row and changes the first
// letter of its name to first.
func guideRetype(t *testing.T, w *gui.Window, first string) {
	t.Helper()
	if err := w.TestKey("customers", gui.KeyF2, 0); err != nil {
		t.Fatal(err)
	}
	editor := gui.ScopeIDN("customers", "efocus", 0)
	for _, err := range []error{
		w.TestKey(editor, gui.KeyHome, 0),
		w.TestKey(editor, gui.KeyDelete, 0),
		w.TestType(editor, first),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestGuideSaveRefused(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}, {1007, "Ada"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, customersPage, "customers")
	const banner = `Not saved. Start these names with a capital letter: "gus", "dan"`

	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "gus")
	added := app.Selection.ActiveRowID
	guideSelect(w, app, "640")
	guideRetype(t, w, "d")

	guideSave(t, w, "customers")
	guideStored(t, store, "Eva Dan Ada")
	guideWants(t, w, "after the refused save", banner, "Save failed | Draft 1 Dirty 2 Delete 0", "gus", "dan")
	if app.Message != banner {
		t.Errorf("message %q", app.Message)
	}

	guideSelect(w, app, added)
	guideRetype(t, w, "G")
	guideSelect(w, app, "640")
	guideRetype(t, w, "D")
	guideSave(t, w, "customers")
	// Dan is back to what is stored, so only the new row is left to save.
	guideStored(t, store, "Eva Dan Ada Gus", "INSERT INTO customers (name) VALUES (Gus)")
	guideWants(t, w, "after the save", "Clean", "Gus", "Dan")
	if slices.Contains(guideTexts(w), banner) {
		t.Error("the banner stays after a save that worked")
	}
}

// Cancel throws the refused changes away but does not tell the app, so
// the banner stays until the user closes it.
func TestGuideSaveRefusedCancel(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}, {1007, "Ada"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, customersPage, "customers")
	const banner = `Not saved. Start these names with a capital letter: "gus"`

	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "gus")
	guideSave(t, w, "customers")
	guideClick(t, w, "customers", "customers:crud_cancel")
	guideLoad(t, w, "customers")
	guideWants(t, w, "after Cancel", banner, "Clean", "Eva", "Dan", "Ada")
	if slices.Contains(guideTexts(w), "gus") {
		t.Error("the refused row is still there after Cancel")
	}

	if err := w.TestClick("close-message"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(guideTexts(w), banner) {
		t.Error("the banner stays after its close button")
	}
	if app.Message != "" {
		t.Errorf("message %q", app.Message)
	}
	guideStored(t, store, "Eva Dan Ada")
}
