package gui

import "testing"

// TestGoldenPlaceholderTextStyle records an empty field with its own text
// style: the placeholder takes the size and the color of that style,
// dimmed (#1525).
func TestGoldenPlaceholderTextStyle(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{
		State:  new(int),
		Width:  goldenWidth,
		Height: goldenHeight,
	})
	w.SetView(wrapGoldenRoot(func(_ *Window) View {
		return Input(InputCfg{
			ID:          "in",
			Placeholder: "enter a value",
			TextStyle:   TextStyle{Color: RGB(40, 120, 200), Size: 20},
		})
	}))
	w.TestGolden(t, GoldenCfg{Dir: goldenDir, Name: "input_placeholder_text_style"})
}
