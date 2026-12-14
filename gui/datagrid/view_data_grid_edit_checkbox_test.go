package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- dataGridEditorBoolValue ---

func TestEditorBoolValueTrue(t *testing.T) {
	for _, v := range []string{"1", "true", "yes", "y", "on", "  True  ", "YES"} {
		if !dataGridEditorBoolValue(v, "true", "false") {
			t.Errorf("expected true for %q", v)
		}
	}
}

func TestEditorBoolValueFalse(t *testing.T) {
	for _, v := range []string{"0", "false", "no", "", "n", "off", "maybe"} {
		if dataGridEditorBoolValue(v, "true", "false") {
			t.Errorf("expected false for %q", v)
		}
	}
}

// A column's own true and false values read back as what they mean;
// any other value falls back to the common spellings (#1533).
func TestEditorBoolValueColumnValues(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"ja", true},
		{" JA ", true},
		{"nein", false},
		{"Nein", false},
		{"true", true},
		{"1", true},
		{"false", false},
		{"", false},
		{"vielleicht", false},
	} {
		if got := dataGridEditorBoolValue(tc.value, "ja", "nein"); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.value, got, tc.want)
		}
	}
	// The column's false value wins over a common true spelling.
	if dataGridEditorBoolValue("on", "1", "on") {
		t.Error(`"on" is the column's false value, want unchecked`)
	}
}

// checkboxWindow is escCfg's grid with custom checkbox values and the
// "on" cell holding value.
func checkboxWindow(t *testing.T, value string) *gg.Window {
	t.Helper()
	cfg := escCfg()
	cfg.Columns[3].EditorTrueValue = "ja"
	cfg.Columns[3].EditorFalseValue = "nein"
	cfg.Rows[0].Cells["on"] = value
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	return w
}

// A checkbox column with its own true and false values toggles both
// ways: it read its own "ja" as unchecked and wrote "ja" for ever
// (#1533).
func TestCheckboxEditorCustomValuesToggle(t *testing.T) {
	w := checkboxWindow(t, "nein")
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
	for i, want := range []string{"ja", "nein", "ja"} {
		escPress(w, gg.KeySpace)
		if got := escCell(w, "on"); got != want {
			t.Fatalf("press %d: cell %q, want %q", i+1, got, want)
		}
	}
}

// A cell holding a common true spelling still shows checked, so the
// first press writes the column's false value.
func TestCheckboxEditorCustomValuesReadCommonTrue(t *testing.T) {
	w := checkboxWindow(t, "1")
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
	escPress(w, gg.KeySpace)
	if got := escCell(w, "on"); got != "nein" {
		t.Fatalf("cell %q, want nein", got)
	}
}
