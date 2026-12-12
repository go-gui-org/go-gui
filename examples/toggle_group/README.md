# Toggle Group

> **Framework:** input **Description:** `ToggleGroup`: one selection state
> shared by a set of toggle buttons, switches, checkboxes or radios.

![Preview](screenshot.png)

<!-- explorer: tags=input category=input run=go -->

---

## Run

```sh
go run ./examples/toggle_group/
```

## What it demonstrates

- `gui.ToggleGroupRow` and `gui.ToggleGroupColumn` own the group: the option IDs
  (`ScopeIDN(groupID, "opt", i)` from the resolved group ID), the a11y group
  role, and the selected state of each option. `Kind` picks the control that
  each option draws: `ToggleGroupRadio` (the zero value), `ToggleGroupCheckbox`,
  `ToggleGroupSwitch` or `ToggleGroupButton`.
- The app owns the selection. `OnSelect` reports the clicked option's value. For
  single selection the app stores it in `Value`.
- With `Multiple`, the group reads `Values`. `OnSelect` still reports one value,
  and the app adds it to its set or removes it. A radio group is always
  single-select.
- `Layout` arranges the option views, here in a wrapping row. The result goes
  inside the group box, so the group keeps its ID scope, title and role.
- `RadioButtonGroupRow` and `RadioButtonGroupColumn` are a `ToggleGroup` of kind
  `ToggleGroupRadio`.

## How it works

A single-select toolbar:

```go
// alignToolbar is a single-select group of icon-only toggle buttons.
// The group sets each option's selected state from Value and reports
// the clicked option to OnSelect. Icon-only options set A11YLabel.
func alignToolbar(app *App) gui.View {
	return gui.ToggleGroupRow(gui.ToggleGroupCfg{
		ID:         "align",
		Kind:       gui.ToggleGroupButton,
		Variant:    gui.ButtonGhost,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Value:      app.Align,
		Options: []gui.ToggleOption{
			{Value: "left", Icon: gui.IconCfg{Glyph: gui.IconAlignLeft},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align left"}},
			{Value: "center", Icon: gui.IconCfg{Glyph: gui.IconAlignCenter},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align center"}},
			{Value: "right", Icon: gui.IconCfg{Glyph: gui.IconAlignRight},
				A11YCfg: gui.A11YCfg{A11YLabel: "Align right"}},
		},
		OnSelect: func(v string, ctx gui.EventCtx) {
			gui.State[App](ctx.Window).Align = v
			ctx.Consume()
		},
	})
}
```

A multi-select switch group:

```go
// notifyGroup is a multi-select group of switches. With Multiple the
// group reads Values, and OnSelect still reports one clicked value:
// the app adds it to its set or removes it.
func notifyGroup(app *App) gui.View {
	return gui.ToggleGroupColumn(gui.ToggleGroupCfg{
		ID:       "notify",
		Title:    "Notifications",
		Kind:     gui.ToggleGroupSwitch,
		Multiple: true,
		Values:   app.Notify,
		Options: []gui.ToggleOption{
			{Label: "Email", Value: "email"},
			{Label: "Push", Value: "push"},
			{Label: "SMS", Value: "sms"},
		},
		OnSelect: func(v string, ctx gui.EventCtx) {
			s := gui.State[App](ctx.Window)
			s.Notify = flip(s.Notify, v)
			ctx.Consume()
		},
	})
}

// flip adds v to set, or removes it when it is there already.
func flip(set []string, v string) []string {
	if i := slices.Index(set, v); i >= 0 {
		return slices.Delete(set, i, i+1)
	}
	return append(set, v)
}
```
