# Cursor previous / next

Bidirectional lists use Relay cursor arguments: `first`/`after` to move forward, `last`/`before` to move backward. Previous must request the page **before the current start cursor**. It must not request `first` with an empty `after`, which is page one.

## Why Previous was reloading page one

Relay's `getOperationVariables` keeps an operation argument's `defaultValue` when the refetch passes `null` (`value != null` is false for `null`). A fragment written as:

```graphql
@argumentDefinitions(
  first: { type: "Int", defaultValue: 15 }
  after: { type: "CursorKey", defaultValue: null }
  last: { type: "Int", defaultValue: null }
  before: { type: "CursorKey", defaultValue: null }
)
```

sends `first: 15` on every request, including Previous. The variables that arrive are `first: 15`, `after: null`, `last: 15`, `before: <start cursor>`.

`cursor.NewCursor` used to take the `first` branch whenever `first` was set, and ignore `before`. That query is the first page.

`before` now wins over `first`, and `after` wins over `last`. A leaked default page size no longer changes direction. The page size still comes from `last` on the way back and `first` on the way forward.

## Client

Use [`useCursorPagination`](../../apps/console/src/lib/relay/useCursorPagination.ts). The compliance portal copy matches it. The employee portal copy also skips `goNext` and `goPrevious` while a refetch is pending.

The calls are:

- Next: `{ first: pageSize, after: endCursor, last: null, before: null }`
- Previous: `{ first: null, after: null, last: pageSize, before: startCursor }`

Pass `first: null` on Previous anyway. Do not "correct" it to `first: pageSize` or drop `before`. The server is what makes the leaked default harmless.

Select `pageInfo { hasNextPage hasPreviousPage startCursor endCursor }` on the connection. Do not use `@connection` / `loadNext` for a previous/next control; that directive only appends the next page.

An in-memory list (a checkpoint array, a loaded slice) uses the same control with an index into the array. Previous decrements that index. It does not reset the index to 0.

## Server

Build the cursor with `types.NewOrderedCursor(first, after, last, before, orderBy, defaultOrder)` for a connection with a client `orderBy`, or `types.NewCursor(first, after, last, before, order)` for a fixed order. Both call `cursor.NewCursor`. Do not reimplement the `if first != nil` branch in a resolver: that branch is what dropped `before`. Both return an error when the client's order is too long or its cursor was issued for another order; return it as `gqlx.Invalid(ctx, err)`.

### Ordering by several levels

A cursor's order is a list of `page.OrderBy` levels, most significant first; each later level breaks ties in the ones before it, for example by name and then by created at. No order field or entity `CursorKey` changes: every level reuses the existing `Column()` and `CursorKey(field)`.

```go
cursor := page.NewCursor(
	size,
	key,
	page.Head,
	page.OrderBy[coredata.ThingOrderField]{Field: coredata.ThingOrderFieldName, Direction: page.OrderDirectionAsc},
	page.OrderBy[coredata.ThingOrderField]{Field: coredata.ThingOrderFieldCreatedAt, Direction: page.OrderDirectionDesc},
)
```

`page.NewCursor` and `types.NewCursor` take the levels as variadic arguments, so a single-level caller is unchanged. `LoadBy*` keeps calling `cursor.SQLFragment()`. Each level has its own direction; the `id` tie-break follows the last level. NULLs sort last on every level.

Build edge cursors with `page.KeyFor(cursor, node)` instead of `node.CursorKey(field)`. The key holds one sort value per level, so the next page resumes on the right row when the first level ties, and a fingerprint of the order. `Cursor.CheckKey` (called by `cursor.NewCursor`) refuses a key whose fingerprint does not match the requested order, because resuming it would start at the wrong row. Keys without a fingerprint (issued before fingerprints, or built with `node.CursorKey(field)`) are accepted. `pageinfo.NewPageInfo` already uses `KeyFor`.

A client that changes the order must drop its `after`/`before` cursor. `usePaginationFragment` refetches keep the initial cursor; a `useRefetchableFragment` list driven by `useCursorPagination` must reset `after` and `before` to `null` when the order changes.
