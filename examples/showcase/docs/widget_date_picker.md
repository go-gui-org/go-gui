Calendar-style date selection with month/year navigation. Supports single and
multi-select, weekday/month/year filtering, and locale-aware weekday headers.

## Usage

```go
gui.DatePicker(gui.DatePickerCfg{
    ID:    "dp",
    Dates: app.SelectedDates,
    OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).SelectedDates = dates
    },
})
```

## Selection

The picker does not store the selection. `OnSelect` runs with the new list of
days on a click, and on Enter or Space for the focused day. Keep the list and
pass it back as `Dates`. A single-select picker reports one day; with
`SelectMultiple` a click toggles the day. The reported slice can share its
backing array with `Dates`, so copy it before you keep it. The calendar first
shows the month of `Dates[0]`, else the current month.

## Multiple Selection

```go
gui.DatePicker(gui.DatePickerCfg{
    ID:             "dp-multi",
    Dates:          app.SelectedDates,
    SelectMultiple: true,
    OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).SelectedDates = dates
    },
})
```

## Weekday Filtering

```go
gui.DatePicker(gui.DatePickerCfg{
    ID: "dp-weekdays",
    AllowedWeekdays: []gui.DatePickerWeekdays{
        gui.DatePickerMonday, gui.DatePickerWednesday, gui.DatePickerFriday,
    },
    OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).SelectedDates = dates
    },
})
```

## Key Properties

| Property           | Type                 | Description                                        |
| ------------------ | -------------------- | -------------------------------------------------- |
| Dates              | []time.Time          | Selected days; app-owned, only the day counts      |
| SelectMultiple     | bool                 | Allow multiple date selection                      |
| FirstDayOfWeek     | Opt[time.Weekday]    | First column of the calendar (unset: the locale's) |
| ShowAdjacentMonths | bool                 | Show prev/next month days                          |
| HideTodayIndicator | bool                 | Hide today border highlight                        |
| WeekdaysLen        | DatePickerWeekdayLen | Header label length                                |
| Disabled           | bool                 | Disable interaction                                |
| Invisible          | bool                 | Takes no space and draws nothing                   |

## Filtering

| Property        | Type                 | Description                                            |
| --------------- | -------------------- | ------------------------------------------------------ |
| AllowedWeekdays | []DatePickerWeekdays | Restrict to specific days                              |
| AllowedMonths   | []DatePickerMonths   | Restrict to specific months                            |
| AllowedYears    | []int                | Restrict to specific years                             |
| AllowedDates    | []time.Time          | Restrict to specific dates                             |
| MinDate         | time.Time            | First day that can be picked; zero is open (inclusive) |
| MaxDate         | time.Time            | Last day that can be picked; zero is open (inclusive)  |
| DateDisabled    | func(time.Time) bool | Disables each day it returns true for                  |

A day is disabled when any rule disables it. The prev/next arrows, the
month/year roller and the arrow keys stop at `MinDate` and `MaxDate`.

## Appearance

| Property     | Type                                                   | Description                                                                                     |
| ------------ | ------------------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| Padding      | Padding                                                | Inner padding                                                                                   |
| SizeBorder   | Border                                                 | Border width                                                                                    |
| CellSpacing  | Spacing                                                | Gap between day cells                                                                           |
| Radius       | Radius                                                 | Day cell corner radius                                                                          |
| RadiusBorder | Radius                                                 | Calendar frame corner radius                                                                    |
| Color        | Color                                                  | Background color (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors       | ColorSet                                               | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                |
| ColorSelect  | Color                                                  | Selected date highlight                                                                         |
| TextStyle    | TextStyle                                              | Text styling                                                                                    |
| DayStyle     | func(time.Time, DatePickerDayState) DatePickerDayStyle | Per-day Fill, Text and Border colors; unset keeps the default                                   |

Unselected weekend days draw in the theme's weekend text color; a selected
weekend day keeps the text-on-select color. `DayStyle` gets each day's state
(`Today`, `Selected`, `Weekend`, `Disabled`) and returns the colors to use. Days
of the adjacent months are not passed, nor is a day the zone skipped whole. A
disabled day's text still dims, and the focus ring still wins over `Border`. The
focus ring shows for keyboard use only.

## Events

| Callback | Signature                   | Fired when       |
| -------- | --------------------------- | ---------------- |
| OnSelect | func([]time.Time, EventCtx) | Date(s) selected |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

## Weekday Label Lengths

| Constant           | Example |
| ------------------ | ------- |
| WeekdayOneLetter   | S       |
| WeekdayThreeLetter | Sun     |
| WeekdayFull        | Sunday  |

## Keyboard

The picker needs focus (it takes it on a click, unless `FocusDisabled`).

- **Left/Right** move the focused day by one, **Up/Down** by a week, and
  **Home/End** to the first and last day of the month. The view month follows,
  and the keys stop at `MinDate` and `MaxDate`.
- **Enter/Space** select the focused day, unless it is disabled.
- The prev/next arrows in the header move the month. Click the month/year header
  to toggle the roller picker.
- In roller mode: **Up/Down** = month, **Shift+Up/Down** = year

## API

`w.DatePickerReset(id)` clears picker state.

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
