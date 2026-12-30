Text input with calendar popup for date entry. Combines a text field with an
inline date picker dropdown. The date shows in the current locale's format
unless `DateFormat` sets one for the field.

## Usage

```go
gui.InputDate(gui.InputDateCfg{
    ID:          "id",
    Date:        app.Date,
    Sizing:      gui.FillFit,
    Placeholder: "Select date...",
    OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
        if len(dates) > 0 {
            gui.State[App](ctx.Window).Date = dates[0]
        }
    },
})
```

## Value

The field is controlled. `Dates` holds the selection and wins over the single
`Date`, which applies only while `Dates` is empty. `OnSelect` reports every pick
and typed commit — store its slice and pass it back. Changing `Date` or `Dates`
from the app replaces the field text, and clearing them clears the field too.
With `SelectMultiple` and several dates selected, the field shows a localized
count ("3 dates selected") instead of date text, and the calendar icon is the
way in.

## Keyboard

The field is one tab stop: Tab goes to the text field and skips the calendar
icon. A field showing more than one date has no text field, so there Tab stops
on the icon.

| Key            | Where                | Action                               |
| -------------- | -------------------- | ------------------------------------ |
| Down, Alt+Down | Text field           | Open the calendar, go to its days    |
| Enter, Space   | Icon (several dates) | Open the calendar, go to its days    |
| Arrows         | Calendar days        | Move by one day or one week          |
| Home, End      | Calendar days        | Go to the first or last day of month |
| Enter, Space   | Calendar days        | Pick the day and close               |
| Escape         | Open calendar        | Close (roller first if open)         |
| Escape         | Text field           | Drop a date typed but not committed  |
| Enter          | Text field           | Commit the typed date                |

The calendar opens on the month of the field's date, with the cursor on that
day. A date typed but not yet committed counts. An empty field opens on today.
After a keyboard pick or Escape, focus returns to the text field (to the
calendar button when several dates are shown; cleared for a FocusDisabled
field).

## Date Format

`DateFormat` sets the format for one field. It controls the text the field
shows, the input mask, the placeholder hint, and the parse of what the user
types. Use the tokens `YYYY`, `MM`, `M`, `DD`, `D` and the separator you want.

```go
gui.InputDate(gui.InputDateCfg{
    ID:         "id-de",
    Date:       app.Date,
    DateFormat: "DD.MM.YYYY", // 24.12.2026
})
```

Leave `DateFormat` empty to use the locale. To change every date field at once,
set the locale instead: `gui.SetLocaleID("de-DE")`.

Month-name tokens (`MMM`, `MMMM`), a 2-digit year (`YY`) and time tokens (`HH`,
`mm`, `ss`) are not permitted. The field accepts digits and separators only and
the parse reads `YYYY`, `MM`, `M`, `DD`, `D`, so anything else could be shown
but never typed back.

## With Filtering

```go
gui.InputDate(gui.InputDateCfg{
    ID:   "id-weekday",
    Date: app.Date,
    AllowedWeekdays: []gui.DatePickerWeekdays{
        gui.DatePickerMonday, gui.DatePickerTuesday,
        gui.DatePickerWednesday, gui.DatePickerThursday,
        gui.DatePickerFriday,
    },
    OnSelect: func(dates []time.Time, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Date = dates[0]
    },
})
```

## Key Properties

| Property           | Type                 | Description                                                                  |
| ------------------ | -------------------- | ---------------------------------------------------------------------------- |
| Label              | string               | Field label above the field; fills A11YLabel when unset                      |
| Date               | time.Time            | Selected date (single; used while Dates is empty)                            |
| Dates              | []time.Time          | Selected dates; wins over Date                                               |
| Placeholder        | string               | Hint text shown when empty                                                   |
| DateFormat         | string               | Date format for this field                                                   |
| SelectMultiple     | bool                 | Allow multiple date selection                                                |
| FirstDayOfWeek     | Opt[time.Weekday]    | First column of the calendar (unset: the locale's)                           |
| ShowAdjacentMonths | bool                 | Show prev/next month days                                                    |
| HideTodayIndicator | bool                 | Hide today border highlight                                                  |
| WeekdaysLen        | DatePickerWeekdayLen | Weekday header label length                                                  |
| ReadOnly           | bool                 | Focusable and selectable, but typing is blocked and the calendar never opens |
| FocusDisabled      | bool                 | Opt out of the default-on focus                                              |
| NoMinWidthFloor    | bool                 | Drop the theme's field minimum width (for narrow boxes such as grid editors) |
| Disabled           | bool                 | Disable interaction                                                          |
| Invisible          | bool                 | Hide without removing from layout                                            |
| Sizing             | Sizing               | Combined axis sizing mode                                                    |
| Width              | float32              | Fixed width                                                                  |
| Height             | float32              | Fixed height                                                                 |
| MinWidth           | float32              | Minimum width                                                                |
| MaxWidth           | float32              | Maximum width                                                                |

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
month/year roller and the arrow keys stop at `MinDate` and `MaxDate`. Typed text
that names a disabled day is refused.

## Appearance

| Property          | Type                                                   | Description                                                                                     |
| ----------------- | ------------------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| Padding           | Padding                                                | Inner padding                                                                                   |
| SizeBorder        | Border                                                 | Border width                                                                                    |
| Shadow            | *BoxShadow                                             | Box shadow of the field; nil draws none. The focus glow is drawn over it                        |
| CellSpacing       | Spacing                                                | Gap between calendar day cells                                                                  |
| Radius            | Radius                                                 | Corner radius                                                                                   |
| RadiusBorder      | Radius                                                 | Outer border radius                                                                             |
| Color             | Color                                                  | Background color (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors            | ColorSet                                               | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                |
| ColorSelect       | Color                                                  | Selected date highlight                                                                         |
| ColorTextOnSelect | Color                                                  | Text color over the selected day's fill (unset: the theme's)                                    |
| TextStyle         | TextStyle                                              | Text styling                                                                                    |
| PlaceholderStyle  | TextStyle                                              | Unset: TextStyle's font, size and spacing; color below the table                                |
| DayStyle          | func(time.Time, DatePickerDayState) DatePickerDayStyle | Per-day calendar colors, as on DatePicker                                                       |

An unset `PlaceholderStyle` keeps a text color of your own at the theme's
placeholder alpha. The theme's text color, or none, takes the theme's
placeholder color. A gradient or stroke on `TextStyle` is not carried over.

## Events

| Callback  | Signature                   | Fired when                                               |
| --------- | --------------------------- | -------------------------------------------------------- |
| OnSelect  | func([]time.Time, EventCtx) | Date(s) selected                                         |
| OnEnter   | func(EventCtx)              | Enter in the text field, after a typed date is committed |
| OnKeyDown | func(EventCtx)              | A key the text field does not use is pressed             |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
