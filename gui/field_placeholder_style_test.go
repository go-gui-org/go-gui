package gui

import (
	"testing"
	"time"
)

// A field with its own TextStyle and no PlaceholderStyle drew its
// placeholder at the theme's size, so it changed height at the first
// typed character (issue #1525).

// placeholderFields are the five widgets with a PlaceholderStyle.
// filled selects a value; defaults runs the widget's defaults function
// and returns the style it settled on.
var placeholderFields = []struct {
	name     string
	view     func(text TextStyle, placeholder string, filled bool) View
	defaults func(text, placeholder TextStyle) TextStyle
}{
	{
		name: "input",
		view: func(ts TextStyle, ph string, filled bool) View {
			cfg := InputCfg{ID: "f", TextStyle: ts, Placeholder: ph}
			if filled {
				cfg.Text = "1"
			}
			return Input(cfg)
		},
		defaults: func(ts, ps TextStyle) TextStyle {
			cfg := InputCfg{ID: "f", TextStyle: ts, PlaceholderStyle: ps}
			applyInputDefaults(&cfg)
			return cfg.PlaceholderStyle
		},
	},
	{
		name: "numeric_input",
		view: func(ts TextStyle, ph string, filled bool) View {
			cfg := NumericInputCfg{ID: "f", TextStyle: ts, Placeholder: ph}
			if filled {
				cfg.Text = "1"
			}
			return NumericInput(cfg)
		},
		defaults: func(ts, ps TextStyle) TextStyle {
			cfg := NumericInputCfg{ID: "f", TextStyle: ts, PlaceholderStyle: ps}
			applyNumericInputDefaults(&cfg)
			return cfg.PlaceholderStyle
		},
	},
	{
		name: "select",
		view: func(ts TextStyle, ph string, filled bool) View {
			cfg := SelectCfg{
				ID: "f", TextStyle: ts, Placeholder: ph,
				Items: []string{"1"},
			}
			if filled {
				cfg.Selected = []string{"1"}
			}
			return Select(cfg)
		},
		defaults: func(ts, ps TextStyle) TextStyle {
			cfg := SelectCfg{ID: "f", TextStyle: ts, PlaceholderStyle: ps}
			applySelectDefaults(&cfg)
			return cfg.PlaceholderStyle
		},
	},
	{
		name: "combobox",
		view: func(ts TextStyle, ph string, filled bool) View {
			cfg := ComboboxCfg{
				ID: "f", TextStyle: ts, Placeholder: ph,
				Items: []string{"1"},
			}
			if filled {
				cfg.Value = "1"
			}
			return Combobox(cfg)
		},
		defaults: func(ts, ps TextStyle) TextStyle {
			cfg := ComboboxCfg{ID: "f", TextStyle: ts, PlaceholderStyle: ps}
			applyComboboxDefaults(&cfg)
			return cfg.PlaceholderStyle
		},
	},
	{
		name: "input_date",
		view: func(ts TextStyle, ph string, filled bool) View {
			cfg := InputDateCfg{ID: "f", TextStyle: ts, Placeholder: ph}
			if filled {
				cfg.Date = time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
			}
			return InputDate(cfg)
		},
		defaults: func(ts, ps TextStyle) TextStyle {
			cfg := InputDateCfg{ID: "f", TextStyle: ts, PlaceholderStyle: ps}
			applyInputDateDefaults(&cfg)
			return cfg.PlaceholderStyle
		},
	},
}

// An empty field is as high as a filled one.
func TestPlaceholderKeepsFieldHeight(t *testing.T) {
	text := TextStyle{Color: RGB(10, 20, 30), Size: 20}
	for _, f := range placeholderFields {
		for _, ph := range []string{"", "hint"} {
			t.Run(f.name+"/placeholder="+ph, func(t *testing.T) {
				height := func(filled bool) float32 {
					w := &Window{}
					w.textMeasurer = rtfSelTestMeasurer{}
					root := arrangedIn(t, w, f.view(text, ph, filled))
					return root[0].Shape.Height
				}
				empty, filled := height(false), height(true)
				if empty != filled {
					t.Errorf("empty height %v, filled height %v", empty, filled)
				}
			})
		}
	}
}

func TestPlaceholderStyleDefaults(t *testing.T) {
	// A theme whose placeholder has its own hue.
	hue := RGBA(200, 40, 40, 180)
	prev := CurrentTheme()
	themeCfg := prev.Cfg
	themeCfg.ColorTextPlaceholder = hue
	SetTheme(ThemeMaker(themeCfg))
	t.Cleanup(func() { SetTheme(prev) })

	role := guiTheme.TextStylePlaceholder
	themeColor := guiTheme.TextStyleDef.Color
	own := RGB(10, 20, 30)
	grad := testTextGradient()
	explicit := TextStyle{Color: RGB(1, 2, 3), Size: 9}

	for _, f := range placeholderFields {
		t.Run(f.name, func(t *testing.T) {
			got := f.defaults(TextStyle{Color: own, Size: 20}, TextStyle{})
			if want := RGBA(own.R, own.G, own.B, role.Color.A); got.Color != want {
				t.Errorf("own color: color %v, want %v", got.Color, want)
			}
			if got.Size != 20 {
				t.Errorf("own color: size %v, want 20", got.Size)
			}

			got = f.defaults(TextStyle{Color: themeColor, Size: 20}, TextStyle{})
			if got.Color != hue || got.Size != 20 {
				t.Errorf("theme color: got %v at %v, want %v at 20",
					got.Color, got.Size, hue)
			}

			got = f.defaults(TextStyle{Size: 20}, TextStyle{})
			if got.Color != role.Color || got.Size != 20 {
				t.Errorf("no color: got %v at %v, want %v at 20",
					got.Color, got.Size, role.Color)
			}

			got = f.defaults(
				TextStyle{Color: own, Size: 20, Gradient: grad}, TextStyle{})
			if got.Gradient != nil {
				t.Error("gradient not cleared")
			}

			// A stroke draws at its own alpha, so it would outline the
			// placeholder at full strength.
			got = f.defaults(TextStyle{
				Color: own, Size: 20, StrokeColor: own, StrokeWidth: 2,
			}, TextStyle{})
			if got.StrokeColor != role.StrokeColor ||
				got.StrokeWidth != role.StrokeWidth {
				t.Errorf("stroke not cleared: %v at %v",
					got.StrokeColor, got.StrokeWidth)
			}

			got = f.defaults(TextStyle{}, TextStyle{})
			if got.Color != role.Color || got.Size != role.Size ||
				got.Family != role.Family {
				t.Errorf("unset TextStyle: got %+v, want %+v", got, role)
			}

			got = f.defaults(TextStyle{Color: own, Size: 20}, explicit)
			if got != explicit {
				t.Errorf("explicit style changed: %+v", got)
			}
		})
	}
}
