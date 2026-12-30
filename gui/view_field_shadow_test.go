package gui

import "testing"

// Field frames take an app's own shadow (#1748). The focus glow is drawn
// over it, so focus never removes the elevation.

// fieldShadow is distinct from every theme shadow, so a recorded command
// can be matched to it by its blur radius.
func fieldShadow() *BoxShadow {
	return &BoxShadow{Color: RGBA(0, 0, 0, 90), OffsetY: 2, BlurRadius: 11}
}

func ringTheme(t *testing.T, ring *BoxShadow) Theme {
	t.Helper()
	saved := guiTheme
	t.Cleanup(func() { guiTheme = saved })
	cfg := baseDarkCfg()
	cfg.Name = "field-shadow-test"
	cfg.FocusRing = ring
	guiTheme = ThemeMaker(cfg)
	return guiTheme
}

func shadowBlurs(cmds []RenderCmd) []float32 {
	var out []float32
	for i := range cmds {
		if cmds[i].Kind == RenderShadow {
			out = append(out, cmds[i].BlurRadius)
		}
	}
	return out
}

func TestFieldShadowStaysUnderFocusRing(t *testing.T) {
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	theme := ringTheme(t, ring)
	sh := fieldShadow()
	cases := []struct {
		name    string
		focusID string
		build   func() View
	}{
		{"input", "f", func() View {
			return Input(InputCfg{ID: "f", Shadow: sh})
		}},
		{"labelled_input", "f", func() View {
			return Input(InputCfg{ID: "f", Label: "Name", Shadow: sh})
		}},
		{"numeric_input", "f", func() View {
			return NumericInput(NumericInputCfg{ID: "f", Shadow: sh})
		}},
		{"numeric_input_steps", "f:field", func() View {
			return NumericInput(NumericInputCfg{ID: "f", Shadow: sh,
				StepCfg: NumericStepCfg{ShowButtons: true}})
		}},
		{"input_date", "f", func() View {
			return InputDate(InputDateCfg{ID: "f", Shadow: sh})
		}},
		{"select", "f", func() View {
			return Select(SelectCfg{ID: "f", Items: []string{"a"}, Shadow: sh})
		}},
		{"combobox", "f", func() View {
			return Combobox(ComboboxCfg{ID: "f", Items: []string{"a"}, Shadow: sh})
		}},
		{"input_group", "f:in", func() View {
			return InputGroup(InputGroupCfg{ID: "f", Shadow: sh,
				Segments: []InputGroupSegment{
					InputGroupInput(InputCfg{ID: "in"}),
				}})
		}},
		{"button", "f", func() View {
			return Button(ButtonCfg{ID: "f", Shadow: sh,
				OnClick: func(EventCtx) {},
				Content: []View{Text(TextCfg{Text: "ok"})}})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := func(*Window) View { return tc.build() }
			rest := shadowBlurs(frameCmds(t, theme, build, "", nil))
			if len(rest) != 1 || rest[0] != sh.BlurRadius {
				t.Errorf("at rest: shadow blurs %v, want [%v]", rest, sh.BlurRadius)
			}
			got := shadowBlurs(frameCmds(t, theme, build, tc.focusID, nil))
			if len(got) != 2 || got[0] != sh.BlurRadius || got[1] != ring.BlurRadius {
				t.Errorf("focused: shadow blurs %v, want [%v %v]",
					got, sh.BlurRadius, ring.BlurRadius)
			}
		})
	}
}

// A theme with no ring draws the own shadow only.
func TestFieldShadowWithoutThemeRing(t *testing.T) {
	theme := ringTheme(t, nil)
	sh := fieldShadow()
	build := func(*Window) View { return Input(InputCfg{ID: "f", Shadow: sh}) }
	if got := countShadows(frameCmds(t, theme, build, "f", nil)); got != 1 {
		t.Errorf("focused: emitted %d shadows, want 1", got)
	}
}

// The group clips its segments, so a segment's shadow is dropped.
func TestInputGroupSegmentShadowIsDropped(t *testing.T) {
	theme := ringTheme(t, nil)
	build := func(*Window) View {
		return InputGroup(InputGroupCfg{ID: "g", Segments: []InputGroupSegment{
			InputGroupInput(InputCfg{ID: "in", Shadow: fieldShadow()}),
			InputGroupSelect(SelectCfg{ID: "sel", Items: []string{"a"},
				Shadow: fieldShadow()}),
			InputGroupButton(ButtonCfg{ID: "btn", Shadow: fieldShadow(),
				OnClick: func(EventCtx) {},
				Content: []View{Text(TextCfg{Text: "ok"})}}),
		}})
	}
	if got := countShadows(frameCmds(t, theme, build, "", nil)); got != 0 {
		t.Errorf("emitted %d shadows, want 0", got)
	}
}

// The field's shadow goes on the field. The popup keeps the theme's.
func TestFieldShadowDoesNotReachPopup(t *testing.T) {
	sh := fieldShadow()
	cases := []struct {
		name  string
		popup *BoxShadow
		open  func(*Window)
		build func() View
	}{
		{"select", ThemeDark.selectStyle.Shadow,
			func(w *Window) {
				StateMap[string, bool](w, nsSelect, capModerate).Set("f", true)
			},
			func() View {
				return Select(SelectCfg{ID: "f", Items: []string{"a"}, Shadow: sh})
			}},
		{"input_date", ThemeDark.datePickerStyle.Shadow,
			func(w *Window) {
				StateMap[string, bool](w, nsInputDate, capModerate).Set("f", true)
			},
			func() View {
				return InputDate(InputDateCfg{ID: "f", Shadow: sh})
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.popup == nil {
				t.Fatal("theme has no popover shadow")
			}
			build := func(*Window) View { return tc.build() }
			got := shadowBlurs(frameCmds(t, ThemeDark, build, "", tc.open))
			var own, popup int
			for _, b := range got {
				switch b {
				case sh.BlurRadius:
					own++
				case tc.popup.BlurRadius:
					popup++
				}
			}
			if own != 1 || popup != 1 {
				t.Errorf("shadow blurs %v, want one own and one popup", got)
			}
		})
	}
}
