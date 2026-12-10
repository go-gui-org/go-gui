package datagrid

import (
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// lineBreakMeasurer breaks a line at CR and LF and returns the widest
// line, as the shaper does. Every byte is 8 px.
type lineBreakMeasurer struct{ dataGridRenderTextMeasurer }

func (lineBreakMeasurer) TextWidth(text string, _ gg.TextStyle) float32 {
	widest := 0
	for _, l := range strings.FieldsFunc(text, func(r rune) bool { return r == '\r' || r == '\n' }) {
		widest = max(widest, len(l))
	}
	return float32(widest) * 8
}

// Auto-fit sizes a column to the line its cells and its header show, line
// breaks as spaces (#1452), not to the widest line between the breaks.
func TestAutoFitMeasuresShownLine(t *testing.T) {
	for _, tc := range []struct {
		name, title, value, shown string
	}{
		{"cell", "T", "aaaaaaaaaa\r\nbb", "aaaaaaaaaa  bb"},
		{"title", "Title\nwith a break", "v", "Title with a break"},
	} {
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
		w.SetTextMeasurer(lineBreakMeasurer{})
		col := GridColumnCfg{ID: "c", Title: tc.title, MinWidth: gg.SomeF(1)}
		rows := []GridRow{{ID: "1", Cells: map[string]string{"c": tc.value}}}
		got := dataGridAutoFitWidth(rows, gg.TextStyle{}, gg.TextStyle{}, gg.PaddingNone, col, w)
		if want := float32(len(tc.shown))*8 + dataGridAutofitPadding; got != want {
			t.Errorf("%s: auto-fit width = %v, want the shown line, %v", tc.name, got, want)
		}
	}
}
