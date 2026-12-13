# Date Picker Options

> **Framework:** input, selection **Description:** DatePicker with toggleable
> options and filters for weekday, month, and year. Includes theme switching.

![Preview](screenshot.png)

<!-- explorer: tags=input,selection category=input run=go -->

---

## Run

```sh
go run ./examples/date_picker_options/
```

## What it demonstrates

DatePicker with toggleable options and filters for weekday, month, and year.
Includes theme switching.

The options group also sets `MinDate` ("Disable past dates"), `MaxDate` ("Up to
60 days ahead") and a `DateDisabled` predicate ("Block every 13th"). The bounds
are inclusive and stop the arrows, the month/year roller and the arrow keys. A
day is disabled when any rule disables it.

"Mark paydays (1st, 15th)" sets `DayStyle`: it fills those two days with the
theme's subtle accent and leaves every other day alone. A selected payday keeps
the selected fill instead. Unselected weekend days draw in the theme's weekend
color without any option.

See `main.go` for the implementation.
