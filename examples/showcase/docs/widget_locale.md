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
        FirstDayOfWeek: 1,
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
a `translations` block in the locale file and look each one up with `LocaleT`.

```json
"translations": {
  "Hello": "Hallo",
  "Cart": "Warenkorb"
}
```

`LocaleT(key)` returns the key itself when the active locale has no entry. Use
the English text as the key, and an en-US app needs no block at all.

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

| Field          | Type   | Description                                  |
| -------------- | ------ | -------------------------------------------- |
| ShortDate      | string | Short date pattern (for example, "M/D/YYYY") |
| LongDate       | string | Long date pattern                            |
| MonthYear      | string | Month-year pattern                           |
| FirstDayOfWeek | uint8  | 0=Sunday, 1=Monday                           |
| Use24H         | bool   | Use 24-hour time format                      |

## CurrencyFormat

| Field    | Type                 | Description                        |
| -------- | -------------------- | ---------------------------------- |
| Symbol   | string               | Currency symbol (for example, "$") |
| Code     | string               | ISO code (for example, "USD")      |
| Position | NumericAffixPosition | AffixPrefix or AffixSuffix         |
| Spacing  | bool                 | Space between symbol and number    |
| Decimals | int                  | Decimal places (default 2)         |

## UI Strings

| Field              | Default                          | Description                 |
| ------------------ | -------------------------------- | --------------------------- |
| StrOK              | "OK"                             | OK button label             |
| StrCancel          | "Cancel"                         | Cancel button label         |
| StrYes             | "Yes"                            | Yes button label            |
| StrNo              | "No"                             | No button label             |
| StrSave            | "Save"                           | Save action                 |
| StrDelete          | "Delete"                         | Delete action               |
| StrSearch          | "Search"                         | Search action               |
| StrFileName        | "File name"                      | File browser name field     |
| StrFolder          | "Folder"                         | File browser trail label    |
| StrFilterOrPath    | "Filter or path…"                | File browser filter box     |
| StrHome            | "Home"                           | File browser Home place     |
| StrSortName        | "Name"                           | File browser sort           |
| StrSortDate        | "Date"                           | File browser sort           |
| StrSortSize        | "Size"                           | File browser sort           |
| StrSortAscending   | "Ascending"                      | Sort direction label        |
| StrSortDescending  | "Descending"                     | Sort direction label        |
| StrShowHidden      | "Hidden"                         | Show dotfiles toggle        |
| StrAllFiles        | "All files"                      | Ignore extension filter     |
| StrRefresh         | "Refresh"                        | Read the folder again       |
| StrNoFolders       | "No folders"                     | Folder mode, files only     |
| StrEmptyFolder     | "Empty folder"                   | Empty list line             |
| StrNoMatches       | "No matches"                     | Filter matched nothing      |
| StrNoMatchingFiles | "No matching files"              | Extension filter hid all    |
| StrReplaceFile     | "%s already exists. Replace it?" | Overwrite question (format) |
| StrBadFileName     | "Enter a file name, not a path." | Bad save name               |
| StrNotAFolder      | "Not a folder: %s"               | Bad path (format)           |

## Format Numbers and Currency

`LocaleFormatNumber(v, decimals)` and `LocaleFormatCurrency(v)` format a value
with the active locale. Use them for text in a `Text`, a table cell or a label.
They read the locale without a copy, so a view can call them every frame.

| Call                                 | en-US          | de-DE          |
| ------------------------------------ | -------------- | -------------- |
| `LocaleFormatNumber(1234567.891, 2)` | `1,234,567.89` | `1.234.567,89` |
| `LocaleFormatNumber(-0.001, 2)`      | `0.00`         | `0,00`         |
| `LocaleFormatCurrency(-1234.5)`      | `-$1,234.50`   | `-1.234,50 €`  |

Currency uses `Currency.Decimals`, `Symbol`, `Position` and `Spacing`. NaN and
±Inf come back as `NaN`, `+Inf` and `-Inf`.

## What Changes

- Date picker day/month names and first-day-of-week
- Numeric input decimal/thousands separators
- Dialog button labels (OK, Cancel, Yes, No)
- RTL text direction (ar-SA, he-IL)
- Currency symbols and placement

## API

| Function                        | Description                              |
| ------------------------------- | ---------------------------------------- |
| SetLocale(l)                    | Set the app's locale, redraw all windows |
| CurrentLocale()                 | Get the app's locale (a copy, cheap)     |
| SetLocaleID(id)                 | Set the app's locale by ID               |
| LocaleAutoDetect()              | Detect OS locale, set best match         |
| LocaleRegister(l)               | Add locale to registry                   |
| LocaleGet(id)                   | Look up locale by ID                     |
| LocaleRegisteredNames()         | List all registered locale IDs           |
| LocaleLoad(path)                | Load locale from JSON file               |
| LocaleParse(json)               | Parse locale from JSON string            |
| LocaleFormatDate(t, format)     | Format date with locale month names      |
| LocaleFormatNumber(v, decimals) | Format number with locale separators     |
| LocaleFormatCurrency(v)         | Format amount with locale currency       |
| LocaleT(key)                    | Look up translation key                  |
| l.T(key)                        | Look up translation key in locale l      |
| l.WithTranslations(m)           | Copy of l with the app's texts added     |
