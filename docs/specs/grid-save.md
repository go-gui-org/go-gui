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
be edited or deleted. A new row is not in the source yet, so the user can drop
it also when the source cannot delete.

The grid knows its own IDs by their exact form: `__src_o_12` for a row without
an ID, `__draft_customers_3` for a new row. An ID of the app that only begins
like one, such as `__src_o_customer`, is a normal ID. An ID of the app in the
exact form cannot be told from the grid's, so the docs of `GridRow` reserve the
two beginnings. Where the grid has the list of its new rows at hand, it asks the
list and not the form.

**Changes belong to a row's ID, not to a page.** When another page arrives, the
grid puts the changes back on the rows it finds there. The other changed rows
wait in `KeptRows`. Deleted rows stay away on every page, and new rows stay on
top. Save sends the changes of all pages.

**Delete takes every selected row, on any page.** The toolbar says `Selected 2`,
and a grid with plain `Rows` deletes both as well. Nothing is final until Save,
and Cancel brings the rows back. New rows that the user dropped are skipped: the
source never had them.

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
- **Delete only the selected rows on the page shown.** The user would have to go
  to each page and press Delete again.
- **Clear the selection when the page changes.** Nobody could select rows on
  several pages any more.
- **Keep a list of the IDs the grid made, in place of reading their form.** A
  made ID names a place on a page, and the user can select rows on many pages.
  The list would have to keep the IDs of every page ever shown.
- **Ask before the page changes.** A question on each page change, also for
  searching and sorting, to protect changes the grid can simply keep.
- **Four functions in `GridOrmDataSource`, one for each kind of change.** They
  cannot share a transaction. One `Save` has the signature of `MutateData`.
