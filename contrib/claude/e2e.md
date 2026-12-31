# End-to-End Testing

Prefer an end-to-end test over a unit test. Behavior that creates objects in the database, or depends on them, belongs here rather than in a unit test that inserts rows directly. See [`go-testing.md`](go-testing.md).

E2E tests live in `e2e/console/` (package `console_test`), `e2e/mcp/`, and `e2e/trust/`, and run against a live `bin/probod` instance. The test infrastructure handles server lifecycle, authentication, and test data creation.

See [`e2e-refactor.md`](e2e-refactor.md) for the suite migration plan,
fixture-isolation rules, and per-batch acceptance criteria.

## Prerequisites

E2e uses the local [step-ca](https://github.com/smallstep/certificates) ACME server over HTTPS. The CA is persistent across restarts; install its root once per machine so probod and browsers trust issued custom-domain certificates:

```bash
make stack-up
step certificate install compose/step-ca/certs/root_ca.crt
```

Without this step, probod cannot verify the ACME directory endpoint or fetch compliance-portal CIMD metadata over HTTPS.

probod fetches that metadata on port 443, so the `e2e/trust` suite forwards
port 443 to its listener and stops if it cannot bind that port. Stop any local
probod that holds it. macOS allows the bind without privileges; on Linux run
`sudo sysctl -w net.ipv4.ip_unprivileged_port_start=443`.

You also need the Docker stack running and `bin/probod` built:

```bash
make stack-up
make build
```

E2e config is built at test startup in `e2e/internal/testutil/testutil.go` (`generateConfig` → `probod-bootstrap`). It points ACME at step-ca but does not set `PROBOD_ACME_ROOT_CA`; local runs rely on the system trust store populated by `step certificate install`. CI passes `PROBOD_ACME_ROOT_CA` in the workflow instead.

## Running tests

```bash
make test-e2e # Run all e2e tests
make test-e2e E2E_PACKAGES=./e2e/mcp/... # Run one suite
```

Every package under `e2e/` runs, locally and in CI. Suites run one at a time
because each starts probod on the same fixed ports.

The regular target avoids instrumenting the test driver with race and coverage
flags because probod runs as a separate process. Use
`make test-e2e E2E_TEST_FLAGS=-race` when changing concurrent harness code, and
use `make test-e2e-coverage` to run an instrumented probod and collect
application coverage. The coverage target writes:

- `coverage-e2e.out` — Go coverage profile
- `coverage-e2e.txt` — per-function and total statement coverage
- `coverage-e2e.html` — browsable source report
- `coverage-e2e-core.*` — profile, text, and HTML for core product packages
- `coverage-e2e-packages.txt` — package-level statement coverage

CI runs only `test-e2e`. It does not run `test-e2e-coverage` because the
instrumented suite is too slow. Coverage is collected from the probod
process, not from the E2E test driver. Override `E2E_CORE_COVER_PKGS` when you
audit a different product-package boundary.

## Client setup

**Standalone user (new organization):**
```go
owner := testutil.NewClient(t, testutil.RoleOwner)
```

**User in existing organization:**
```go
admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
```

Each call creates a unique identity with a fresh email. Available roles: `RoleOwner`, `RoleAdmin`, `RoleViewer`.

## Client methods

| Method                                                | API     | Purpose                           |
| ----------------------------------------------------- | ------- | --------------------------------- |
| `c.Execute(query, vars, &result)`                     | Console | Execute and unmarshal into result |
| `c.MustExecute(query, vars, &result)`                 | Console | Execute, fail test on error       |
| `c.ExecuteShouldFail(query, vars)`                    | Console | Expect error, fail if succeeds    |
| `c.Do(query, vars)`                                   | Console | Low-level, returns raw response   |
| `c.ExecuteConnect(query, vars, &result)`              | Connect | For auth operations               |
| `c.ExecuteWithFile(query, vars, path, file, &result)` | Console | Single file upload                |
| `c.GetOrganizationID()`                               | —       | Current org GID                   |
| `c.GetUserID()`                                       | —       | Current user GID                  |

## Journey tests

Use `e2e/internal/journey` for multi-step workflows and tests involving more
than one person. A journey remains fully end-to-end: actors use the existing
clients and exercise real HTTP, authentication, email delivery, workers, and
persistence.

Create one world per top-level test. The test runs in parallel with other
journeys, while its steps remain sequential because later actions depend on
earlier state:

```go
func TestDocumentApprovalJourney(t *testing.T) {
	t.Parallel()

	world := journey.New(t)
	alice := world.NewActor("Alice", testutil.RoleOwner)
	bob := world.NewMemberActor("Bob", testutil.RoleAdmin, alice)

	var documentID string
	alice.Step("creates the security policy", func() error {
		// Exercise the Console API and assign documentID.
		return nil
	})

	bob.Step("approves the security policy", func() error {
		// Exercise the Console API as Bob.
		return nil
	})
}
```

Step names must describe user-visible behavior rather than implementation
details. Prefer `approves the security policy` over `calls approve mutation`.
Return wrapped errors from steps so failures identify both the journey action
and its technical cause. Assertions that call `FailNow` are supported: the
active step is still recorded by its deferred diagnostic hook.

Actors created by `NewActor` and `NewMemberActor` go through the complete
signup or invitation flow. Reuse those actors for the duration of the scenario
instead of onboarding a new user for each assertion.

Failed journeys write a redacted `manifest.json` and human-readable
`failure.txt`. By default they are placed under
`${TMPDIR}/probo-e2e-artifacts`; set `PROBO_E2E_ARTIFACT_DIR` to control the
location. CI uploads this directory with the JUnit results. Artifact metadata
must never contain passwords, tokens, cookies, authorization headers, or other
secrets.

## Resource cleanup

Helpers that create durable resources (webhook subscriptions, uploaded
files, and similar worker-backed rows) should register `t.Cleanup` to remove
them when the test ends. Cleanup is **best-effort**: it must tolerate
resources the test already deleted (`NOT_FOUND` on read or delete) and must
not fail the test or mask assertion failures from the test body. When a test
explicitly deletes a resource, cleanup still helps if the test fails before
reaching that delete.

Register cleanup in the helper that creates the resource (for example
`createWebhookSubscription` deletes by subscription id and ignores
`NOT_FOUND`). Keep explicit delete assertions in lifecycle tests; cleanup
complements them rather than replacing list or connection checks.

## Test data factories

Two patterns in `e2e/internal/factory/`:

**Builder pattern (preferred):**
```go
thirdPartyID := factory.NewThirdParty(owner).
	WithName("Stripe").
	WithCategory("CLOUD_PROVIDER").
	Create()

frameworkID := factory.NewFramework(owner).
	WithName("SOC 2").
	Create()

controlID := factory.NewControl(owner, frameworkID).
	WithName("Access Control").
	Create()
```

**Simple factory functions:**
```go
thirdPartyID := factory.CreateThirdParty(c, factory.Attrs{"name": "Acme"})
taskID := factory.CreateTask(c, &measureID, factory.Attrs{"name": "Task 1"})
```

Use `factory.SafeName("prefix")` for unique names and `factory.SafeEmail()` for unique emails.

## Test structure

Every test and subtest **must** call `t.Parallel()`. Journey steps are ordered
function calls rather than subtests and must not run in parallel. Function
naming follows `TestEntity_Operation`.

Keep all console tests in the shared `console_test` package. Splitting domains
into Go subdirectories would create independent packages and `TestMain`
processes that contend for the same probod ports and database migrations.

CLI coverage lives in that same package (`cli_test.go`). It builds or reuses
`bin/prb` (`PROBO_E2E_PRB`), authenticates with `PROBO_HOST` and `PROBO_TOKEN`,
and drives the binary through create, list, view, update, and delete. The same
test lists and prints the agent skills embedded in the binary. `make
test-e2e` builds `bin/prb` and passes it to the suite.

Organize large resources by concern:

| File | Contents |
| --- | --- |
| `<resource>_test.go` | Primary CRUD and resolver behavior |
| `<resource>_contract_test.go` | Validation, enums, ordering, and pagination |
| `<resource>_rbac_test.go` | Role permission matrices |
| `<resource>_tenant_test.go` | Cross-organization isolation |
| `<resource>_journey_test.go` | Ordered user-visible workflows |
| `<resource>_helpers_test.go` | Resource-specific setup and typed responses |

Small resources may remain in one `<resource>_test.go` file. Split a file when
the concern has its own fixture strategy or the combined source becomes hard to
review. Do not create generic `helpers_test.go` dumping grounds.

```go
func TestThirdParty_Create(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run("with required fields", func(t *testing.T) {
		t.Parallel()

		const query = `
			mutation CreateThirdParty($input: CreateThirdPartyInput!) {
				createThirdParty(input: $input) {
					thirdPartyEdge {
						node { id name }
					}
				}
			}
		`

		var result struct {
			CreateThirdParty struct {
				ThirdPartyEdge struct {
					Node struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"node"`
				} `json:"thirdPartyEdge"`
			} `json:"createThirdParty"`
		}

		err := owner.Execute(query, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"name":           factory.SafeName("ThirdParty"),
			},
		}, &result)

		require.NoError(t, err)
		assert.NotEmpty(t, result.CreateThirdParty.ThirdPartyEdge.Node.ID)
	})
}
```

## Authorization (RBAC) testing

Test each role's access to each operation:

```go
t.Run("viewer cannot create", func(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

	_, err := viewer.Do(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": viewer.GetOrganizationID().String(),
			"name":           "Test",
		},
	})
	testutil.RequireForbiddenError(t, err, "viewer cannot create")
})
```

## Tenant isolation testing

```go
t.Run("other org cannot access", func(t *testing.T) {
	t.Parallel()
	owner1 := testutil.NewClient(t, testutil.RoleOwner)
	owner2 := testutil.NewClient(t, testutil.RoleOwner)

	thirdPartyID := factory.NewThirdParty(owner1).WithName("ThirdParty").Create()

	var result struct {
		Node *struct{ ID string } `json:"node"`
	}
	err := owner2.Execute(nodeQuery, map[string]any{"id": thirdPartyID}, &result)
	testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "ThirdParty")
})
```

## Assertion helpers

**Pagination:**
```go
testutil.AssertFirstPage(t, edgeCount, pageInfo, expectedCount, expectMore)
testutil.AssertMiddlePage(t, edgeCount, pageInfo, expectedCount)
testutil.AssertLastPage(t, edgeCount, pageInfo, expectedCount, expectPrevious)
```

**Timestamps:**
```go
testutil.AssertTimestampsOnCreate(t, createdAt, updatedAt, beforeCreate)
testutil.AssertTimestampsOnUpdate(t, createdAt, updatedAt, origCreatedAt, origUpdatedAt)
```

**Ordering:**
```go
testutil.AssertOrderedAscending[T](t, values, "fieldName")
testutil.AssertOrderedDescending[T](t, values, "fieldName")
testutil.AssertTimesOrderedDescending(t, times, "createdAt")
```

**Authorization:**
```go
testutil.RequireForbiddenError(t, err, "message")
testutil.RequireErrorCode(t, err, "CODE_NAME", "message")
```

**Optional fields:**
```go
testutil.AssertOptionalStringEqual(t, expected, actual, "fieldName")
```

## Validation testing

Use table-driven tests for validation scenarios:

```go
tests := []struct {
	name              string
	input             map[string]any
	wantErrorContains string
}{
	{name: "missing name", input: map[string]any{}, wantErrorContains: "name"},
	{name: "HTML injection", input: map[string]any{"name": "<script>xss</script>"}, wantErrorContains: "HTML"},
	{name: "control char", input: map[string]any{"name": "Test\x00"}, wantErrorContains: "control"},
}

for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		input := map[string]any{"organizationId": owner.GetOrganizationID().String()}
		maps.Copy(input, tt.input)

		_, err := owner.Do(query, map[string]any{"input": input})
		require.Error(t, err)
		assert.Contains(t, err.Error(), tt.wantErrorContains)
	})
}
```

## File uploads

```go
err := owner.ExecuteWithFile(
	uploadQuery,
	map[string]any{"input": map[string]any{"thirdPartyId": thirdPartyID, "file": nil}},
	"input.file",
	testutil.UploadFile{
		Filename:    "report.pdf",
		ContentType: "application/pdf",
		Content:     pdfBytes,
	},
	&result,
)
```

## New entity e2e test checklist

1. **File** — `e2e/console/<entity>_test.go`, package `console_test`
2. **CRUD** — create (required fields, all fields), update, delete, get by ID, list
3. **Validation** — required fields, empty strings, HTML injection, control chars, max length, invalid enums
4. **RBAC** — owner/admin/viewer access for create, update, delete, read
5. **Tenant isolation** — cross-org user cannot access resource
6. **Timestamps** — `createdAt == updatedAt` on create, `updatedAt` advances on update
7. **Sub-resolvers** — parent references, child collections
8. **Parallel** — `t.Parallel()` on every test and subtest
