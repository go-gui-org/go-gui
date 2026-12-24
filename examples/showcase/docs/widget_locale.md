Global locale system controlling number formatting, date formatting, currency
symbols, UI strings (OK, Cancel, and more), weekday/month names, text direction,
and app-level translations. Ten locales are registered by default. You can add
custom locales via `LocaleRegister` or load them from JSON bundles.

An app has one locale. Every window uses it.

## Set Locale

```go
// Set directly
gui.SetLocale(gui.LocaleDeDE)

// Set by ID; an ID that is not registered is an error
err := gui.SetLocaleID("de-DE")

// Auto-detect from OS
gui.LocaleAutoDetect()
```

A change redraws every open window. You can call these from any goroutine.

## Register Custom Locale

```go
gui.LocaleRegister(gui.Locale{
    ID:      "nl-NL",
    TextDir: gui.TextDirLTR,
    Number: gui.NumberFormat{
        DecimalSep: ',',
        GroupSep:   '.',
        GroupSizes: [2]int{3},
        MinusSign:  '-',
        PlusSign:   '+',
    },
    Date: gui.DateFormat{
        ShortDate:      "D-M-YYYY",
        LongDate:       "D MMMM YYYY",
        MonthYear:      "MMMM YYYY",
        FirstDayOfWeek: time.Monday,
    },
    StrOK:     "OK",
    StrCancel: "Annuleren",
    StrYes:    "Ja",
    StrNo:     "Nee",
})
```

A label, month or weekday name, date pattern or number setting you leave out is
English. The ID and the currency stay as you give them: with no `Currency`, an
amount shows as a whole number with no symbol, so set it if you show amounts.
`FirstDayOfWeek` is Sunday and `Use24H` is false when you leave them out.

## Load from JSON

```go
locale, err := gui.LocaleLoad("locales/nl-NL.json")
if err == nil {
    gui.LocaleRegister(locale)
}
```

## App Translations

Built-in strings come from the locale. An app's own strings do not: put them in
a `translations` block in the locale file and look each one up with `T`.

```json
"translations": {
  "Hello": "Hallo",
  "Cart": "Warenkorb"
}
```

```go
label := gui.CurrentLocale().T("Cart")
```

`T` returns the key itself when the locale has no entry. Use the English text as
the key, and an en-US app needs no block at all.

To add texts in code, use `WithTranslations`. It returns a new locale with the
texts added to those it already has. `T` looks up a key in any locale, also one
that is not active.

```go
de := gui.LocaleDeDE.WithTranslations(map[string]string{"Cart": "Warenkorb"})
gui.SetLocale(de)
label := de.T("Cart") // "Warenkorb"
```

## Built-in Locales

| ID    | Language             | Text Dir |
| ----- | -------------------- | -------- |
| en-US | English (US)         | LTR      |
| de-DE | German               | LTR      |
| fr-FR | French               | LTR      |
| es-ES | Spanish              | LTR      |
| pt-BR | Portuguese (Brazil)  | LTR      |
| ja-JP | Japanese             | LTR      |
| zh-CN | Chinese (Simplified) | LTR      |
| ko-KR | Korean               | LTR      |
| ar-SA | Arabic               | RTL      |
| he-IL | Hebrew               | RTL      |
| sk-SK | Slovak               | LTR      |

## Locale Struct

| Field         | Type           | Description                              |
| ------------- | -------------- | ---------------------------------------- |
| ID            | string         | Locale identifier (for example, "en-US") |
| TextDir       | TextDirection  | TextDirLTR or TextDirRTL                 |
| Number        | NumberFormat   | Number formatting rules                  |
| Date          | DateFormat     | Date formatting rules                    |
| Currency      | CurrencyFormat | Currency formatting rules                |
| WeekdaysShort | [7]string      | Sun..Sat short names                     |
| WeekdaysFull  | [7]string      | Sun..Sat full names                      |
| MonthsShort   | [12]string     | Jan..Dec short names                     |
| MonthsFull    | [12]string     | Jan..Dec full names                      |

## NumberFormat

| Field      | Type   | Description                                                                     |
| ---------- | ------ | ------------------------------------------------------------------------------- |
| DecimalSep | rune   | Decimal separator (default '.')                                                 |
| GroupSep   | rune   | Thousands separator (default ',')                                               |
| GroupSizes | [2]int | Digits in the rightmost group and in the others (default {3}; {3, 2} is Indian) |
| MinusSign  | rune   | Minus sign (default '-')                                                        |
| PlusSign   | rune   | Plus sign (default '+')                                                         |

## DateFormat

| Field          | Type         | Description                                  |
| -------------- | ------------ | -------------------------------------------- |
| ShortDate      | string       | Short date pattern (for example, "M/D/YYYY") |
| LongDate       | string       | Long date pattern                            |
| MonthYear      | string       | Month-year pattern                           |
| FirstDayOfWeek | time.Weekday | First column of a calendar (0 is Sunday)     |
| Use24H         | bool         | Use 24-hour time format                      |

## CurrencyFormat

| Field    | Type                 | Description                        |
| -------- | -------------------- | ---------------------------------- |
| Symbol   | string               | Currency symbol (for example, "$") |
| Code     | string               | ISO code (for example, "USD")      |
| Position | NumericAffixPosition | AffixPrefix or AffixSuffix         |
| Spacing  | bool                 | Space between symbol and number    |
| Decimals | int                  | Decimal places (default 2)         |

## UI Strings

| Field              | Default                          | Description                            |
| ------------------ | -------------------------------- | -------------------------------------- |
| StrOK              | "OK"                             | OK button label                        |
| StrCancel          | "Cancel"                         | Cancel button label                    |
| StrYes             | "Yes"                            | Yes button label                       |
| StrNo              | "No"                             | No button label                        |
| StrSave            | "Save"                           | Save action                            |
| StrDelete          | "Delete"                         | Delete action, data grid row delete    |
| StrSearch          | "Search"                         | Search action                          |
| StrFileName        | "File name"                      | File browser name field                |
| StrFolder          | "Folder"                         | File browser trail label               |
| StrFilterOrPath    | "Filter or path…"                | File browser filter box                |
| StrHome            | "Home"                           | File browser Home place                |
| StrSortName        | "Name"                           | File browser sort                      |
| StrSortDate        | "Date"                           | File browser sort                      |
| StrSortSize        | "Size"                           | File browser sort                      |
| StrSortAscending   | "Ascending"                      | Sort direction label                   |
| StrSortDescending  | "Descending"                     | Sort direction label                   |
| StrShowHidden      | "Hidden"                         | Show dotfiles toggle                   |
| StrAllFiles        | "All files"                      | Ignore extension filter                |
| StrRefresh         | "Refresh"                        | Read the folder again                  |
| StrNoFolders       | "No folders"                     | Folder mode, files only                |
| StrEmptyFolder     | "Empty folder"                   | Empty list line                        |
| StrNoMatches       | "No matches"                     | Filter matched nothing                 |
| StrNoMatchingFiles | "No matching files"              | Extension filter hid all               |
| StrReplaceFile     | "%s already exists. Replace it?" | Overwrite question (format)            |
| StrBadFileName     | "Enter a file name, not a path." | Bad save name                          |
| StrNotAFolder      | "Not a folder: %s"               | Bad path (format)                      |
| StrCut             | "Cut"                            | Text field menu                        |
| StrCopy            | "Copy"                           | Text field menu                        |
| StrPaste           | "Paste"                          | Text field menu                        |
| StrSelectAll       | "Select All"                     | Text field menu                        |
| StrOpenLink        | "Open Link"                      | Link menu                              |
| StrCopyLink        | "Copy Link"                      | Link menu                              |
| StrLoading         | "Loading..."                     | Data grid, skeleton                    |
| StrLoadingDiagram  | "Loading diagram..."             | Markdown diagram                       |
| StrDatesSelected   | "Dates selected: %s"             | Date field with several dates (format) |
| StrTypeCommand     | "Type a command..."              | Command palette placeholder            |
| StrRetry           | "Retry"                          | Data grid, after a load error          |
| StrCount           | "count"                          | Group total with no label              |
| StrSum             | "sum"                            | Group total with no label              |
| StrAvg             | "avg"                            | Group total with no label              |
| StrMin             | "min"                            | Group total with no label              |
| StrMax             | "max"                            | Group total with no label              |

### System Menus and Dialogs

These are the texts in the macOS menu bar and on the buttons of the system's
dialogs. The menu bar follows `SetLocale`.

| Field              | Default              | Description                            |
| ------------------ | -------------------- | -------------------------------------- |
| StrAboutApp        | "About %s"           | macOS app menu; `%s` is the app's name |
| StrQuitApp         | "Quit %s"            | macOS app menu; `%s` is the app's name |
| StrMenuEdit        | "Edit"               | macOS menu title                       |
| StrMenuWindow      | "Window"             | macOS menu title                       |
| StrMenuHelp        | "Help"               | Finds the app's Help menu (see below)  |
| StrClose           | "Close"              | macOS Window menu, tab and toast close |
| StrMinimize        | "Minimize"           | macOS Window menu                      |
| StrZoom            | "Zoom"               | macOS Window menu                      |
| StrBringAllToFront | "Bring All to Front" | macOS Window menu                      |
| StrDontSave        | "Don't Save"         | Save dialog, macOS and Linux           |
| StrFiles           | "Files"              | File type filter, Linux and Windows    |

The Edit menu also uses `StrCut`, `StrCopy`, `StrPaste` and `StrSelectAll`, and
the dialogs use `StrOK`, `StrCancel`, `StrYes`, `StrNo` and `StrSave`. Windows
writes the buttons of its message boxes in its own language.

The menus you pass to `App.SetNativeMenubar` keep the texts you gave them. After
a change of locale, call it again with the new ones. Give your Help menu the
title "Help" or the text of `StrMenuHelp`: the Window menu then goes before it.

macOS adds entries of its own to the Edit and Window menus, such as Start
Dictation, and it names Undo and Redo. go-gui does not translate those. macOS
shows them in the user's language if the app's `Info.plist` lists that language
under `CFBundleLocalizations`, and in English if the app lists none. `buildapp`
writes that list from the `languages` key of `appinfo.toml`, or from
`-languages`. macOS picks the language when the app starts, so these entries do
not follow `SetLocale`.

### Names for Screen Readers

A widget tells a screen reader one of these names when the app sets no
`A11YLabel`.

| Field                  | Default                    |
| ---------------------- | -------------------------- |
| StrDatePicker          | "Date Picker"              |
| StrDateRoller          | "Date Roller"              |
| StrDateInput           | "Date Input"               |
| StrColorPicker         | "Color Picker"             |
| StrColorPlane          | "Saturation and lightness" |
| StrColorWheel          | "Hue and saturation wheel" |
| StrHexColor            | "Hex color"                |
| StrThemePicker         | "Theme Picker"             |
| StrSelectAllRows       | "Select all rows"          |
| StrSelectRow           | "Select row"               |
| StrMoreTabs            | "More tabs"                |
| StrStatus              | "status"                   |
| StrHorizontalScrollbar | "Horizontal scrollbar"     |
| StrVerticalScrollbar   | "Vertical scrollbar"       |
| StrPrevMonth           | "Previous month"           |
| StrNextMonth           | "Next month"               |
| StrPrevPage            | "Previous page"            |
| StrNextPage            | "Next page"                |
| StrIncrease            | "Increase"                 |
| StrDecrease            | "Decrease"                 |
| StrMoreItems           | "More items"               |
| StrMoveColumnLeft      | "Move column left"         |
| StrMoveColumnRight     | "Move column right"        |
| StrPinColumnLeft       | "Pin column left"          |
| StrPinColumnRight      | "Pin column right"         |
| StrUnpinColumn         | "Unpin column"             |
| StrCollapse            | "Collapse"                 |
| StrExpand              | "Expand"                   |
| StrFirstPane           | "First pane"               |
| StrSecondPane          | "Second pane"              |

Built-in buttons that show only a glyph take these names too. A custom
`OverflowPanel.Trigger` gets no name. A screen reader has only the content of
the trigger, so put words in it, not a glyph alone. A name says what a press
does. Left and right are directions on screen, so they swap under right-to-left
text. `StrFirstPane` and `StrSecondPane` describe which pane a splitter's
collapse button acts on. The calendar button of an `InputDate` is named
`StrDatePicker`, and `StrClose` and `StrDelete` (above) also name buttons.

A `ThinkingOrb` is named by its design: `StrWorking`, `StrSearching`,
`StrSolving`, `StrListening`, `StrConnecting`, `StrWeaving`, `StrComposing`,
`StrThinking` and `StrShaping`.

## Format Numbers, Currency and Dates

A `Locale` formats values for a `Text`, a table cell or a label. Take the app's
locale with `CurrentLocale`; a view can do that every frame.

```go
loc := gui.CurrentLocale()
total := loc.FormatCurrency(1234.5)
day := loc.FormatDate(time.Now(), loc.Date.ShortDate)
```

| Call                              | en-US            | de-DE            |
| --------------------------------- | ---------------- | ---------------- |
| `FormatInt(1234567)`              | `1,234,567`      | `1.234.567`      |
| `FormatNumber(1234567.891, 2, 2)` | `1,234,567.89`   | `1.234.567,89`   |
| `FormatNumber(1234.5, 0, 4)`      | `1,234.5`        | `1.234,5`        |
| `FormatNumber(-0.001, 2, 2)`      | `0.00`           | `0,00`           |
| `FormatCurrency(-1234.5)`         | `-$1,234.50`     | `-1.234,50 €`    |
| `FormatDate(day, "D MMMM YYYY")`  | `5 October 2026` | `5 Oktober 2026` |

`FormatNumber(v, minDecimals, maxDecimals)` rounds to `maxDecimals` and drops
trailing zeros down to `minDecimals`. Use the same number twice for a fixed
count. If `minDecimals` is the larger one, it counts for both. Both are limited
to 0-20.

Currency uses `Currency.Decimals`, `Symbol`, `Position` and `Spacing`. NaN and
±Inf come back as `NaN`, `+Inf` and `-Inf`.

The methods work on any locale, also one that is not the app's. An app in
English can write a German invoice:

```go
gui.LocaleDeDE.FormatCurrency(1234.5) // 1.234,50 €
```

## What Changes

- Date picker day/month names and first day of the week
- The format of the dates in an `InputDate`
- Numeric input separators, digit grouping and signs
- The dates, counts and totals of a data grid
- Every text a widget shows, such as the buttons of a dialog and the text field
  menu, and the default names for screen readers
- The menus go-gui adds to the macOS menu bar, and the buttons of system dialogs
  (not on Windows)
- RTL text direction (ar-SA, he-IL)

`FirstDayOfWeek` on a calendar, `DateFormat` on an `InputDate` and `Number` on a
`NumericInput` fix one widget's format. The currency symbol of a `NumericInput`
does not follow the locale.

## API

| Function                    | Description                              |
| --------------------------- | ---------------------------------------- |
| SetLocale(l)                | Set the app's locale, redraw all windows |
| CurrentLocale()             | Get the app's locale (a copy, cheap)     |
| SetLocaleID(id)             | Set the app's locale by ID               |
| LocaleAutoDetect()          | Detect OS locale, set best match         |
| LocaleRegister(l)           | Add locale to registry                   |
| LocaleGet(id)               | Look up locale by ID                     |
| LocaleRegisteredNames()     | List all registered locale IDs           |
| LocaleLoad(path)            | Load locale from JSON file               |
| LocaleParse(json)           | Parse locale from JSON string            |
| l.FormatDate(t, pattern)    | Format date with l's month names         |
| l.FormatNumber(v, min, max) | Format number with min to max decimals   |
| l.FormatInt(v)              | Format whole number with l's grouping    |
| l.FormatCurrency(v)         | Format amount in l's currency            |
| l.T(key)                    | Look up an app text in l                 |
| l.WithTranslations(m)       | Copy of l with the app's texts added     |
