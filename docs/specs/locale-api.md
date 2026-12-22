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

## System menus and dialogs

Issue #1567. macOS has no ready-made titles for the standard menus, and each app
brings its own, so go-gui writes About, Quit, Edit and Window. Their texts and
the dialog buttons are `Str…` fields too.

- `SetLocale` changes the titles of the installed menu bar in place. Building it
  again would also replace the app's own menus and the list of open windows.
  Leaving it to the app cannot reach the menu bar of an app that sets none. A
  title changed only when its menu opens is too late for `Edit` and `Window`,
  which are always on screen.
- The app's own menus stay as they are. Only the app knows its translations.
- go-gui does not translate what macOS writes: more than 50 entries in the Edit
  and Window menus, such as Writing Tools, and the titles of Undo and Redo. They
  change with the macOS version, and macOS has them in its own languages. It
  picks one when the app starts: the first of the user's languages that the app
  lists under `CFBundleLocalizations` in `Info.plist`, or English if it lists
  none. A later change does not reach them (tried on macOS 27). So the Edit and
  Window menus are in two languages when the app's locale is not the one macOS
  picked.
- NSAlert gives Esc to a button called `Cancel` and Cmd+D to one called
  `Don't Save`, by the English title. The shortcuts are set explicitly, so a
  translated alert keeps them.
- zenity ends with exit code 1 for a third button, as for Cancel, and prints the
  button's label. Any output means the third button. The label is not compared,
  because it is a translation.
- kdialog's message box keeps the system's text on its one button. Older
  versions do not know `--ok-label` and then show no dialog.
- Windows writes the buttons of a message box itself, in its own language.

## Names of icon-only buttons (#1657)

A built-in button that shows only a glyph takes its name from a `Locale` field,
one field for each whole phrase. A missing translation falls back to en-US. The
strings are static, so a name costs no allocation.

- A name says what a press does.
- Left and right follow the screen. Under right-to-left text, the column reorder
  and pin names swap with the arrows. Previous and next do not swap.
- `OverflowPanel` names only its default trigger. A name on a custom `Trigger`
  would hide the text that the app put there.

Rejected:

- **Word fields that code joins** ("Previous" + "month"). Word order and grammar
  differ between languages, and each button would allocate a string each frame.
- **`Button` maps known glyphs to names.** A glyph does not identify an action:
  ▶ is next, expand, move or collapse. A wrong name would not show.
- **An `A11YCfg` for each inner button.** More exported surface, and every app
  would still have to fill it.

## Rejected Approaches

- **The menus that go-gui adds in the language macOS picked**, so that Edit and
  Window are always in one language (#1567). They would then differ from the
  app's own menus, such as File, although go-gui and the app can agree on both.
- **An undo manager of go-gui's own that names Undo and Redo** (#1567). It is
  code for two of more than 50 entries. macOS names them all once the app lists
  its languages.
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
