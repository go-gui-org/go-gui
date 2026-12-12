# Toggle Button

> **Framework:** input **Description:** `ToggleButton` and `ButtonCfg.Icon`: a
> toolbar of icon-only toggle buttons, a toggle button with an icon and a label,
> and a button with an icon.

![Preview](screenshot.png)

<!-- explorer: tags=input category=input run=go -->

---

## Run

```sh
go run ./examples/toggle_button/
```

## What it demonstrates

- `gui.ToggleButton` is a button that stays pressed while `Selected` is true.
  Use it where each button keeps its own on/off state, such as Bold and Italic
  on a toolbar. For one choice out of several, use `SegmentedControl` or a
  `ToggleGroup`.
- The app owns the state. `OnClick` flips a field, and the next frame draws the
  button from it.
- A selected toggle button paints `Colors.Selected`. Unset, that is the theme's
  `ColorAccentSubtle`. It reports `AccessRoleToggleButton`, with
  `AccessStateChecked` while pressed, and plays the theme's `ToggleOn` /
  `ToggleOff` cue.
- `ButtonCfg.Icon` and `ToggleButtonCfg.Icon` draw an icon before the label.
  With no label the button is icon-only. Set `A11YLabel` on an icon-only button.

## How it works

```go
// formatToolbar is a row of icon-only toggle buttons. Each one keeps its
// own on/off state. Icon-only buttons set A11YLabel, because a glyph
// from an icon font gives a screen reader no name.
func formatToolbar(app *App) gui.View {
	toggle := func(id, label, glyph string, selected bool, flip func(s *App)) gui.View {
		return gui.ToggleButton(gui.ToggleButtonCfg{
			ID:       id,
			Icon:     gui.IconCfg{Glyph: glyph},
			Variant:  gui.ButtonGhost,
			Selected: selected,
			A11YCfg:  gui.A11YCfg{A11YLabel: label},
			OnClick: func(ctx gui.EventCtx) {
				flip(gui.State[App](ctx.Window))
				ctx.Consume()
			},
		})
	}
	return gui.Row(gui.ContainerCfg{
		ID:         "format",
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			toggle("bold", "Bold", gui.IconBold, app.Bold, func(s *App) { s.Bold = !s.Bold }),
			toggle("italic", "Italic", gui.IconItalic, app.Italic, func(s *App) { s.Italic = !s.Italic }),
			toggle("underline", "Underline", gui.IconUnderline, app.Underline, func(s *App) { s.Underline = !s.Underline }),
		},
	})
}
```
