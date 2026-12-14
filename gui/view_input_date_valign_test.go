package gui

import "testing"

// A date field taller than its line shows the date in the middle, as an
// Input does, not at the top (#1493).
func TestInputDateCentersItsLine(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 300, Height: 200})
	root := w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{
				InputDate(InputDateCfg{ID: "d", Height: 80, Sizing: FillFixed}),
				Input(InputCfg{ID: "i", Height: 80, Sizing: FillFixed}),
			},
		})
	})
	for _, c := range []struct{ field, line string }{
		{"d", ScopeID("d", "input")},
		{"i", ""},
	} {
		field, ok := root.FindByID(c.field)
		if !ok {
			t.Fatalf("%s not found", c.field)
		}
		line := field
		if c.line != "" {
			if line, ok = root.FindByID(c.line); !ok {
				t.Fatalf("%s not found", c.line)
			}
		} else {
			for len(line.Children) > 0 {
				line = &line.Children[0]
			}
		}
		f, l := field.Shape, line.Shape
		if got, want := l.Y+l.Height/2, f.Y+f.Height/2; got-want > 0.5 || want-got > 0.5 {
			t.Errorf("%s: line center %v, want the field's %v", c.field, got, want)
		}
	}
}
