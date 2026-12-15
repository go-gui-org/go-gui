package gui

import (
	"slices"
	"testing"
)

// A list search ignores case for all letters, compares letters and not
// their bytes, and counts a gap in letters (#1542).
func TestListSearchIgnoresCase(t *testing.T) {
	t.Parallel()
	items := make([]listCoreItem, 0, 8)
	for _, l := range []string{"Äpfel", "äpfel", "Apfel", "МОСКВА", "ΟΔΟΣ", "打开", "ÜöX", "ÜX"} {
		items = append(items, listCoreItem{ID: l, Label: l})
	}
	for _, c := range []struct {
		query string
		want  []string
	}{
		{"äp", []string{"Äpfel", "äpfel"}},
		{"Äp", []string{"Äpfel", "äpfel"}},
		{"ÄL", []string{"Äpfel", "äpfel"}},
		{"ap", []string{"Apfel"}},
		{"москва", []string{"МОСКВА"}},
		{"οδος", []string{"ΟΔΟΣ"}},
		{"开", []string{"打开"}},
		// 所 has the first byte of 打 and the others of 开.
		{"所", nil},
		// The closer match comes first.
		{"üx", []string{"ÜX", "ÜöX"}},
	} {
		if got := listCorePrepare(items, c.query, 0).IDs; !slices.Equal(got, c.want) {
			t.Errorf("query %q finds %q, want %q", c.query, got, c.want)
		}
		var got []string
		for _, i := range listCoreFilter(items, c.query) {
			got = append(got, items[i].ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("listCoreFilter: query %q finds %q, want %q", c.query, got, c.want)
		}
	}
	// Only letters between matches count, not those before the first.
	if got := listCoreFuzzyScore("ßßÜöX", "üx"); got != 1 {
		t.Errorf("score = %d, want 1: one letter lies between", got)
	}
}

// The search boxes of Combobox and CommandPalette use it.
func TestSearchBoxesIgnoreCase(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 500, Height: 500})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Combobox(ComboboxCfg{ID: "box", Items: []string{"Äpfel", "Birnen"}, OnSelect: func(string, EventCtx) {}}),
			CommandPalette(CommandPaletteCfg{ID: "pal", Items: []CommandPaletteItem{{ID: "a", Label: "Öffnen"}, {ID: "b", Label: "Sichern"}},
				OnAction: func(string, EventCtx) {}}),
		}})
	})
	comboboxOpen("box", "box", w)
	StateMap[string, string](w, nsComboboxQuery, capModerate).Set("box", "äp")
	layout := w.TestRender(nil)
	if !layoutContainsText(layout, "Äpfel") || layoutContainsText(layout, "Birnen") {
		t.Error(`the Combobox does not list only "Äpfel" for "äp"`)
	}
	StateMap[string, bool](w, nsCombobox, capModerate).Set("box", false)
	CommandPaletteShow("pal", w)
	StateMap[string, string](w, nsCmdPaletteQuery, capModerate).Set("pal", "öff")
	layout = w.TestRender(nil)
	if !layoutContainsText(layout, "Öffnen") || layoutContainsText(layout, "Sichern") {
		t.Error(`the CommandPalette does not list only "Öffnen" for "öff"`)
	}
}

func TestFileBrowserQueryIgnoresCase(t *testing.T) {
	t.Parallel()
	st := &fileBrowserState{}
	for _, n := range []string{"Ärger.txt", "ärger.md", "Arger.txt", "ΟΔΟΣ.txt", "Report.TXT"} {
		st.all = append(st.all, fileBrowserEntry{name: n})
	}
	for _, c := range []struct {
		query string
		want  []string
	}{
		{"ÄRG", []string{"Ärger.txt", "ärger.md"}},
		{"ärg", []string{"Ärger.txt", "ärger.md"}},
		{"οδος", []string{"ΟΔΟΣ.txt"}},
		{"t.t", []string{"Report.TXT"}},
		{"reportx", nil},
	} {
		st.query = c.query
		fileBrowserRefilter(st)
		var got []string
		for _, e := range st.entries {
			got = append(got, e.name)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("query %q finds %q, want %q", c.query, got, c.want)
		}
	}
}
