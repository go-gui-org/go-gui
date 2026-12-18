# GridOrmDataSource: one function per way to page

Issue #1578. Status: **implemented**.

## Problem

A query can find a page in two ways:

- By position: skip 50 rows, take the next 50.
- By cursor: start at a marker the app made, such as the ID of a row.

`FetchFn` received both, an `Offset` and a `Cursor`. The app used one, the other
or both, and never said which. So the source had to guess, and it took a cursor
of digits for an offset. With the row ID `640` as the cursor, `BuildSQL`
returned `offset 640`, and the page was empty without any message. Without a
cursor from the app, the source made one up, such as `i:9`, and passed it to an
app that expected its own.

## Decision

The app says how it finds a page by the function it sets.

| Function          | Receives             | Returns                          |
| ----------------- | -------------------- | -------------------------------- |
| `FetchByPosition` | `Offset` and `Limit` | Rows, `HasMore`                  |
| `FetchByCursor`   | `Cursor` and `Limit` | Rows, `NextCursor`, `PrevCursor` |

- Each function has its own types. `Offset` does not exist in `FetchByCursor`,
  so mixing the two does not compile.
- The functions set are the source's capabilities. The grid asks only in a way
  the app has a function for. With both, `PaginationKind` picks.
- A cursor belongs to the app that made it. Neither the grid nor the source
  reads it or makes one.
- `BuildSQL` returns the search, the filters and the sorting, and no limit or
  offset. Those belong to one of the two ways, so the app writes them.

The same rule holds for the rest of the data grid. The page bar counts pages and
does not read cursors. `InMemoryDataSource` makes its cursors itself (`i:50`),
reads only those, and returns an error for any other.

## Rejected approaches

- **One setting, `PagesBy`, and one function.** Both fields would still be
  there. Reading the wrong one gives a wrong page without a message.
- **Guess better: take only `i:50` for a position.** Smaller, but some mixes
  stay wrong, and the app still never says what it does.
- **Only tell apps to write `id:640`.** A bare ID is the obvious cursor. An app
  that misses that sentence gets an empty page.
- **Keep `LIMIT` and `OFFSET` in `BuildSQL`.** Every app that pages by cursor
  would have to take them out again, which is how the empty page came about.
