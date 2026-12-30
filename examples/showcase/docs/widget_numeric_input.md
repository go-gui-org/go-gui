Locale-aware numeric input with optional step buttons, currency/percent modes,
and min/max validation.

## Usage

```go
// orderApp is the app's own state.
type orderApp struct {
	QtyText string
	Qty     gui.Opt[float64]
}

func qtyField(app *orderApp) gui.View {
	return gui.NumericInput(gui.NumericInputCfg{
		ID:          "qty",
		Text:        app.QtyText,
		Value:       app.Qty,
		Placeholder: "Enter number",
		Decimals:    2,
		Min:         gui.Some(0.0),
		Max:         gui.Some(999.0),
		OnTextChanged: func(text string, ctx gui.EventCtx) {
			gui.State[orderApp](ctx.Window).QtyText = text
		},
		OnValueCommit: func(v gui.Opt[float64], text string, ctx gui.EventCtx) {
			a := gui.State[orderApp](ctx.Window)
			a.Qty = v
			a.QtyText = text
		},
	})
}
```

## Text, Value and Locale

The field shows `Text`, not `Value`. Store both from the callbacks, as above.

The field reads and writes numbers as the app's locale does: `1,234.50` in
English, `1.234,50` in German. To put a number into the field yourself, such as
a saved price, write it with the locale when you show the field:

```go
// showQty puts a saved number into the field. Call it when you show
// the field.
func showQty(app *orderApp, qty float64) {
	app.Qty = gui.Some(qty)
	app.QtyText = gui.CurrentLocale().FormatNumber(qty, 2, 2)
}
```

Do not use `strconv` or `fmt` for this: `1234.5` is not a number in German.

When the locale changes, a field that has been shown converts its text, so
`1,500` becomes `1.500` and the number stays 1500. A field that has not been
shown yet reads its text by the new locale, and `1,500` is then 1.5. Write the
text when you show the field, not at start-up.

### A Fixed Format

`Number` fixes the format, whatever the locale is. A symbol you leave out is the
English one:

```go
func versionField(text string) gui.View {
	return gui.NumericInput(gui.NumericInputCfg{
		ID:       "version",
		Text:     text,
		Decimals: 1,
		Number:   gui.LocaleEnUS.Number,
	})
}
```

## Currency Mode

```go
gui.NumericInput(gui.NumericInputCfg{
    ID:   "price",
    Mode: gui.NumericCurrency,
})
```

The symbol is `$` unless you set `CurrencyCfg`. It does not follow the locale: a
dollar amount stays a dollar amount for a German reader.

```go
CurrencyCfg: gui.NumericCurrencyModeCfg{
    Symbol:   "€",
    Position: gui.AffixSuffix,
},
```

`Position` is `gui.AffixPrefix` (the default) or `gui.AffixSuffix`. The symbol
sits against the number with no space. `CurrencyCfg` takes `$` only when the
whole struct is zero: a struct with a `Position` and no `Symbol` shows no symbol
at all. Typed text may include the symbol on its own side or leave it out. A
symbol on the other side stays in the text, and the text does not parse.
`PercentCfg` works the same way, with `%` as a suffix.

## Percent Mode

With `Mode: gui.NumericPercent` the value is a fraction and the text is a
percent. `Value` 0.25 shows as `25%`, and typing `25` commits 0.25. A step moves
the shown percent: `Step: 1` adds one percent point. The field shows `Text`, as
above, so the app stores the committed text (`25%`) as well as the value. The
symbol is a `%` suffix unless you set `PercentCfg`.

## Commit and Stepping

`OnValueCommit` runs on Enter, on focus loss and on every step. The value it
gets is clamped to `Min` and `Max` and rounded to `Decimals`, and the text is
that value formatted. Empty text commits an unset value. Text that does not
parse commits `Value` instead.

Up and Down arrows step by default (`StepCfg.KeyboardDisabled` turns them off).
Shift multiplies a step by 10 and Alt by 0.1. Set `StepCfg.ShowButtons` for step
buttons and `StepCfg.MouseWheel` for wheel stepping. A step starts from `Value`
when it is set, else from the text. A step refused at `Min` or `Max` plays the
theme's error sound unless `SoundDisabled` is set. A `ReadOnly` field neither
steps nor commits.

## Key Properties

| Property      | Type                   | Description                                   |
| ------------- | ---------------------- | --------------------------------------------- |
| Text          | string                 | Text the field shows (controlled)             |
| Value         | Opt[float64]           | Last committed value; step seed               |
| Placeholder   | string                 | Hint text shown when empty                    |
| Decimals      | int                    | Decimal places; 0 refuses the separator       |
| Min           | Opt[float64]           | Minimum allowed value                         |
| Max           | Opt[float64]           | Maximum allowed value                         |
| Mode          | NumericInputMode       | Number, currency, or percent                  |
| StepCfg       | NumericStepCfg         | Step size, keys, wheel and buttons            |
| CurrencyCfg   | NumericCurrencyModeCfg | Currency symbol and side (default `$` prefix) |
| PercentCfg    | NumericPercentModeCfg  | Percent symbol and side (default `%` suffix)  |
| Number        | NumberFormat           | Fixed number format (unset: the locale's)     |
| Label         | string                 | Label above the field; fills A11YLabel        |
| ReadOnly      | bool                   | Focusable and selectable, no edits or steps   |
| FocusDisabled | bool                   | Opt out of the default-on focus               |
| SoundDisabled | bool                   | No error cue for a step refused at a bound    |
| Disabled      | bool                   | Disable interaction                           |
| Invisible     | bool                   | Takes no space and draws nothing              |
| Sizing        | Sizing                 | Combined axis sizing mode                     |
| Width         | float32                | Fixed width                                   |
| Height        | float32                | Fixed height                                  |
| MinWidth      | float32                | Minimum width                                 |
| MaxWidth      | float32                | Maximum width                                 |
| MinHeight     | float32                | Minimum height                                |
| MaxHeight     | float32                | Maximum height                                |

## Appearance

| Property         | Type       | Description                                                              |
| ---------------- | ---------- | ------------------------------------------------------------------------ |
| Padding          | Padding    | Inner padding                                                            |
| Radius           | Radius     | Corner radius                                                            |
| SizeBorder       | Border     | Border width                                                             |
| Shadow           | *BoxShadow | Box shadow of the field; nil draws none. The focus glow is drawn over it |
| Color            | Color      | Resting fill only; wins over Colors.Base                                 |
| Colors           | ColorSet   | Per-state colors: fill, hover, focus, border ...                         |
| TextStyle        | TextStyle  | Text styling                                                             |
| PlaceholderStyle | TextStyle  | Unset: TextStyle's font, size and spacing; color below the table         |

An unset `PlaceholderStyle` keeps a text color of your own at the theme's
placeholder alpha. The theme's text color, or none, takes the theme's
placeholder color. A gradient or stroke on `TextStyle` is not carried over.

## Events

| Callback      | Signature                            | Fired when                   |
| ------------- | ------------------------------------ | ---------------------------- |
| OnTextChanged | func(string, EventCtx)               | Each accepted edit, raw text |
| OnValueCommit | func(Opt[float64], string, EventCtx) | Enter, focus loss or a step  |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
