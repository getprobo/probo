# Append-only change events

A change event is one insert-only row, written in the same transaction as the change it records. Never update or delete an event to rewrite history. Do not add a second log, a snapshot compare, or an as-of rebuild.

Asset change events are this pattern. See `pkg/coredata/asset_change_event.go` and `pkg/probo/asset_change.go`.

## Row

| Column | Meaning |
| --- | --- |
| Change type | Created, updated, or removed |
| `before` | JSON of the fields that changed. Null on create |
| `after` | Those fields after the write, or the created payload |
| Observed at | When the write happened |
| Source run | Set when a run wrote the event. Not a foreign key: deleting the run must not change the event |
| Actor | The writer, when the write was manual. Null for a run |

Insert is the only write. Do not backfill events for rows that already exist.

`before` and `after` hold only the fields that changed. A write that changes nothing records no event.

## When a write records an event

- **Create** records created.
- **Update** records updated when a stored field changed.
- **Delete** keeps the subject row and records the removal. A second delete records nothing.
- A **successful observation** records one event per stored row. Seeing the row again still counts, so an otherwise unchanged row still gets an event.

## Failed or unfinished run

A part of a run that fails is not stored and records no event.

An unfinished run records no events. If the run is no longer in progress when the store commits, that transaction rolls back. Marking the run failed, including stale recovery, does not insert events.

## Reading

GraphQL, MCP, the CLI, and n8n read events with the parent resource's get permission. The list is newest first. `order_by` can change the direction.
