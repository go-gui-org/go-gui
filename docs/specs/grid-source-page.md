# Data grid: the page of a source grid

Issue #1603. Status: **implemented** (step 1: following the page; step 2: hiding
the page bar).

## Problem

With `Rows`, the app keeps the page number and can show its own page buttons.
With a `DataSource`, it could not:

- ◀ and ▶ did not call `OnPageChange`, so the app did not know the page.
- The grid followed `PageIndex` only when it changed. The app set page 3, the
  user pressed ▶, the app set page 3 again: nothing happened.
- `PageIndex` worked only with `PageSize`; with only `PageLimit` the grid
  ignored it.
- By cursor, the app could open the grid with `Cursor`, but the grid never told
  it the cursor of the page shown.
- Ctrl+Page Up/Down and Alt+Home/End paged `Rows`, not a `DataSource`.

## Decision

**The grid moves its own page and reports each move** (design B). By position it
calls `OnPageChange` with the page it asked for, from 0. By cursor it calls the
new `OnCursorChange` with the cursor it asked for, `""` for the first page. The
app stores the value and gives it back in `PageIndex` or `Cursor`.

One place notices a move, whatever caused it: `dataGridSourceReport` runs at the
end of each frame's resolve and compares the page the grid asked for with the
page the app knows. That is the value the app gave last, or the one the grid
told it last (`knownPage`, `knownCursor`). So ◀ ▶, Jump, the page keys, a
search, another page size and another source all report without a call of their
own, and so does the way back to the app's own `PageIndex`: an app that keeps
`PageIndex` and shows the page elsewhere is told 1 on ▶ and 0 on ◀. The callback
runs from the command queue, after the frame, because resolve runs under the
frame lock. It then asks for a frame, as a queued command builds none of its own
(`FrameFn`); without it, what the app stored showed only after the next event or
the end of the load. The grid's other queued `OnSelectionChange` calls, after
another source and after Jump, go the same way (`dataGridQueueAppCallback`).

**A value the app changes moves the grid; the value it knows, given back, does
not** (`dataGridSourceFollowApp`). It is not a move when the grid shows that
page already, or when the app knows it: the app can store it a frame after the
grid has moved on. By cursor this matters most. A new `Cursor` starts the page
count over, because the grid cannot know what lies before that marker; taking
the cursor it reported for a new one would lose `Page 3/6` after each ▶. Another
source keeps what the app knows, so a cursor of the old source that the app
stores after the swap never reaches the new one.

**`PageIndex` counts in pages of the fetch size** (`PageLimit`, else
`PageSize`), with or without `PageSize`.

**A search, a filter, a sort or another `PaginationKind` goes to the first
page**, also by cursor. Before, by cursor it went back to the app's `Cursor`.
Now that the app stores the reported cursor, its `Cursor` can be any page, and a
search must not land there. By position it already went to the first page.

**The page keys page a source grid** as ◀ and ▶ do. By cursor, Alt+End does
nothing: going to the last page needs that page's cursor, which only the source
can make.

**Step 2: `ShowPager: new(false)` hides the page bar**, so an app with its own
page buttons does not show two sets. It hides the bar of a `Rows` grid too. The
grid still pages, and the rows get the bar's height. An app that hides the bar
shows the paging state itself: `GetSourceStats` already gave it `Loading`,
`LoadError()`, `RowCount` and `HasMore()`.

What was missing was the bar's own steps. **`SourceNextPage(w, gridID)` and
`SourcePrevPage`** do what ▶ and ◀ do, and **`SourceStats.CanNext` and
`CanPrev`** say whether they would move the grid now. They call the grid's code
for ▶ and ◀, which counts from the rows shown, and the grid reports the move as
for any other. An app's own arithmetic on `PageIndex` gets that wrong: a new
page size keeps the first row shown (rows 26-75 with 50 a page), which no
`PageIndex` names; after a page that failed, `PageIndex` is the page asked for,
not the one shown; and two clicks within one frame both move it. The steps also
cover cursors, where the app knows no page after the one shown. ▶ starts right
after the rows shown, as by cursor. After a page size that failed to load, the
rows shown are of the old size: rows 1-10, then 50 a page, gives rows 11-60.

**`RetrySource(w, gridID)`** asks again for a page that failed, as the bar's
`Retry` does. Without an error it does nothing, so it cannot drop rows or
unsaved edits.

When a page starts to load, the grid asks for one more frame. An app's view that
reads `GetSourceStats` before the grid would otherwise show the load only once
the page has arrived. The request goes through the command queue: this frame's
`Update` clears a request made while the view is built.

The steps are not design C of step 1: they set no page beside `PageIndex`. They
press ▶ or ◀, and the grid reports where that took it.

A fetch that fails calls nothing in the app; the app reads `LoadError()`. A
callback for that was a question of its own (when does a retry that fails again
count as new), left to #1619: `OnLoadError` runs once for each failed fetch.

## Rejected approaches

- **The app owns the page, as with `Rows` (design A).** ▶ would only call
  `OnPageChange`, and the grid would always show `PageIndex`. Every path that
  moves the page (search, another source, another page size, Jump) would need
  its own call, and a forgotten one would show as a grid that snaps back to the
  app's old value.
- **Commands such as `SourceGoToPage(w, id, n)` (design C).** Two ways to set
  the page, `PageIndex` and a function, that can disagree within one frame.
- **Offset only, nothing for cursors.** A cursor grid would stay a black box:
  the app could open it at a marker but never learn where the user went.
- **A counted page number for cursors in `OnPageChange`.** The app could read it
  but not set it, since the grid cannot go to page 5 without the cursor of page
  4, so code that sets it would do nothing. The count is also lost in several
  cases (the guide lists them).
- **A standalone pagination widget.** It needs this first: before, there was
  nothing to connect it to.
- **`HidePager bool`** for step 2. Shorter, but a negative flag, and the only
  `Hide*` among the grid's `Show*` fields.
- **A `PagerMode` enum** (shown, hidden, …). Room for modes no one has asked
  for.
- **The grid's own error band with `Retry` while the bar is hidden.** No new
  API, but an app with its own bar would then show its errors in two places.
- **A Cfg counter to retry, such as `RetryToken int`.** It keeps to "the app
  gives values", but as a command it is awkward, and a value that does not
  change does nothing.
- **A general `ReloadSource`.** A reload while there are unsaved edits needs
  rules of its own; a retry has only a failed page to load. _Added later
  (#1672):_ the rules came with #1578, which carries unsaved changes over to
  each page that arrives, by row ID. While a save runs, the grid loads nothing,
  whatever asked for it: a page loaded then could show a value the save takes
  back, and the change would count as saved. After a page that failed, it asks
  for that page: the app was told of it, and after a failed search the old
  position means nothing.
- **`SourceStats.NextCursor` and `PrevCursor`, for an app's own buttons to set
  `Cursor`.** Built first, then dropped for the steps: a second way to do what
  `SourceNextPage` does, and no help by position.
- **`SourceStats.ShownStart`, so that the app can count.** The app still could
  not ask for rows 76-125 with 50 a page: no `PageIndex` names them.
- **A new page size moves the start to a page boundary** (row 176 to 151 with 50
  a page), so that `PageIndex` fits again. It breaks "the page still starts with
  the same row", which the guide promises.
- **▶ steps by the page size from the first row shown.** After a page size that
  failed to load it skips rows (rows 1-10, then 50 a page, gave 51-100), or goes
  back (rows 81-90 of 100 gave 51-100). By cursor the grid already goes on right
  after the rows shown.
