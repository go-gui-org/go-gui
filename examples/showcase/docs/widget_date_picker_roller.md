Rolling drum-style date selection. Supports mouse scroll, click, and keyboard
input. Each date component (day, month, year) renders as a scrollable drum.

## Usage

```go
gui.DatePickerRoller(gui.DatePickerRollerCfg{
    ID:           "dpr",
    SelectedDate: app.Date, // the app keeps the date; the roller does not
    DisplayMode:  gui.RollerMonthDayYear,
    VisibleItems: 5,
    LongMonths:   true,
    OnChange: func(t time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Date = t
    },
})
```

## Year-Only Roller

```go
gui.DatePickerRoller(gui.DatePickerRollerCfg{
    ID:           "dpr-year",
    SelectedDate: time.Date(app.Year, time.January, 1, 0, 0, 0, 0, time.UTC),
    DisplayMode:  gui.RollerYearOnly,
    MinYear:      2020,
    MaxYear:      2030,
    OnChange: func(t time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Year = t.Year()
    },
})
```

## Display Modes

| Constant           | Format      | Description                      |
| ------------------ | ----------- | -------------------------------- |
| RollerDayMonthYear | DD MMM YYYY | Day, month, year drums (default) |
| RollerMonthDayYear | MMM DD YYYY | Month, day, year drums           |
| RollerMonthYear    | MMM YYYY    | Month and year only              |
| RollerYearOnly     | YYYY        | Single year drum                 |

## Key Properties

| Property     | Type                        | Description                                      |
| ------------ | --------------------------- | ------------------------------------------------ |
| SelectedDate | time.Time                   | Date shown; app-owned (zero = today)             |
| DisplayMode  | DatePickerRollerDisplayMode | Drum layout mode                                 |
| VisibleItems | int                         | Rows per drum (default 3; even is raised by one) |
| ItemHeight   | float32                     | Row height in pixels                             |
| LongMonths   | bool                        | "January" vs "Jan"                               |
| MinYear      | int                         | Earliest year (default 1900)                     |
| MaxYear      | int                         | Latest year (default 2100)                       |
| WrapYear     | bool                        | Year drum wraps at its bounds                    |
| Focusable    | bool                        | Take focus, so the keys work (off by default)    |
| WidthDay     | float32                     | Day drum width (default 40)                      |
| WidthMonth   | float32                     | Month drum width (64, or 100 with LongMonths)    |
| WidthYear    | float32                     | Year drum width (default 52)                     |
| RowSpacing   | Spacing                     | Gap between the rows of a drum                   |
| MinWidth     | float32                     | Minimum width                                    |
| MaxWidth     | float32                     | Maximum width                                    |

## Appearance

| Property         | Type      | Description                |
| ---------------- | --------- | -------------------------- |
| Color            | Color     | Background color           |
| ColorBorderFocus | Color     | Border color while focused |
| ColorBorder      | Color     | Border color               |
| SizeBorder       | Border    | Border width               |
| Radius           | Radius    | Corner radius              |
| Padding          | Padding   | Inner padding              |
| TextStyle        | TextStyle | Text styling               |

## Events

| Callback | Signature                 | Fired when                                                                                       |
| -------- | ------------------------- | ------------------------------------------------------------------------------------------------ |
| OnChange | func(time.Time, EventCtx) | The user rolls a drum, clicks a row, scrolls or presses a key; ctx has no Layout and a nil Event |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

## Keyboard

The roller needs `Focusable` and an `ID`. A click on it takes focus.

- **Up/Down** -- change the day (the month in `RollerMonthYear`, the year in
  `RollerYearOnly`)
- **Shift+Up/Down** -- change the year
- **Alt+Up/Down** -- change the month

A click on a row that is not the middle one moves the drum by that many rows.
The wheel over a drum moves it one row. The roller keeps no date: `OnChange`
reports the new one, and the app passes it back as `SelectedDate`. A move that
would leave `MinYear` to `MaxYear` does not call `OnChange`.

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
