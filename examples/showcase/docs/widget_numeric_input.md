Locale-aware numeric input with optional step buttons, currency/percent modes,
and min/max validation.

## Usage

```go
gui.NumericInput(gui.NumericInputCfg{
    ID:          "qty",
    Placeholder: "Enter number",
    Decimals:    2,
    Min:         gui.Some(0.0),
    Max:         gui.Some(999.0),
    OnValueCommit: func(v gui.Opt[float64], s string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Qty = v
    },
})
```

## Currency Mode

```go
gui.NumericInput(gui.NumericInputCfg{
    ID:   "price",
    Mode: gui.NumericCurrency,
})
```

## Key Properties

| Property    | Type             | Description                       |
| ----------- | ---------------- | --------------------------------- |
| Text        | string           | Current text value                |
| Value       | Opt[float64]     | Parsed numeric value              |
| Placeholder | string           | Hint text shown when empty        |
| Decimals    | int              | Decimal places                    |
| Min         | Opt[float64]     | Minimum allowed value             |
| Max         | Opt[float64]     | Maximum allowed value             |
| Mode        | NumericInputMode | Number, currency, or percent      |
| StepCfg     | NumericStepCfg   | Step button configuration         |
| Locale      | NumericLocaleCfg | Locale formatting rules           |
| Disabled    | bool             | Disable interaction               |
| Invisible   | bool             | Hide without removing from layout |
| Sizing      | Sizing           | Combined axis sizing mode         |
| Width       | float32          | Fixed width                       |
| Height      | float32          | Fixed height                      |
| MinWidth    | float32          | Minimum width                     |
| MaxWidth    | float32          | Maximum width                     |
| MinHeight   | float32          | Minimum height                    |
| MaxHeight   | float32          | Maximum height                    |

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
