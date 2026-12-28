# Audit log changes

An audit log entry says who was allowed to do what. An audit log change says what that action wrote: one insert-only row per resource, linked to the entry, with the changed fields `before` and `after`. The entry itself is never updated.

This is separate from [asset change events](asset-change-events.md), which are the product history of a resource, including writes made by syncs. Audit log changes only cover writes that a permission check allowed.

See `audit_log_recorder.go`, `audit_log_table.go`, and `scope.go` in `pkg/coredata`.

## How a write is recorded

1. The authorizer inserts the entry and returns a scope that carries the entry ID.
2. The service passes that scope to the `pkg/coredata` write method.
3. The method runs its statement with `execRecorded`, `queryRecorded`, or `queryRowRecorded`. These read the row before and after the write from the same statement and insert the change in the same transaction.

A scope without an entry, such as the one a worker builds, records nothing. So does an update that changes no recorded field.

## Rules

- **Pass the authorized scope down.** `coredata.NewScopeFromObjectID` in a service that a resolver calls loses the entry, and the action shows no change.
- **Write inside a transaction.** Recorded write methods take a `pg.Tx`.
- **Name the table in `auditLogTables`** or in `auditLogUnrecordedTables`. Classify every column as `Recorded` or `Ignored`. Tests fail on a table, column, or write statement that is not covered.
- **Never record a secret**, even hashed or encrypted. Put it in `Ignored`, along with large bodies and columns that only track background work. Anyone who can read the audit log can read recorded values.
- **Do not put a recorded write inside a CTE.** `RETURNING` applies to the outer statement. Split the query instead.

## Bulk writes

When each resource is authorized on its own, combine the scopes with `coredata.MergeScopes`. A row is recorded under the entry of its own resource, then of a resource it references, then the first entry. In a loop over resources, use `scope.ForResource(id)` so that children land under the right entry.

## Not recorded

- Rows removed by a foreign key cascade. Only the row deleted directly is recorded.
- Organization creation, and callbacks such as a connector's OAuth return, which have no audit log entry of their own.

## Reading

`changes` on an audit log entry in GraphQL, `getAuditLogEntry` in MCP, `prb audit-log view`, and the n8n **Get** operation. All use `iam:audit-log-entry:get`. Lists do not load changes.
