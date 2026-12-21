# GraphQL (Go Backend — gqlgen)

Schema-first GraphQL using [gqlgen](https://gqlgen.com/). The schema is hand-written and split into per-entity files under `graphql/`; Go types and resolvers are generated.

## Schema file organization

Each API's schema lives in `pkg/server/api/{api}/v1/graphql/` as multiple `.graphql` files, one per coredata model:

- `base.graphql` — directives, scalars, Node interface, PageInfo, OrderDirection, root Query/Mutation/Organization types
- Entity files (e.g., `thirdParty.graphql`, `control.graphql`) — use `extend type Mutation` to add their mutations.

gqlgen's `follow-schema` layout generates one resolver file per schema file (e.g., `thirdParty.resolvers.go`). Types that get extended across files (Organization, Mutation, Viewer, TrustCenter) must be defined in `base.graphql`.

### Node interface

Every first-class `coredata` entity that corresponds to a persisted DB row with a GID **must** `implement Node` and be wired into `Query.node` in `base_resolvers.go`.

Checklist when adding such a type:

1. **Schema** — `type Foo implements Node { id: ID! … }`
2. **Coredata** — `LoadByID` on the entity (plus `FooEntityType` / `NewEntityFromID` — see [`gid.md`](gid.md))
3. **Service** — a Get-by-id method used by the node loader
4. **`Query.node`** — a `case coredata.FooEntityType` that authorizes and returns `types.NewFoo(...)`

Junction / catalog link rows (e.g. `CompliancePortalDocument`) are first-class entities when they have their own GID — they implement Node too. Do **not** map GraphQL entity objects onto `coredata` structs with `@goModel`; let gqlgen emit the types package struct and use a hand-written `New*` constructor.

`implements Node` enables `node(id:)` refetch. It does **not** by itself update parameterized parent fields after a mutation. For create/link/delete of a child linked from a parent (e.g. `Document.compliancePortalDocument(compliancePortalId:)`), mutation payloads must also return the parent with that field selected so Relay can write the store without a manual `updater`.

### `extend type` restrictions

**The only permitted use of `extend type` is `extend type Mutation`.** Never use `extend type` on any other type — not on entity types, not on `Organization`, not on `Query`. If `CookieBanner` needs a `consentRecords` connection, add the field directly to the `CookieBanner` type definition in `cookie_banner.graphql` — do not write `extend type CookieBanner` in another file. This keeps each entity's full field set visible in one place and avoids resolver mis-routing across generated files.

## Connection types and `@goModel`

**Always define a custom Go type for connection types** using the `@goModel` directive. The model path points to the `types` package for the relevant API. The `totalCount` field must use `@goField(forceResolver: true)`. Edge types do not need `@goModel`.

```graphql
type ThirdPartyConnection
    @goModel(
        model: "go.probo.inc/probo/pkg/server/api/console/v1/types.ThirdPartyConnection"
    ) {
    totalCount: Int @goField(forceResolver: true)
    edges: [ThirdPartyEdge!]!
    pageInfo: PageInfo!
}

type ThirdPartyEdge {
    cursor: CursorKey!
    node: ThirdParty!
}
```

Without `@goModel`, gqlgen generates a default struct that lacks the custom fields (`ParentID`, `Resolver`, `Filter`) needed by the pagination resolvers.

## Enums and `@goModel` / `@goEnum`

Map GraphQL enums to existing Go types using `@goModel` on the enum and `@goEnum` on each value:

```graphql
enum ThirdPartyOrderField
    @goModel(model: "go.probo.inc/probo/pkg/coredata.ThirdPartyOrderField") {
    CREATED_AT
        @goEnum(value: "go.probo.inc/probo/pkg/coredata.ThirdPartyOrderFieldCreatedAt")
    NAME
        @goEnum(value: "go.probo.inc/probo/pkg/coredata.ThirdPartyOrderFieldName")
}
```

## Schema directives


| Directive                       | Target                                                           | Purpose                                                      |
| ------------------------------- | ---------------------------------------------------------------- | ------------------------------------------------------------ |
| `@goModel(model: "...")`        | `OBJECT`, `ENUM`, `INPUT_OBJECT`, `SCALAR`, `INTERFACE`, `UNION` | Map GraphQL type to existing Go type                         |
| `@goEnum(value: "...")`         | `ENUM_VALUE`                                                     | Map enum value to Go constant                                |
| `@goField(forceResolver: true)` | `FIELD_DEFINITION`                                               | Force a resolver function instead of struct field            |
| `@goField(name: "...")`         | `FIELD_DEFINITION`, `INPUT_FIELD_DEFINITION`                     | Override Go field name                                       |
| `@goField(omittable: true)`     | `INPUT_FIELD_DEFINITION`                                         | Use `graphql.Omittable[T]` for distinguishing null vs absent |


## Cursor pagination schema types

Every paginated field uses shared base types plus entity-specific types:

```graphql
type PageInfo {
    hasNextPage: Boolean!
    hasPreviousPage: Boolean!
    startCursor: CursorKey
    endCursor: CursorKey
}

enum OrderDirection
    @goModel(model: "go.probo.inc/probo/pkg/page.OrderDirection") {
    ASC @goEnum(value: "go.probo.inc/probo/pkg/page.OrderDirectionAsc")
    DESC @goEnum(value: "go.probo.inc/probo/pkg/page.OrderDirectionDesc")
}
```

Each entity defines: `enum XxxOrderField`, `input XxxOrder`, `type XxxConnection` (with `@goModel`), `type XxxEdge`.

### Multi-level order (`orderBy` as a list)

Every connection's `orderBy` is a list, ordered by the first entry and then by each following one: `orderBy: [{ field: NAME, direction: ASC }, { field: CREATED_AT, direction: DESC }]`. The argument is declared `orderBy: [XxxOrder!]` and the input stays a plain `{ field, direction }`. A single object still works as a literal or a variable value, because GraphQL coerces it to a one-entry list. A variable is declared with the list type: `$orderBy: [XxxOrder!]`.

- Bind `input XxxOrder` with `@goModel` to `types.XxxOrderBy`, and define that type as an **alias**, `XxxOrderBy = OrderBy[coredata.XxxOrderField]`, never a defined type. The resolver's `[]*XxxOrderBy` must be the type `NewOrderedCursor` infers.
- The resolver builds its cursor in one call and returns `gqlx.Invalid(ctx, err)` on error:

  ```go
  cursor, err := types.NewOrderedCursor(first, after, last, before, orderBy, page.OrderBy[coredata.ThingOrderField]{
  	Field:     coredata.ThingOrderFieldCreatedAt,
  	Direction: page.OrderDirectionDesc,
  })
  if err != nil {
  	return nil, gqlx.Invalid(ctx, err)
  }
  ```

  The last argument is the default order, used when the client sends none. The call refuses more than `cursor.MaxOrderLevels` entries and a cursor issued for another order. A field with a fixed order uses `types.NewCursor(first, after, last, before, order)`; `order` is required, and further levels may follow it.
- Edge builders take a `page.CursorKey`, and the connection builder passes `page.KeyFor(p.Cursor, node)`. Do not call `node.CursorKey(field)` there, because the cursor must carry one value per level or the next page repeats or skips rows that tie on an earlier level. Mutation payload edges, built outside a page, use `page.KeyForField(node, field)` so the key still carries a fingerprint.
- Name a paged parameter `p`, not `page`, in a connection builder, so the `page` package stays reachable for `page.KeyFor`.
- Relay arguments and variables are typed `"[XxxOrder!]"` (quoted in `@argumentDefinitions`). A default stays a single object, for example `defaultValue: { field: CREATED_AT, direction: DESC }`. Code that passes the variable at runtime wraps it in an array.
- Changing an argument from `XxxOrder` to `[XxxOrder!]` is a breaking schema change: the standard validator rejects a variable declared `$orderBy: XxxOrder` in a position that takes a list. Update every client query (CLI, console, n8n, e2e) to declare `[XxxOrder!]`.

Connection fields on parent types use standard Relay arguments:

```graphql
type Organization {
    thirdParties(
        first: Int
        after: CursorKey
        last: Int
        before: CursorKey
        orderBy: [ThirdPartyOrder!]
        filter: ThirdPartyFilter
    ): ThirdPartyConnection @goField(forceResolver: true)
}
```

## Go connection type pattern

Each connection type lives in `types/*_connection.go` and follows this structure:

```go
type (
    ThirdPartyOrderBy = OrderBy[coredata.ThirdPartyOrderField]

    ThirdPartyConnection struct {
        TotalCount int
        Edges      []*ThirdPartyEdge
        PageInfo   PageInfo

        Resolver any
        ParentID gid.GID
    }
)

func NewThirdPartyConnection(
    p *page.Page[*coredata.ThirdParty, coredata.ThirdPartyOrderField],
    parentType any,
    parentID gid.GID,
) *ThirdPartyConnection {
    edges := make([]*ThirdPartyEdge, len(p.Data))
    for i, v := range p.Data {
        edges[i] = NewThirdPartyEdge(v, page.KeyFor(p.Cursor, v))
    }

    return &ThirdPartyConnection{
        Edges:    edges,
        PageInfo: *NewPageInfo(p),

        Resolver: parentType,
        ParentID: parentID,
    }
}

func NewThirdPartyEdge(
    v *coredata.ThirdParty,
    cursor page.CursorKey,
) *ThirdPartyEdge {
    return &ThirdPartyEdge{
        Cursor: cursor,
        Node:   NewThirdParty(v),
    }
}
```

## Cursor format

Cursors are opaque `CursorKey` scalars. Internally they encode as base64url(JSON):

```
["<entity_global_id>", <sort_field_value>, <next_level_value>, ...]
```

There is one sort value per order level. A single-level order has exactly one.

This enables keyset pagination — the database seeks directly to the right position instead of using OFFSET.

## Keyset pagination

The database query uses the cursor to build a WHERE clause:

- `DESC`: rows where `(field <= cursor_value) AND NOT (field = cursor_value AND id > cursor_id)`
- `ASC`: rows where `(field >= cursor_value) AND NOT (field = cursor_value AND id < cursor_id)`

The query fetches `size + 1` (or `size + 2` with a cursor) rows to detect whether more pages exist. `NewPage` trims extra rows and sets `hasNextPage` / `hasPreviousPage`.

For backward pagination (`last` / `before`), SQL sort direction is reversed, then the result slice is reversed back.

`cursor.NewCursor` honors `before` over `first`, and `after` over `last`. Relay keeps a fragment's default `first` when a refetch passes `first: null`, so a Previous click arrives with both `first` and `before` set. Preferring `first` reloads page one. See [`pagination.md`](pagination.md).

Default page size is **25** when neither `first` nor `last` is provided.

## Adding a new paginated field — checklist

1. **Schema** — add `enum XxxOrderField` (with `@goModel`/`@goEnum`), `input XxxOrder`, `type XxxConnection` (with `@goModel` and `totalCount` using `@goField(forceResolver: true)`), `type XxxEdge`, and the connection field with Relay arguments on the parent type
2. **Coredata** — add `*_order_field.go` (with `Column()`, `IsValid()`, marshaling), `CursorKey(field)` method on the entity, and the `LoadAllBy`* query using cursor SQL fragments + `page.NewPage()`
3. **API types** — add `*_connection.go` with the `OrderBy` alias, connection struct, `NewXxxConnection`, `NewXxxEdge`
4. **Resolver** — implement the resolver (authorize, build order, build cursor, call service, build connection)
5. **Codegen** — run `go generate` for the relevant API package

## Nullability and partial responses

A non-null (`!`) field that fails nulls its **nearest nullable parent**, so one failing resolver can blank a whole page. Keep `!` for the vital path and make everything a resolver can fail on nullable, so a failure becomes `null` plus an entry in `errors` while the rest of `data` survives. The connect API already follows this rule.

- Non-null (`!`): fields populated from the already-loaded row (`id`, scalar columns, enums, `createdAt`), and `permission(action:)`.
- Nullable: any field with `@goField(forceResolver: true)` that does its own I/O — related entities (`organization`, `assignedTo`), nested connections (`tags`, `evidences`, `activities`), and a connection's `totalCount`. A resolver reaching a nullable field returns `nil, err`, never a zero value.
- A field that returns a connection (`Organization.tasks`, `Viewer.assignedTasks`) is nullable; the **edges** inside it stay non-null (`[TaskEdge!]!`) because they come from the same query as the page.
- An `interface` field must be at least as nullable as every implementing type (`Taggable.tags` is nullable because `Task.tags` is).
- Make a field nullable because its resolver can fail, not to model absence. Absence is already `null` for a nullable field.

Clients decide per call site whether a null is fatal: see "Relay field errors and fragment-level boundaries" in [`error-handling.md`](error-handling.md) and `@required` in [`relay.md`](relay.md).

In the console schema, every `@goField(forceResolver: true)` field on an object or interface type is nullable, except `permission(action:)`. A nullable scalar or enum resolver returns a pointer (`new(value)`) and `nil, err` on failure. Resolver signatures come from gqlgen, so after changing the schema run `go generate` and fix the resolver bodies.

## Resolver errors

A resolver must not return a plain `error` (`fmt.Errorf`, `errors.New`, or `graphql.ErrorOnPath`). Those responses have no `extensions.code`, and [`pkg/server/gqlx/tracing.go`](../../pkg/server/gqlx/tracing.go) logs them as `UNKNOWN` at error level. Do not build `&gqlerror.Error` by hand either. A hand-built error can set `extensions.code`, but it skips the helpers that set the path and the message.

Use the helpers in `pkg/server/gqlx`. `r.authorize` already returns a coded error; return it unchanged.

- The row the field was supposed to load is missing: `gqlx.NotFound`, or `gqlx.MapError` when that call can also fail another way. `MapError` maps `coredata.ErrResourceNotFound` to `NOT_FOUND` and `validator.ValidationErrors` to `INVALID`. `NOT_FOUND` shows `err.Error()`, so wrap the sentinel only with client-safe text. Return the sentinel unwrapped, or `gqlx.NotFoundf(ctx, "resource not found")`, when the prefix could reveal internals. Anything else is logged and returned as `gqlx.Internal(ctx)`.
- Not-found is already handled and the load still failed: log with `r.logger.ErrorCtx` and return `gqlx.Internal(ctx)`. Do not put `err.Error()` in the response.
- The client sent a value the server refuses: `Invalid` / `Invalidf`, `Unauthenticated` / `Unauthenticatedf`, `Forbidden` / `Forbiddenf`, `Conflict`, or another named helper in [`pkg/server/gqlx/errors.go`](../../pkg/server/gqlx/errors.go).
- The schema already models absence as null (no alias, no generated document): return `nil, nil`.

A new resolver-owned code needs a helper and an entry in `safeGraphQLErrorCodes`. A gqlgen protocol code such as `GRAPHQL_PARSE_FAILED` or `COMPLEXITY_LIMIT_EXCEEDED` is not returned by a resolver; it only needs the allowlist entry. A code missing from that list is logged as `UNKNOWN` at error level. `INTERNAL` stays at error. Every other allowlisted code logs at info.

```go
doc, err := r.probo.Documents.Get(ctx, scope, documentID)
if err != nil {
    return nil, gqlx.MapError(ctx, r.logger, "cannot get document", err)
}
```

See [`api-surface.md`](api-surface.md) for the user-facing categories. MCP resolvers are a separate error path and do not use these helpers.

