package gui

import (
	"strings"
	"testing"
)

// SelectOption.Detail is a hint at the right of a dropdown row (#1725).

func detailOptions() []SelectOption {
	return []SelectOption{
		{Label: "Go", Value: "go", Detail: "compiled"},
		{Label: "Python", Value: "py", Detail: "interpreted"},
	}
}

func TestSelectDetailNotInClosedField(t *testing.T) {
	got := selectRenderedFieldText(t, SelectCfg{
		ID: "lang", Selected: []string{"go"}, Options: detailOptions(),
	})
	if got != "Go" {
		t.Errorf("field text = %q, want the label only", got)
	}
}

func TestSelectDetailNotMatchedByTypeAhead(t *testing.T) {
	w := &Window{}
	cfg := &SelectCfg{ID: "lang", Options: detailOptions()}
	applySelectDefaults(cfg)
	StateMap[string, bool](w, nsSelect, capModerate).Set("lang", true)
	// "i" starts only the detail "interpreted".
	e := &Event{CharCode: 'i'}
	selectOnChar(cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"), e, w)
	if got := StateReadOr(w, nsSelectHL, "lang", 0); got != 0 {
		t.Errorf("highlight = %d, want 0: detail must not match", got)
	}
}

func TestComboboxDetailCopiedHashedNotMatched(t *testing.T) {
	opts := detailOptions()
	items := comboboxCoreItems(nil, nil, opts)
	if items[0].Detail != "compiled" {
		t.Fatalf("Detail = %q, want it copied", items[0].Detail)
	}
	if got := listCoreFilter(items, "interp"); len(got) != 0 {
		t.Errorf("filter matched the detail: %v", got)
	}
	before := comboboxOptionsHash(nil, opts)
	opts[0].Detail = "static"
	if comboboxOptionsHash(nil, opts) == before {
		t.Error("a Detail change does not change the options hash")
	}
}

func TestComboboxWidestLabelCountsDetail(t *testing.T) {
	w := &Window{}
	w.SetTextMeasurer(&mockTextMeasurer{})
	plain := comboboxCoreItems(nil, nil, []SelectOption{{Label: "ab"}})
	with := comboboxCoreItems(nil, nil,
		[]SelectOption{{Label: "ab", Detail: "cdef"}})
	a := comboboxWidestLabel(plain, TextStyle{}, w)
	b := comboboxWidestLabel(with, TextStyle{}, w)
	// The detail text (4 runes at 10 px) and the one gap before it.
	if want := 40 + defaultContainerStyle.Spacing; b-a != want {
		t.Errorf("widest grew by %v, want %v", b-a, want)
	}
}

// A long detail at MaxWidth is clipped: it shows, it starts after the label,
// and it ends inside the dropdown.
func TestSelectDetailDoesNotCoverLabel(t *testing.T) {
	// Short enough to leave room for part of the detail inside MaxWidth.
	const label = "Long label"
	detail := strings.Repeat("detail ", 30)
	for _, kind := range []string{"select", "combobox"} {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		opts := []SelectOption{{Label: label, Value: "v", Detail: detail}}
		ly := w.TestRender(func(vw *Window) View {
			if kind == "select" {
				StateMap[string, bool](vw, nsSelect, capModerate).Set("s", true)
				return Select(SelectCfg{ID: "s", Options: opts, MaxWidth: 300})
			}
			StateMap[string, bool](vw, nsCombobox, capModerate).Set("s", true)
			return Combobox(ComboboxCfg{ID: "s", Options: opts, MaxWidth: 300})
		})
		row, box := findTextParent(ly, detail)
		labelShape := findTextShape(ly, label)
		if labelShape == nil || box == nil {
			t.Fatalf("%s: row text missing", kind)
		}
		det := box.Children[0].Shape
		if box.Shape.Width >= det.Width {
			t.Errorf("%s: wrapper width %v did not shrink under the text %v",
				kind, box.Shape.Width, det.Width)
		}
		rowRight := row.Shape.X + row.Shape.Width - row.Shape.Padding.Right
		if got := box.Shape.X + box.Shape.Width; got > rowRight+0.5 {
			t.Errorf("%s: wrapper ends at %v, past the row's %v",
				kind, got, rowRight)
		}
		// What shows of the detail is its shape cut by its clip rect.
		left := f32Max(det.X, det.shapeClip.X)
		right := f32Min(det.X+det.Width, det.shapeClip.X+det.shapeClip.Width)
		if right <= left {
			t.Fatalf("%s: no part of the detail shows", kind)
		}
		if labelRight := labelShape.X + labelShape.Width; left < labelRight {
			t.Errorf("%s: detail drawn from %v, label ends at %v", kind,
				left, labelRight)
		}
		if right > rowRight+0.5 {
			t.Errorf("%s: detail drawn to %v, past the row's %v",
				kind, right, rowRight)
		}
	}
}

// findTextParent returns the layout that holds the given text and that
// layout's parent.
func findTextParent(ly *Layout, text string) (parent, box *Layout) {
	for i := range ly.Children {
		child := &ly.Children[i]
		for j := range child.Children {
			s := child.Children[j].Shape
			if s != nil && s.TC != nil && s.TC.Text == text {
				return ly, child
			}
		}
		if p, b := findTextParent(child, text); b != nil {
			return p, b
		}
	}
	return nil, nil
}

func findTextShape(ly *Layout, text string) *Shape {
	if ly.Shape != nil && ly.Shape.TC != nil && ly.Shape.TC.Text == text {
		return ly.Shape
	}
	for i := range ly.Children {
		if s := findTextShape(&ly.Children[i], text); s != nil {
			return s
		}
	}
	return nil
}

// In right-to-left layout the detail goes to the far end of the row, which is
// the left, not against the label.
func TestSelectDetailAtFarEndRTL(t *testing.T) {
	const label, detail = "A much longer option label", "hint"
	opts := []SelectOption{
		{Label: label, Value: "long"},
		{Label: "Go", Value: "go", Detail: detail},
	}
	for _, kind := range []string{"select", "combobox"} {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		ly := w.TestRender(func(vw *Window) View {
			var field View
			if kind == "select" {
				StateMap[string, bool](vw, nsSelect, capModerate).Set("s", true)
				field = Select(SelectCfg{ID: "s", Options: opts})
			} else {
				StateMap[string, bool](vw, nsCombobox, capModerate).Set("s", true)
				field = Combobox(ComboboxCfg{ID: "s", Options: opts})
			}
			return Column(ContainerCfg{
				TextDir: TextDirRTL, Content: []View{field},
			})
		})
		_, box := findTextParent(ly, detail)
		if box == nil {
			t.Fatalf("%s: detail missing", kind)
		}
		det := box.Children[0].Shape
		start := box.Shape.X + box.Shape.Padding.Left + box.Shape.SizeBorder
		if det.X > start+0.5 {
			t.Errorf("%s: detail at %v, want the left edge %v of its space",
				kind, det.X, start)
		}
	}
}

// go-glyph reads weight words as one word. A hyphenated name is taken as part
// of the family, so SVG font-weight 600 drew as regular.
func TestPangoWeightNamesAreOneWord(t *testing.T) {
	for w, want := range map[int]string{
		200: "Ultralight", 600: "Semibold", 800: "Ultrabold",
	} {
		if got := pangoWeightName(w); got != want {
			t.Errorf("pangoWeightName(%d) = %q, want %q", w, got, want)
		}
	}
}

// A theme can give secondary text its own hue. With the theme's text color the
// detail takes it; a caller's own text color keeps its hue.
func TestRowDetailStyleColor(t *testing.T) {
	oldSecondary := guiTheme.TextStyleSecondary.Color
	defer func() { guiTheme.TextStyleSecondary.Color = oldSecondary }()
	guiTheme.TextStyleSecondary.Color = RGBA(200, 0, 0, 160)

	themed := rowDetailStyle(TextStyle{Color: guiTheme.TextStyleDef.Color})
	if themed.Color != guiTheme.TextStyleSecondary.Color {
		t.Errorf("theme text: detail %v, want the secondary color", themed.Color)
	}
	own := rowDetailStyle(TextStyle{Color: RGB(0, 0, 200)})
	if want := RGBA(0, 0, 200, 160); own.Color != want {
		t.Errorf("own text: detail %v, want %v", own.Color, want)
	}
}
