package gui

import "testing"

// subtleFor read its polarity off the subject color, not off the
// theme. A dark-leaning accent on a dark theme therefore took the light
// ladder's alpha, and two status colors of opposite lightness in one
// theme washed at two different strengths.
func TestSubtleForReadsThemePolarity(t *testing.T) {
	darkBG := RGB(30, 30, 30)
	darkText := RGB(230, 230, 230)
	// A deep navy is darker than the ground it sits on; a pale green
	// is lighter. Both are subtle washes in the same dark theme, so
	// both take the dark ladder's 40.
	navy := subtleFor(RGB(20, 20, 90), darkText, darkBG)
	pale := subtleFor(RGB(160, 220, 160), darkText, darkBG)
	if navy.A != 40 || pale.A != 40 {
		t.Errorf("dark theme washes = %d and %d, want 40 for both",
			navy.A, pale.A)
	}

	lightBG := RGB(245, 245, 245)
	lightText := RGB(20, 20, 20)
	onLight := subtleFor(RGB(20, 20, 90), lightText, lightBG)
	if onLight.A != 30 {
		t.Errorf("light theme wash = %d, want 30", onLight.A)
	}
}

// The whole-theme form: every derived subtle slot of a preset shares
// one alpha, whatever the lightness of the color being washed.
func TestThemeSubtleSlotsShareOnePolarity(t *testing.T) {
	for _, th := range []Theme{ThemeDark, ThemeLight} {
		slots := map[string]Color{
			"accent":  th.ColorAccentSubtle,
			"success": th.ColorSuccessSubtle,
			"warning": th.ColorWarningSubtle,
			"error":   th.ColorErrorSubtle,
		}
		want := th.ColorAccentSubtle.A
		for name, c := range slots {
			if c.A != want {
				t.Errorf("%s: %s subtle alpha = %d, want %d",
					th.Name, name, c.A, want)
			}
		}
	}
}

// Body text has the body size, also in bold and italic: a bold word at
// a different size from the sentence around it was an old bug.
func TestPresetBodyMatchesDef(t *testing.T) {
	for _, th := range []Theme{ThemeDark, ThemeLight, themeGnome} {
		for name, got := range map[string]float32{
			"TitleSmall": th.TextStyleTitleSmall.Size,
			"BoldItalic": th.TextStyleBody.Italic().Bold().Size,
			"Code":       th.TextStyleCode.Size - 1, // sits 1 above
		} {
			if got != th.TextStyleDef.Size {
				t.Errorf("%s: %s size = %v, want the body size %v",
					th.Name, name, got, th.TextStyleDef.Size)
			}
		}
		if th.TextStyleBody.Size != th.TextStyleDef.Size {
			t.Errorf("%s: Body size = %v, want the body size %v",
				th.Name, th.TextStyleBody.Size, th.TextStyleDef.Size)
		}
	}
}
