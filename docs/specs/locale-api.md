# One locale per app, as a plain value

Issue #1552. Status: **implemented**.

| Step | What                                                                  | Status |
| ---- | --------------------------------------------------------------------- | ------ |
| 1    | `Locale` is a plain value, one way to read and set it, no blanks      | done   |
| 2    | Formatting as methods on `Locale`; the data grid uses them            | done   |
| 3    | `NumericInput`, `DatePicker` and `InputDate` follow the active locale | done   |

## Problem

The locale code grew one fix at a time. There were two ways to the same state:
the exported variable `ActiveLocale`, and `CurrentLocale` with `SetLocale`.
Package `gui` read the locale through a private call that copied nothing, while
apps and `gui/datagrid` got a full copy, with every translation of the app.
`(*Window).SetLocale` looked like a setting of one window, but changed the
locale of all of them and redrew only one. A `Locale` built by hand showed blank
labels and month names.

## Decision

An app has one locale. `CurrentLocale` reads it, `SetLocale` and `SetLocaleID`
set it, and a change redraws every window.

A `Locale` shares nothing the holder can change. Only two fields were
references: the translations are private now, and `NumberFormat.GroupSizes` is
an array. A copy of the struct is then safe to hand out, and reading allocates
nothing.

- `WithTranslations` **adds** to the texts a locale has. The map cannot be read
  back, so replacing it would lose the texts loaded from a file.
- An unset second group size repeats the first. `[2]int{4}` is `{4, 0}`, and a 0
  read as 3 would group by 4 as `123,456,7890`.
- `SetLocale` and `LocaleRegister` take unset fields from English. Two fields
  stay as given: an empty ID must not claim to be `en-US`, and `$` would be the
  wrong currency for an unset symbol. `FirstDayOfWeek` and `Use24H` have no
  unset value, because 0 and false are real choices.

Formatting is a method of the locale, so a value can be formatted for any
locale, not only for the app's.

- Whole numbers, decimal numbers and amounts go through the same code. A locale
  with the same decimal and group separator drops the grouping in all three.
- `FormatNumber(v, 2, 0)` shows 2 decimals. A maximum below the minimum is a
  mistake, and showing too much is better than cutting digits off.
- A method called on a locale that `SetLocale` never filled uses the English
  month names and number symbols. A blank month or a NUL character is never
  right.
- There is no method for the data grid's texts such as `Rows 1-50/200`. They are
  a label and numbers, and only the grid needs them.
- Every total of the data grid is grouped, so the lowest year of a column reads
  `2,019`. The grid sees only numbers and cannot tell a year from a price.
  Totals are mostly amounts, which are hard to read without grouping. A setting
  per total can be added when someone needs it.

`NumericInput` and the calendars follow the locale, and one field on each
overrides it: `Number` and `FirstDayOfWeek`.

- A language switch must not change a number. The app holds the text, and
  `1,500` from an English field reads as 1.5 in German. The field commits when
  the focus leaves it, so 1500 became 2 with no key typed. The window now
  remembers the format that each field's text was written in, and shows it
  converted until the app gives a new text.
- This cannot cover a text that the field has not shown before the switch. The
  app must write a stored number when it shows the field. The guide says so.
- An unset symbol in `Number` is the English one, as in `FormatNumber`, not the
  locale's. The field then looks the same in every language.
- `NumericInput` had its own number type, grouping and formatting. It uses
  `NumberFormat` and the code of `FormatNumber` now, so a text written with one
  can be read by the other.

`gui`'s labels stay typed `Str…` fields, so a typo is a compile error. The app's
own texts stay keys, read with `T`.

## Widget texts

Issue #1553. Every text a widget shows, or gives a screen reader as a default
name, is a `Str…` field of `Locale`. An app's own text wins.

- A date field with several dates reads `Dates selected: 3`. The number stands
  apart from the noun, because `3 dates selected` needs plural forms: up to six
  in Arabic, three in Slovak. Plural rules for one text are not worth the code.
- The pager of a grid with a data source showed `Cursor` or `Offset`, the way
  the source loads its pages. That means nothing to a user, so it is gone
  instead of translated. `Loading...` and `Error` stand beside the arrows:
  between them they would push one arrow away while a page loads.
- A total with no label is named after the column's title, not its ID.
- A scrollbar gets its name when the tree for the screen reader is built, not in
  the widget. A bar is built every frame, and a name there costs an allocation.
- The titles of the system menus and dialogs are not part of this.

## Rejected Approaches

- **A locale per window and subtree, like the theme**
  (`docs/specs/per-window-theme.md`). Language is normally one choice for the
  whole app. Layout, drawing and events read the text direction too, often
  without knowing their window, so they could read the wrong one. It can still
  be added: `CurrentLocale` could return the locale of the window being built.
  Text for someone else, such as a German invoice in an English app, needs
  formatting on any locale, not a scope.
- **Keeping the API and closing the holes.** It leaves two ways to do most
  things, and needs an exported read that is only safe if nobody writes to it.
- **A locale as a pointer.** Any reader could change it for everyone.
- **Leaving the conversion to the app** when the locale changes. An app that
  forgets it changes the user's numbers, and nothing tells it.
- **The currency symbol of `NumericInput` from the locale.** The symbol belongs
  to the amount, not to the reader: a dollar amount must not turn into euros
  because the user reads German.
