# Data grid: how the user's changes are saved

Issue #1578. Status: **implemented**.

## Problem

The CRUD toolbar lets the user add, change and delete rows of a `DataSource`.
Four things went wrong when the changes were saved:

- The grid called `MutateData` up to three times per Save: for new rows, for
  changed cells and for deleted rows. If a later call failed, the earlier ones
  were already in the database.
- The result had fields the grid never read. A source that reported a problem
  only in `Errors` looked saved.
- The user could edit rows the source could not save, and rows without an ID.
- A failed save threw all changes away. After a page change, the old rows stayed
  on the screen as long as there were unsaved changes.

## Decision

**One call per Save.** `GridMutationRequest` holds everything: `NewRows`,
`Edits`, `EditedRows` and `DeletedIDs`. The source saves all of it or returns an
error, so it can use one transaction.

**The result holds only what the grid cannot know.** That is `Created`, the new
rows with the IDs from the database. After a save the grid loads the page again,
which brings the new total and any value the database changed.

**What the source cannot save cannot be changed.** `dataGridBlocked` answers
this for the buttons, the keys and the double-click. A row without an ID gets
one made by the grid, and that names a place on a page, not a row. So it cannot
be edited or deleted.

**Changes belong to a row's ID, not to a page.** When another page arrives, the
grid puts the changes back on the rows it finds there. The other changed rows
wait in `KeptRows`. Deleted rows stay away on every page, and new rows stay on
top. Save sends the changes of all pages.

**A failed save changes nothing in the grid.** The user corrects the changes and
presses Save again, or drops them with Cancel. One exception: if the source
saved new rows but left them out of `Created`, the grid drops those from the
changes. They are in the database, and the next Save would store them twice.

## Rejected approaches

- **Keep three calls and undo the earlier ones after a failure.** The grid
  cannot undo what a database has stored.
- **Keep `Updated` and `DeletedIDs` in the result.** The grid has no use for
  them. An app that wants them has them in its own `MutateData`.
- **Keep `Errors` without reading it.** A field that does nothing hides
  problems. Marking the refused rows is a feature of its own.
- **Lock the page bar while there are unsaved changes.** The user could not look
  something up on another page.
- **Ask before the page changes.** A question on each page change, also for
  searching and sorting, to protect changes the grid can simply keep.
- **Four functions in `GridOrmDataSource`, one for each kind of change.** They
  cannot share a transaction. One `Save` has the signature of `MutateData`.
