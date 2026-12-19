package datagrid_test

import (
	"testing"
)

// A failed save keeps the changes, so the toolbar says both: that the
// save failed, and what is still unsaved (#1630).
func TestSaveFailedKeepsCounts(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}, {1007, "Ada"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, customersPage, "customers")

	guideSelect(w, app, "640")
	guideRetype(t, w, "d")
	guideWants(t, w, "before the save", "Draft 0 Dirty 1 Delete 0")
	guideSave(t, w, "customers")
	guideWants(t, w, "after the refused save", "Save failed | Draft 0 Dirty 1 Delete 0", "dan")

	// The next edit ends the failed save; the counts stay.
	guideRetype(t, w, "D")
	guideWants(t, w, "after the next edit", "Draft 0 Dirty 1 Delete 0")
}
