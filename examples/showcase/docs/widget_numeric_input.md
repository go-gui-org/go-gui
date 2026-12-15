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

## Key Properties

| Property    | Type             | Description                               |
| ----------- | ---------------- | ----------------------------------------- |
| Text        | string           | Current text value                        |
| Value       | Opt[float64]     | Parsed numeric value                      |
| Placeholder | string           | Hint text shown when empty                |
| Decimals    | int              | Decimal places                            |
| Min         | Opt[float64]     | Minimum allowed value                     |
| Max         | Opt[float64]     | Maximum allowed value                     |
| Mode        | NumericInputMode | Number, currency, or percent              |
| StepCfg     | NumericStepCfg   | Step button configuration                 |
| Number      | NumberFormat     | Fixed number format (unset: the locale's) |
| Disabled    | bool             | Disable interaction                       |
| Invisible   | bool             | Hide without removing from layout         |
| Sizing      | Sizing           | Combined axis sizing mode                 |
| Width       | float32          | Fixed width                               |
| Height      | float32          | Fixed height                              |
| MinWidth    | float32          | Minimum width                             |
| MaxWidth    | float32          | Maximum width                             |
| MinHeight   | float32          | Minimum height                            |
| MaxHeight   | float32          | Maximum height                            |

## Appearance

| Property         | Type      | Description                                      |
| ---------------- | --------- | ------------------------------------------------ |
| Padding          | Padding   | Inner padding                                    |
| Radius           | Radius    | Corner radius                                    |
| SizeBorder       | Border    | Border width                                     |
| Color            | Color     | Resting fill only; wins over Colors.Base         |
| Colors           | ColorSet  | Per-state colors: fill, hover, focus, border ... |
| TextStyle        | TextStyle | Text styling                                     |
| PlaceholderStyle | TextStyle | Placeholder text styling                         |

## Events

| Callback      | Signature                            | Fired when                   |
| ------------- | ------------------------------------ | ---------------------------- |
| OnTextChanged | func(string, EventCtx)               | Text changes                 |
| OnValueCommit | func(Opt[float64], string, EventCtx) | Value committed (blur/enter) |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
