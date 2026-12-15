# One search that ignores case

Issue #1542. Status: **implemented**.

## Problem

Text that the user searches was compared in three ways. The data grid's filters,
`Combobox` and `CommandPalette` lowered only A–Z, so `Äpfel` was not found by
`äp`, nor `МОСКВА` by `москва`. `Combobox` and `CommandPalette` also compared
bytes, not letters, so a search could find a word that does not have the letter.
Only the in-window file browser did it right, with a copy of each name that has
a letter outside A–Z.

## Decision

`gui/internal/textfold` is the one place that compares text without case. The
grid, the file browser, `Combobox` and `CommandPalette` use it, and so does the
next widget with a search.

- The query is folded once. Each text is then compared as it is, letter by
  letter, with no copy: a filter runs on every row for every key typed.
- All case variants of a letter are the same letter. The two small Greek sigmas
  (`σ`, `ς`) count as one, and so do the Turkish `İ`, `I`, `ı` and `i`.
  `strings.ToLower` keeps some of these apart.
- `gui.ASCIILower` is gone. It had no other use, and it invites the same bug.
- An SQL data source sends the query in lower case and compares it with
  `lower(column)`. What that does to a letter outside A–Z is up to the database.
  SQLite's own `lower` leaves it alone, and go-gui cannot change that.

## Rejected Approaches

- **`strings.ToLower` at each place.** One copy for each cell with such a
  letter, on every key typed, and the separate versions stay.
- **A public function such as `gui.ContainsFold`.** No app asked for it. It can
  come later without breaking anything.
- **`ap` also finds `Äpfel`.** To ignore accents is another feature, and wrong
  in some languages: in Swedish, `ö` is a letter of its own and not a kind of
  `o`.
