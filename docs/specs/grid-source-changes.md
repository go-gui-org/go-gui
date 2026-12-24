# Data grid: rows that belong together

Issue #1604. Status: **implemented**.

## Problem

A grid with a `DataSource` could show rows that did not belong together:

- **A new source was not noticed.** With the same grid `ID`, the grid kept the
  rows, the page, the total and the capabilities of the old source, and asked
  the new one only from its next page on. The guide said to change the `ID` as
  well, which also reset the column widths and the scroll position.
- **A failed page moved the page bar.** By position, the rows of the page before
  stayed on the screen, but the bar showed the numbers of the page that failed,
  and ▶ counted on from there.
- **A source that paged neither way still got requests.** The grid sent it
  requests by position, while the page bar counted as if it paged by cursor.
- **Two capability fields were never read:** `SupportsNumberedPages` and
  `SupportsBatchDelete`.

## Decision

**The grid notices a new source itself.** It keeps the source its rows came from
and compares it with `cfg.DataSource` on each frame. Another source starts the
grid over (`dataGridSourceForget`): it asks the new source what it can do and
loads its first page. The rows of the old source go at once, so they never stay
beside an error of the new one. The changes the user has not saved go too,
because a Save would send them to the new source, and the grid clears the
selection through `OnSelectionChange`, because its row IDs belong to the old
source. The grid's own anchor for a Shift-click goes too (#1606). A save still
running ends in the old source, and its result finds no save state.

Go cannot compare some values, such as a struct that holds a map or a function,
and panics when asked to. `dataGridSameSource` catches that and treats such a
source as unchanged, as before. The docs say to keep a source as a pointer. The
guide's own example sources are structs with functions, so the guide says this
in the place where it tells the app to keep its source in its state.

**The page bar shows the rows on the screen.** A grid that pages by position
keeps `shownStart`, the position of its rows, next to `OffsetStart`, the
position of the page asked for. The bar, ◀ and ▶ count from `shownStart`, and
`Retry` loads the page that failed. Grids that page by cursor work this way
since #1578. While a page loads, the bar also keeps the numbers of the rows on
the screen.

**A source says how it pages.** A source that sets neither
`SupportsOffsetPagination` nor `SupportsCursorPagination` gets no request: the
grid shows `Error`, and `LoadError` names the two fields. A source without pages
can set `SupportsOffsetPagination` and return all its rows for each request. A
page with more rows than asked for counts as all rows, so ▶ is greyed out also
without a total. So does a page with as many rows as its total. Such rows count
from the first row, whatever position the grid asked for, so the bar and Jump
name the right rows (#1607).

**The two unread fields are removed.** Numbered pages is what
`SupportsOffsetPagination` says, and since #1578 every Save is one batch. The
release with #1578 already breaks the data source API, so apps change that code
anyway.

The names with offset stay: `SupportsOffsetPagination`, `GridOffsetPageReq`,
`GridPaginationOffset`. Offset is the word of SQL, and a rename would break
every source. The guides say "by position", and say once that it is the offset
kind.

## Rejected approaches

- **A function `ReloadSource(w, gridID)` that the app calls after a swap.** It
  adds exported API, and an app that forgets it sees the old rows, as before.
  (#1672 added a function of that name for another case: the same source, whose
  data has changed.)
- **A setting `SourceKey` that the app changes with the source.** Same problem,
  and one more field on `DataGridCfg`.
- **Keeping "change the grid's `ID`".** The ticket calls that the bug, and a new
  `ID` throws away the user's column widths and scroll position.
- **An empty page with `Error` after a failed page.** It throws away rows the
  user can still read, and grids that page by cursor keep them.
- **Requests by position for a source that pages neither way, with the right bar
  text.** The mistake would stay hidden.
- **"Neither way" as a source without pages, asked once for all rows.** Sources
  read the request as the guide does, `req.Page.(datagrid.GridOffsetPageReq)`.
  An empty request would crash them, and a request for the first page would cut
  off the other rows without a sign.
- **Giving the two unread fields a meaning.** Nothing asks for one.
