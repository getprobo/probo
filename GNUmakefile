NPROC ?=	$(shell nproc 2>/dev/null || sysctl -n hw.ncpu 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || echo 1)
MAKEFLAGS := --jobs=$(NPROC)

CAT ?=	cat
CARGO ?=	cargo
CP ?=	cp
DOCKER ?=	docker
GO ?=	go
GRYPE ?=	grype
TRIVY ?=	trivy
MKDIR ?=	mkdir -p
NODE ?=	node
NPM ?=	npm
NPX ?=	npx
OPENSSL ?=	openssl
SED ?= sed
SHA256SUM ?= shasum -a 256
SYFT ?=	syft
TAIL ?= tail
ECHO ?= echo
GOLINTCMD ?= golangci-lint
SWIFTLINTCMD ?= swiftlint
SWIFTCMD ?= swift
SWIFT_ENROLL_UI ?= cmd/probo-agent/installer/macos/enroll-ui
SWIFT_FORMAT_CONFIG ?= .swift-format
SWIFTLINT_CONFIG ?= .swiftlint.yml

swift_sources = $(shell find $(SWIFT_ENROLL_UI) \( -name '*.swift' ! -name '*.generated.swift' ! -path '*/.build/*' \) | sort)

SHELLCHECKCMD ?= shellcheck
SHFMTCMD ?= shfmt
SHFMTFLAGS ?= -i 2 -ci -bn
RUST_TOOLCHAIN ?= 1.90.0

# First-party shell scripts linted by lint-shell / fmt-shell (CI).
# Add every new first-party *.sh here; do not include vendored/submodule scripts.
SHELL_SCRIPTS := \
	cmd/probo-agent/installer/install.sh \
	cmd/probo-agent/installer/macos/build.sh \
	cmd/probo-agent/installer/macos/reinstall.sh \
	cmd/probo-agent/installer/macos/uninstall.sh \
	compose/postgres/01_probod.sh \
	contrib/benchmarks/automerge-battery.sh \
	contrib/ci/classify-changes.sh \
	contrib/ci/go-package-affected.sh \
	contrib/lima/provision.sh \
	contrib/lima/sandbox.sh \
	contrib/merge-graphql-schema.sh \
	contrib/seed.sh \
	entrypoint.sh

DOCKER_BUILD_FLAGS?=
DOCKER_BUILD=	DOCKER_BUILDKIT=1 $(DOCKER) build $(DOCKER_BUILD_FLAGS)

DOCKER_COMPOSE=	$(DOCKER) compose -f compose.yaml $(DOCKER_COMPOSE_FLAGS)

PRB_VERSION=             $(shell cat cmd/prb/VERSION)
PROBOD_VERSION=          $(shell cat cmd/probod/VERSION)
PROBOD_BOOTSTRAP_VERSION=$(shell cat cmd/probod-bootstrap/VERSION)
PROBOCTL_VERSION=        $(shell cat cmd/proboctl/VERSION)
PROBO_AGENT_VERSION=     $(shell cat cmd/probo-agent/VERSION)

PRB_LDFLAGS=             -ldflags "-X 'main.version=$(PRB_VERSION)'"
PROBOD_LDFLAGS=          -ldflags "-X 'main.version=$(PROBOD_VERSION)' -X 'main.env=prod'"
PROBOD_BOOTSTRAP_LDFLAGS=-ldflags "-X 'main.version=$(PROBOD_BOOTSTRAP_VERSION)'"
PROBOCTL_LDFLAGS=        -ldflags "-X 'main.version=$(PROBOCTL_VERSION)'"
PROBO_AGENT_LDFLAGS=     -ldflags "-X 'main.version=$(PROBO_AGENT_VERSION)'"
PROBO_AGENT_GUI_LDFLAGS= -ldflags "-H windowsgui -X 'main.version=$(PROBO_AGENT_VERSION)'"

GCFLAGS=	-gcflags="-e"

CGO_ENABLED?=	0
GOOS?=

GO_BASE=	CGO_ENABLED=$(CGO_ENABLED) $(if $(GOOS),GOOS=$(GOOS)) go
GO_BUILD=	$(GO_BASE) build $(GCFLAGS)
GO_GENERATE=	$(GO_BASE) generate
GO_TEST=	$(GO_BASE) tool gotestsum -- $(TEST_FLAGS)
GO_VET=	$(GO_BASE) vet
GO_TOOL=	$(GO_BASE) tool

TEST_FLAGS?=	-race -cover -coverprofile=coverage.out
# CI sets this so ./pkg/automerge/... runs in .github/workflows/automerge.yaml.
# Spot reclaim SIGTERMs the main test job while that package is still running.
SKIP_AUTOMERGE?=
E2E_TEST_FLAGS?=
# Suites run with -p=1 because each starts probod on the same fixed ports.
E2E_PACKAGES ?= ./e2e/...

E2E_CONFIG ?= $(CURDIR)/e2e/console/testdata/config.yaml
E2E_COVER_DIR ?= $(CURDIR)/coverage/e2e
E2E_BINARY ?=
E2E_COVERAGE_BINARY ?= $(CURDIR)/bin/probod-coverage
E2E_CORE_COVER_PKGS ?= go.probo.inc/probo/pkg/coredata,go.probo.inc/probo/pkg/probo,go.probo.inc/probo/pkg/server/api/console/v1,go.probo.inc/probo/pkg/server/api/connect/v1,go.probo.inc/probo/pkg/server/api/complianceportal/v1,go.probo.inc/probo/pkg/server/api/mcp/v1,go.probo.inc/probo/pkg/accessreview,go.probo.inc/probo/pkg/agentexecution,go.probo.inc/probo/pkg/complianceportal/management,go.probo.inc/probo/pkg/complianceportal/visitor,go.probo.inc/probo/pkg/cookiebanner,go.probo.inc/probo/pkg/riskmanagement,go.probo.inc/probo/pkg/thirdparty,go.probo.inc/probo/pkg/webhook

DOCKER_REGISTRY=	artifact.probo.inc
DOCKER_PROXY=		$(DOCKER_REGISTRY)/dockerhub
DOCKER_BASE_DIGEST=	sha256:c4a8d5503dfb2a3eb8ab5f807da5bc69a85730fb49b5cfca2330194ebcc41c7b
DOCKER_BASE_IMAGE=	ubuntu:24.04@$(DOCKER_BASE_DIGEST)
# Harbor proxy resolves digest refs as library/<name>@sha256:..., not library/<name>:tag@sha256:...
DOCKER_PROXY_BASE_IMAGE=	$(DOCKER_PROXY)/library/ubuntu@$(DOCKER_BASE_DIGEST)
DOCKER_IMAGE_NAME=	$(DOCKER_REGISTRY)/probo/probo
HELM_CHART_OCI=		oci://$(DOCKER_REGISTRY)/probo
DOCKER_TAG_NAME?=	latest

GENERATED= pkg/server/api/connect/v1/schema/schema.go \
	pkg/server/api/connect/v1/types/types.go \
	pkg/server/api/console/v1/schema/schema.go \
	pkg/server/api/console/v1/types/types.go \
	pkg/server/api/complianceportal/v1/schema/schema.go \
	pkg/server/api/complianceportal/v1/types/types.go \
	pkg/server/api/mcp/v1/server/server.go \
	pkg/server/api/mcp/v1/types/types.go

EMBEDDED= apps/console/dist/index.html \
	apps/compliance-portal/dist/index.html \
	apps/employee-portal/dist/index.html \
	packages/emails/dist/.stamp

AUTOMERGE_REFERENCE_DIR=	pkg/automerge/internal/testsupport/reference
AUTOMERGE_REFERENCE_WASM=	$(AUTOMERGE_REFERENCE_DIR)/reference.wasm
AUTOMERGE_BATTERY_OUTPUT?=	/tmp/probo-automerge-battery.json
AUTOMERGE_BATTERY_FIXTURES?=	/tmp/probo-automerge-battery-fixtures

PROBOD_BIN_EXTRA_DEPS=
PROBOD_BIN=	bin/probod
PROBOD_SRC=	cmd/probod/main.go

PRB_BIN=	bin/prb
PRB_SRC=	cmd/prb/main.go

PROBOD_BOOTSTRAP_BIN=	bin/probod-bootstrap
PROBOD_BOOTSTRAP_SRC=	cmd/probod-bootstrap/main.go

PROBOCTL_BIN=	bin/proboctl
PROBOCTL_SRC=	cmd/proboctl/main.go

PROBO_AGENT_BIN=	bin/probo-agent
PROBO_AGENT_SRC=	./cmd/probo-agent
# Menu bar / tray enrollment is macOS and Windows; only macOS needs CGO.
PROBO_AGENT_TARGET_OS=	$(if $(GOOS),$(GOOS),$(shell $(GO) env GOOS))
PROBO_AGENT_BINS=	$(PROBO_AGENT_BIN)
PROBO_AGENT_CGO=	0
ifeq ($(PROBO_AGENT_TARGET_OS),darwin)
PROBO_AGENT_CGO=	1
endif
ifeq ($(PROBO_AGENT_TARGET_OS),windows)
PROBO_AGENT_GUI_BIN=	bin/probo-agentw
PROBO_AGENT_BINS+=	$(PROBO_AGENT_GUI_BIN)
endif

ifdef WITH_APPS
GENERATED += relay
EMBEDDED += \
	@probo/console \
	@probo/compliance-portal \
	@probo/employee-portal
endif

.PHONY: all
all: build

.PHONY: lint
lint: lint-go lint-js

.PHONY: lint-go
lint-go: vet go-fmt go-fix go-lint

.PHONY: lint-js
lint-js:
	$(NPM) run lint

.PHONY: lint-swift
lint-swift: swift-fmt swift-lint ## Lint Swift enroll-ui (format + SwiftLint)

.PHONY: swift-fmt
swift-fmt: ## Check Swift formatting with swift format
	@command -v $(SWIFTCMD) >/dev/null 2>&1 || { echo "error: '$(SWIFTCMD)' not found; install the Swift toolchain (Xcode on macOS)"; exit 1; }
	$(SWIFTCMD) format lint --configuration $(SWIFT_FORMAT_CONFIG) --strict --parallel $(swift_sources)

.PHONY: swift-lint
swift-lint: ## Lint Swift with SwiftLint
	@command -v $(SWIFTLINTCMD) >/dev/null 2>&1 || { echo "error: '$(SWIFTLINTCMD)' not found; install SwiftLint (e.g. brew install swiftlint)"; exit 1; }
	$(SWIFTLINTCMD) lint --strict --config $(SWIFTLINT_CONFIG) --cache-path .cache/swiftlint

.PHONY: lint-shell
lint-shell: ## Lint first-party shell scripts (shfmt + shellcheck)
	@if [ -z "$(SHELL_SCRIPTS)" ]; then \
		echo "error: no shell scripts found"; \
		exit 1; \
	fi
	$(SHFMTCMD) -d $(SHFMTFLAGS) $(SHELL_SCRIPTS)
	$(SHELLCHECKCMD) $(SHELL_SCRIPTS)

.PHONY: vet
vet: generate embed
	$(GO_VET) ./...

.PHONY: go-fmt
go-fmt:
	@output="$$(gofmt -l apps cmd packages pkg e2e)"; \
	if [ -n "$$output" ]; then \
		echo "error: 'gofmt' found unformatted files:"; \
		echo "$$output"; \
		exit 1; \
	fi

.PHONY: go-fix
go-fix: generate embed
	@output="$$($(GO_BASE) fix -diff -omitzero=false ./apps/... ./cmd/... ./packages/... ./pkg/... ./e2e/...)"; \
	if [ -n "$$output" ]; then \
		echo "error: 'go fix' suggests changes; please apply them"; \
		echo "$$output"; \
		exit 1; \
	fi

.PHONY: go-lint
go-lint: generate
	$(GOLINTCMD) run ./...

ifeq ($(SKIP_AUTOMERGE),1)
TEST_LIST_FILTER = | grep -v '/pkg/automerge'
endif

.PHONY: test
test: generate
test: CGO_ENABLED=1
test: ## Run tests with race detection and coverage (usage: make test [MODULE=./pkg/some/module] [SKIP_AUTOMERGE=1])
	$(GO_TEST) $(if $(MODULE),$(MODULE),$(shell $(GO) list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./... | awk 'NF && !/\/e2e\//' $(TEST_LIST_FILTER)))

.PHONY: test-verbose
test-verbose: TEST_FLAGS+=-v
test-verbose: test ## Run tests with verbose output

.PHONY: test-short
test-short: TEST_FLAGS+=-short
test-short: test ## Run short tests only

.PHONY: generate-automerge-official-fixtures
generate-automerge-official-fixtures: ## Build official Automerge benchmark documents for the Go suite
	rm -rf $(AUTOMERGE_BATTERY_FIXTURES)
	if ! rustup run $(RUST_TOOLCHAIN) rustc --version >/dev/null 2>&1; then \
		rustup toolchain install $(RUST_TOOLCHAIN) --profile minimal; \
	fi
	$(CARGO) +$(RUST_TOOLCHAIN) run --release --locked \
		--manifest-path contrib/benchmarks/automerge-native/official-fixtures/Cargo.toml \
		-- $(AUTOMERGE_BATTERY_FIXTURES)

.PHONY: test-automerge
test-automerge: generate-automerge-official-fixtures
test-automerge: CGO_ENABLED=1
test-automerge: ## Run the full Automerge suite, including the JS oracle and official fixtures
	AUTOMERGE_JS_ORACLE=$(CURDIR)/packages/automerge-conformance/oracle.mjs \
	AUTOMERGE_REPO_INTEROP_CLIENT=$(CURDIR)/packages/automerge-conformance/collaboration-interop-client.mjs \
	AUTOMERGE_OFFICIAL_BATTERY_FIXTURES=$(AUTOMERGE_BATTERY_FIXTURES) \
		$(GO_TEST) ./pkg/automerge/...

.PHONY: test-js
test-js: relay ## Run frontend unit tests (vitest) across workspaces
	$(NPM) run test

.PHONY: test-automerge-conformance
test-automerge-conformance: ## Test Go binary compatibility with official Automerge JS
	AUTOMERGE_JS_ORACLE=$(CURDIR)/packages/automerge-conformance/oracle.mjs \
		$(GO_BASE) test -count=1 ./pkg/automerge

.PHONY: generate-prosemirror-parity
generate-prosemirror-parity: ## Regenerate the ProseMirror render parity fixture from @automerge/prosemirror
	GEN_PROSEMIRROR_PARITY=1 $(NPX) vitest run \
		--root packages/ui src/RichEditor/prosemirrorRenderParity.test.ts

.PHONY: audit-automerge-parity
audit-automerge-parity: test-automerge-conformance
audit-automerge-parity: ## Require every pinned upstream Automerge test to be mapped
	AUTOMERGE_REQUIRE_FULL_PARITY=1 \
		$(GO_BASE) test -count=1 -run '^TestUpstreamParityManifest$$' ./pkg/automerge

.PHONY: audit-automerge-interop
audit-automerge-interop: test-automerge-conformance
audit-automerge-interop: ## Require complete Rust/JS wire and state interoperability
	AUTOMERGE_REQUIRE_FULL_INTEROP=1 \
		$(GO_BASE) test -count=1 -run '^TestUpstreamParityManifest$$' ./pkg/automerge

.PHONY: benchmark-automerge
benchmark-automerge: ## Benchmark Go and Rust/WASM Automerge implementations
	$(GO_BASE) test -run '^$$' -bench . -benchmem ./pkg/automerge

.PHONY: benchmark-automerge-native
benchmark-automerge-native: ## Compare optimized native Go and native Rust
	$(NODE) contrib/benchmarks/automerge-native/compare.mjs

.PHONY: benchmark-automerge-gate
benchmark-automerge-gate: ## Enforce portable Automerge Go/Rust ratio gates
	$(NODE) contrib/benchmarks/automerge-native/compare.mjs \
		--baseline pkg/automerge/testdata/benchmark-baseline.json

.PHONY: benchmark-automerge-official
benchmark-automerge-official: ## Run the pinned official Automerge fast benchmark battery
	@mkdir -p $(dir $(AUTOMERGE_BATTERY_OUTPUT))
	contrib/benchmarks/automerge-battery.sh run \
		--tier fast \
		--output $(AUTOMERGE_BATTERY_OUTPUT)

.PHONY: list-automerge-official-benchmarks
list-automerge-official-benchmarks: ## List the pinned official Automerge benchmark battery
	contrib/benchmarks/automerge-battery.sh list --tier all

.PHONY: test-automerge-official-fixtures
test-automerge-official-fixtures: generate-automerge-official-fixtures
test-automerge-official-fixtures: ## Replay official benchmark-battery documents through Rust and Go
	AUTOMERGE_OFFICIAL_BATTERY_FIXTURES=$(AUTOMERGE_BATTERY_FIXTURES) \
		$(GO_BASE) test -count=1 -run '^TestOfficialBenchmarkBatteryFixtures$$' \
		./pkg/automerge

.PHONY: generate-automerge-collaboration-fixtures
generate-automerge-collaboration-fixtures: ## Regenerate automerge-repo protocol fixtures from the pinned JS packages
	$(NODE) packages/automerge-conformance/generate-collaboration-fixtures.mjs

.PHONY: test-automerge-repo-interop
test-automerge-repo-interop: ## Sync a real automerge-repo JS client against the Go gateway
	AUTOMERGE_REPO_INTEROP_CLIENT=$(CURDIR)/packages/automerge-conformance/collaboration-interop-client.mjs \
		$(GO_BASE) test -count=1 -run '^TestInterop_' ./pkg/automerge/collaboration

.PHONY: benchmark-prosemirror
benchmark-prosemirror: ## Benchmark Go rendering and the frontend ProseMirror bridge
	$(GO_BASE) test -run '^$$' -bench '^BenchmarkRender$$' -benchmem \
		./pkg/automerge/prosemirror
	$(NPX) vitest bench --run --root packages/ui \
		src/RichEditor/prosemirrorBridge.bench.ts

.PHONY: fuzz-automerge
fuzz-automerge: ## Fuzz Automerge public, wire, sync, and projection surfaces
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzLoad$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzCoreOperations$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzDecode$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge/internal/core
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzParseSyncMessage$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge/internal/core
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzRender$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge/prosemirror
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzDecodePresence$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge/collaboration
	$(GO_BASE) test -run '^$$' -fuzz '^FuzzDecodeMessage$$' -fuzztime=$(AUTOMERGE_FUZZ_TIME) ./pkg/automerge/collaboration

.PHONY: coverage-report
coverage-report: test ## Generate HTML coverage report
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: test-bench
test-bench: TEST_FLAGS+=-bench=.
test-bench: test ## Run benchmark tests

.PHONY: test-e2e
test-e2e: $(PROBOD_BIN) bin/prb ## Run all e2e tests
	$(MAKE) test-e2e-run E2E_BINARY=$(E2E_BINARY)

.PHONY: test-e2e-run
test-e2e-run: CGO_ENABLED=1
test-e2e-run:
	PROBO_E2E_BINARY=$(or $(E2E_BINARY),$(CURDIR)/$(PROBOD_BIN)) \
	PROBO_E2E_PRB=$(CURDIR)/$(PRB_BIN) \
	PROBO_E2E_CONFIG=$(E2E_CONFIG) \
	GOTESTSUM_FORMAT=testname $(GO_BASE) tool gotestsum -- -p=1 $(E2E_TEST_FLAGS) -count=1 $(E2E_PACKAGES)

.PHONY: test-e2e-compile
test-e2e-compile: CGO_ENABLED=1
test-e2e-compile:
	@dir="$$(mktemp -d)" && \
	trap 'rm -rf "$$dir"' EXIT && \
	$(GO_BASE) test -c -o "$$dir/" $(E2E_PACKAGES)

.PHONY: bin/probod-coverage
bin/probod-coverage: CGO_ENABLED=0
bin/probod-coverage: generate embed
	$(GO_BUILD) $(PROBOD_LDFLAGS) -cover -covermode=atomic -o $@ $(PROBOD_SRC)

.PHONY: test-e2e-coverage
test-e2e-coverage: bin/probod-coverage bin/prb ## Run e2e tests with coverage
	$(MAKE) test-e2e-coverage-run E2E_BINARY=$(E2E_BINARY)

.PHONY: test-e2e-coverage-run
test-e2e-coverage-run: CGO_ENABLED=1
test-e2e-coverage-run:
	@$(RM) -rf $(E2E_COVER_DIR) && $(MKDIR) -p $(E2E_COVER_DIR)
	PROBO_E2E_BINARY=$(or $(E2E_BINARY),$(E2E_COVERAGE_BINARY)) \
	PROBO_E2E_PRB=$(CURDIR)/$(PRB_BIN) \
	PROBO_E2E_COVERDIR=$(E2E_COVER_DIR) \
	PROBO_E2E_CONFIG=$(E2E_CONFIG) \
	GOTESTSUM_FORMAT=testname $(GO_BASE) tool gotestsum -- -p=1 $(E2E_TEST_FLAGS) -count=1 $(E2E_PACKAGES)
	$(GO) tool covdata textfmt -i=$(E2E_COVER_DIR) -o=coverage-e2e.out
	$(GO) tool covdata textfmt -i=$(E2E_COVER_DIR) -pkg=$(E2E_CORE_COVER_PKGS) -o=coverage-e2e-core.out
	$(GO) tool covdata percent -i=$(E2E_COVER_DIR) > coverage-e2e-packages.txt
	$(GO) tool cover -func=coverage-e2e.out > coverage-e2e.txt
	$(GO) tool cover -func=coverage-e2e-core.out > coverage-e2e-core.txt
	$(GO) tool cover -html=coverage-e2e.out -o=coverage-e2e.html
	$(GO) tool cover -html=coverage-e2e-core.out -o=coverage-e2e-core.html
	$(CAT) coverage-e2e.txt
	$(CAT) coverage-e2e-core.txt

.PHONY: coverage-combined
coverage-combined: coverage-report test-e2e-coverage ## Generate combined coverage report (unit + e2e)
	@$(CAT) coverage.out > coverage-combined.out
	@$(TAIL) -n +2 coverage-e2e.out >> coverage-combined.out
	$(GO) tool cover -html=coverage-combined.out -o=coverage-combined.html

.PHONY: build
build: $(PROBOD_BIN) bin/prb bin/probod-bootstrap bin/proboctl $(PROBO_AGENT_BINS)

CFG_DEV_OAUTH2_KEY       = cfg/.dev-oauth2-signing-key.pem
CFG_DEV_IDENTITY_FEDERATION_KEY   = cfg/.dev-identity-federation-signing-key.pem
CFG_DEV_ACME_ACCOUNT_KEY = cfg/.dev-acme-account-key.pem
DEV_ENV                  = .env

.PHONY: dev-config
dev-config: cfg/dev.yaml ## Generate cfg/dev.yaml via probod-bootstrap (picks up edits to .env)

$(CFG_DEV_OAUTH2_KEY):
	@$(MKDIR) $(@D)
	$(OPENSSL) genrsa -out $@ 2048

# The identity federation issuer signs with its own key so that rotating the OAuth2 key
# cannot break customer cloud access.
$(CFG_DEV_IDENTITY_FEDERATION_KEY):
	@$(MKDIR) $(@D)
	$(OPENSSL) genrsa -out $@ 2048

# Stable ACME account key for local step-ca. Without this, each probod restart
# registers a new account and orphaned in-flight orders return 401 unauthorized.
$(CFG_DEV_ACME_ACCOUNT_KEY):
	@$(MKDIR) $(@D)
	$(OPENSSL) ecparam -name prime256v1 -genkey -noout -out $@

# Connect @rateLimit and HTTP route groups are 10 requests per 60 seconds
# when unset. The dev budget is the largest limit YAML stores exactly
# (2^53-1) and the largest window, in seconds, that fits in a time.Duration.
cfg/dev.yaml: bin/probod-bootstrap $(CFG_DEV_OAUTH2_KEY) $(CFG_DEV_IDENTITY_FEDERATION_KEY) $(CFG_DEV_ACME_ACCOUNT_KEY) compose/step-ca/certs/root_ca.crt $(wildcard $(DEV_ENV))
	@$(MKDIR) $(@D)
	set -a; \
	PROBOD_BASE_URL=http://localhost:8080; \
	PROBOD_API_ADDR=:8080; \
	PROBOD_ENCRYPTION_KEY="AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="; \
	PROBOD_AUTH_COOKIE_NAME=SSID; \
	PROBOD_AUTH_COOKIE_DOMAIN=localhost; \
	PROBOD_AUTH_COOKIE_SECRET="this-is-a-secure-secret-for-cookie-signing-at-least-32-bytes"; \
	PROBOD_AUTH_PASSWORD_PEPPER="this-is-a-secure-pepper-for-password-hashing-at-least-32-bytes"; \
	PROBOD_AUTH_COOKIE_SECURE=false; \
	PROBOD_OAUTH2_SERVER_SIGNING_KEY="$$($(CAT) $(CFG_DEV_OAUTH2_KEY))"; \
	PROBOD_IDENTITY_FEDERATION_ENABLED=true; \
	PROBOD_IDENTITY_FEDERATION_SIGNING_KEY="$$($(CAT) $(CFG_DEV_IDENTITY_FEDERATION_KEY))"; \
	PROBOD_API_CORS_ALLOWED_ORIGINS="http://localhost:8080,http://localhost:5173,http://localhost:5174,http://localhost:5175"; \
	PROBOD_API_RATE_LIMIT='{"default":{"limit":9007199254740991,"window":9223372036}}'; \
	PROBOD_API_GRAPHQL_RATE_LIMIT='{"default":{"limit":9007199254740991,"window":9223372036}}'; \
	PROBOD_PG_ADDR=localhost:5432; \
	PROBOD_PG_USERNAME=postgres; \
	PROBOD_PG_PASSWORD=postgres; \
	PROBOD_PG_DATABASE=probod; \
	PROBOD_TRUST_CENTER_HTTP_ADDR=:10080; \
	PROBOD_TRUST_CENTER_HTTPS_ADDR=:443; \
	PROBOD_TRUST_CENTER_BASE_DOMAIN=probopage.localhost; \
	PROBOD_TRUST_CENTER_TLS_MODE=direct; \
	PROBOD_AWS_REGION=us-east-1; \
	PROBOD_AWS_BUCKET=probod; \
	PROBOD_AWS_ACCESS_KEY_ID=probod; \
	PROBOD_AWS_SECRET_ACCESS_KEY=thisisnotasecret; \
	PROBOD_AWS_ENDPOINT=http://127.0.0.1:8333; \
	PROBOD_SMTP_ADDR=localhost:1025; \
	PROBOD_MAILER_SENDER_EMAIL=no-reply@notification.getprobo.com; \
	PROBOD_MAILER_SENDER_NAME=Probo; \
	PROBOD_OPENAI_API_KEY=thisisnotasecret; \
	PROBOD_AGENT_THIRD_PARTY_VETTER_PROVIDER=openai; \
	PROBOD_AGENT_THIRD_PARTY_VETTER_MODEL_NAME=gpt-6.2-sol; \
	PROBOD_CHROME_DP_ADDR=localhost:9222; \
	PROBOD_TRACING_ENABLED=false; \
	PROBOD_ACME_DIRECTORY=https://localhost:9000/acme/acme/directory; \
	PROBOD_ACME_EMAIL=admin@probo.com; \
	PROBOD_ACME_KEY_TYPE=EC256; \
	PROBOD_ACME_ACCOUNT_KEY="$$($(CAT) $(CFG_DEV_ACME_ACCOUNT_KEY))"; \
	PROBOD_ACME_ROOT_CA="$$($(CAT) compose/step-ca/certs/root_ca.crt)"; \
	if [ -f $(DEV_ENV) ]; then . $(DEV_ENV); fi; \
	set +a; \
	./bin/probod-bootstrap -output $@

.PHONY: sbom-docker
sbom-docker: docker-build
	$(SYFT) docker:$(DOCKER_IMAGE_NAME):$(DOCKER_TAG_NAME) -o cyclonedx-json \
		--source-name "$(DOCKER_IMAGE_NAME)" \
		--source-version "$(DOCKER_TAG_NAME)" \
		> sbom-docker.json

.PHONY: sbom
sbom:
	$(SYFT) dir:. -o cyclonedx-json \
		--source-name "probo" \
		--source-version "$(PROBOD_VERSION)" \
		> sbom.json

.PHONY: scan-sbom
scan-sbom: sbom
	$(GRYPE) sbom:sbom.json --config .grype.yaml --fail-on high

.PHONY: scan-sbom-docker
scan-sbom-docker: sbom-docker
	$(GRYPE) sbom:sbom-docker.json --config .grype.yaml --fail-on high

.PHONY: scan-docker
scan-docker: docker-build
	$(GRYPE) docker:$(DOCKER_IMAGE_NAME):$(DOCKER_TAG_NAME) --config .grype.yaml --fail-on high

.PHONY: scan
scan: scan-sbom scan-sbom-docker scan-docker

.PHONY: scan-license
scan-license: ## Check dependencies licenses compliance
	$(TRIVY) fs --license-full --scanners license --ignorefile .trivyignore.yaml --severity UNKNOWN,HIGH,CRITICAL --exit-code 1 .

.PHONY: docker-build
docker-build:
	$(DOCKER_BUILD) --tag $(DOCKER_IMAGE_NAME):$(DOCKER_TAG_NAME) --file Dockerfile .

.PHONY: $(PROBOD_BIN)
$(PROBOD_BIN): generate embed
	$(GO_BUILD) $(PROBOD_LDFLAGS) -o $(PROBOD_BIN) $(PROBOD_SRC)

.PHONY: bin/prb
bin/prb:
	$(GO_BUILD) $(PRB_LDFLAGS) -o $(PRB_BIN) $(PRB_SRC)

.PHONY: $(PROBOD_BOOTSTRAP_BIN)
$(PROBOD_BOOTSTRAP_BIN):
	$(GO_BUILD) $(PROBOD_BOOTSTRAP_LDFLAGS) -o $(PROBOD_BOOTSTRAP_BIN) $(PROBOD_BOOTSTRAP_SRC)

.PHONY: bin/proboctl
bin/proboctl:
	$(GO_BUILD) $(PROBOCTL_LDFLAGS) -o $(PROBOCTL_BIN) $(PROBOCTL_SRC)

.PHONY: $(PROBO_AGENT_BIN)
$(PROBO_AGENT_BIN): CGO_ENABLED=$(PROBO_AGENT_CGO)
$(PROBO_AGENT_BIN):
	$(GO_BUILD) $(PROBO_AGENT_LDFLAGS) -o $(PROBO_AGENT_BIN) $(PROBO_AGENT_SRC)

ifneq ($(PROBO_AGENT_GUI_BIN),)
.PHONY: $(PROBO_AGENT_GUI_BIN)
$(PROBO_AGENT_GUI_BIN): CGO_ENABLED=0
$(PROBO_AGENT_GUI_BIN):
	$(GO_BUILD) $(PROBO_AGENT_GUI_LDFLAGS) -o $(PROBO_AGENT_GUI_BIN) $(PROBO_AGENT_SRC)
endif

# Directories are included so that deleting a source triggers a rebuild.
EMAIL_SOURCES = $(shell find packages/emails/src packages/emails/templates packages/emails/scripts) \
	packages/emails/package.json \
	packages/emails/tsconfig.json \
	packages/tsconfig/base.json \
	package-lock.json

# dist itself is a prerequisite so that deleting an output triggers a rebuild.
packages/emails/dist/.stamp: $(EMAIL_SOURCES) packages/emails/dist
	$(RM) -rf $(@D)
	$(NPM) --workspace @probo/emails run build
	touch $@

packages/emails/dist:
	$(MKDIR) $@

RELAY_SCHEMAS = \
	pkg/server/api/connect/v1/schema.graphql \
	pkg/server/api/console/v1/schema.graphql \
	pkg/server/api/complianceportal/v1/schema.graphql

.PHONY: relay
relay: $(RELAY_SCHEMAS)
	$(NPM) run relay

MERGE_GRAPHQL = contrib/merge-graphql-schema.sh

CONNECT_GQL = $(wildcard pkg/server/api/connect/v1/graphql/*.graphql)
CONSOLE_GQL = $(wildcard pkg/server/api/console/v1/graphql/*.graphql)
COMPLIANCEPORTAL_GQL = $(wildcard pkg/server/api/complianceportal/v1/graphql/*.graphql)

pkg/server/api/connect/v1/schema.graphql: pkg/server/api/connect/v1/graphql $(CONNECT_GQL) $(MERGE_GRAPHQL)
	$(MERGE_GRAPHQL) $@ pkg/server/api/connect/v1/graphql

pkg/server/api/console/v1/schema.graphql: pkg/server/api/console/v1/graphql $(CONSOLE_GQL) $(MERGE_GRAPHQL)
	$(MERGE_GRAPHQL) $@ pkg/server/api/console/v1/graphql

pkg/server/api/complianceportal/v1/schema.graphql: pkg/server/api/complianceportal/v1/graphql $(COMPLIANCEPORTAL_GQL) $(MERGE_GRAPHQL)
	$(MERGE_GRAPHQL) $@ pkg/server/api/complianceportal/v1/graphql

.PHONY: @probo/console
@probo/console: NODE_ENV=production
@probo/console: relay
	$(NPM) --workspace $@ run check
	$(NPM) --workspace $@ run build

.PHONY: @probo/compliance-portal
@probo/compliance-portal: NODE_ENV=production
@probo/compliance-portal: relay
	$(NPM) --workspace $@ run check
	$(NPM) --workspace $@ run build

.PHONY: @probo/employee-portal
@probo/employee-portal: NODE_ENV=production
@probo/employee-portal: relay
	$(NPM) --workspace $@ run check
	$(NPM) --workspace $@ run build

.PHONY: generate
generate: $(GENERATED)

.PHONY: generate-automerge-reference
generate-automerge-reference: ## Rebuild the internal Automerge WASM test oracle
	cd $(AUTOMERGE_REFERENCE_DIR)/wasm && \
		CARGO_TARGET_DIR=target $(CARGO) +$(RUST_TOOLCHAIN) build --locked --release --target wasm32-wasip1
	$(CP) $(AUTOMERGE_REFERENCE_DIR)/wasm/target/wasm32-wasip1/release/probo_automerge_reference.wasm $(AUTOMERGE_REFERENCE_WASM)
	cd $(AUTOMERGE_REFERENCE_DIR) && $(SHA256SUM) reference.wasm > reference.wasm.sha256

.PHONY: audit-automerge-reference
audit-automerge-reference: ## Audit Automerge Rust advisories, licenses, bans, and sources
	cd $(AUTOMERGE_REFERENCE_DIR)/wasm && \
		$(CARGO) +$(RUST_TOOLCHAIN) deny check

.PHONY: embed
embed: $(EMBEDDED)

pkg/server/api/connect/v1/schema/schema.go \
pkg/server/api/connect/v1/types/types.go: pkg/server/api/connect/v1/gqlgen.yaml pkg/server/api/connect/v1/graphql $(CONNECT_GQL)
	$(GO_GENERATE) ./pkg/server/api/connect/v1

# One recipe for both outputs. Two parallel gqlgen runs race in
# Rewriter.getSource and can write a resolver that does not parse.
pkg/server/api/console/v1/schema/schema.go \
pkg/server/api/console/v1/types/types.go &: pkg/server/api/console/v1/gqlgen.yaml pkg/server/api/console/v1/graphql $(CONSOLE_GQL) | pkg/server/api/connect/v1/types/types.go apps/console/dist/index.html
	$(GO_GENERATE) ./pkg/server/api/console/v1

pkg/server/api/complianceportal/v1/schema/schema.go \
pkg/server/api/complianceportal/v1/types/types.go: pkg/server/api/complianceportal/v1/gqlgen.yaml pkg/server/api/complianceportal/v1/graphql $(COMPLIANCEPORTAL_GQL) | pkg/server/api/console/v1/types/types.go pkg/server/api/mcp/v1/types/types.go apps/compliance-portal/dist/index.html
	$(GO_GENERATE) ./pkg/server/api/complianceportal/v1

pkg/server/api/mcp/v1/server/server.go \
pkg/server/api/mcp/v1/types/types.go: pkg/server/api/mcp/v1/specification.yaml pkg/server/api/mcp/v1/mcpgen.yaml
	$(GO_GENERATE) ./pkg/server/api/mcp/v1

.PHONY: genmodels
genmodels: ## Refresh LLM model registry from OpenRouter
	$(GO_GENERATE) ./pkg/llm

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: fix
fix: fix-go ## Auto-fix Go code

.PHONY: fix-go
fix-go: generate embed ## Auto-fix Go code (format, go fix, lint --fix)
	gofmt -w apps cmd packages pkg e2e
	$(GO_BASE) fix -omitzero=false ./apps/... ./cmd/... ./packages/... ./pkg/... ./e2e/...
	$(GOLINTCMD) run --fix ./...

.PHONY: fmt
fmt: fmt-go ## Format Go code

.PHONY: fmt-go
fmt-go: ## Format Go code
	go fmt ./...

.PHONY: fmt-swift
fmt-swift: ## Format Swift enroll-ui sources
	@command -v $(SWIFTCMD) >/dev/null 2>&1 || { echo "error: '$(SWIFTCMD)' not found; install the Swift toolchain (Xcode on macOS)"; exit 1; }
	$(SWIFTCMD) format --configuration $(SWIFT_FORMAT_CONFIG) --in-place --parallel $(swift_sources)
	@if command -v $(SWIFTLINTCMD) >/dev/null 2>&1; then \
		$(SWIFTLINTCMD) lint --fix --config $(SWIFTLINT_CONFIG) --cache-path .cache/swiftlint; \
	fi

.PHONY: fmt-shell
fmt-shell: ## Format first-party shell scripts with shfmt
	@if [ -z "$(SHELL_SCRIPTS)" ]; then \
		echo "error: no shell scripts found"; \
		exit 1; \
	fi
	$(SHFMTCMD) -w $(SHFMTFLAGS) $(SHELL_SCRIPTS)

.PHONY: clean
clean: ## Clean the project (node_modules and build artifacts)
	$(RM) -rf bin/*
	$(RM) -rf node_modules
	$(RM) -rf apps/{console,compliance-portal,employee-portal}/{dist,node_modules}
	$(RM) -rf packages/emails/{dist,node_modules}
	$(RM) -rf sbom-docker.json sbom.json
	$(RM) -rf coverage.out coverage.html coverage-e2e.out coverage-e2e.txt coverage-e2e.html coverage-e2e-core.out coverage-e2e-core.txt coverage-e2e-core.html coverage-e2e-packages.txt coverage-combined.out coverage-combined.html
	$(RM) -rf coverage/
	$(RM) -rf compose/keycloak/certs/cert.pem compose/keycloak/certs/private-key.pem compose/keycloak/probo-realm.json
	$(RM) -f pkg/server/api/connect/v1/schema/schema.go pkg/server/api/connect/v1/types/types.go
	$(RM) -f pkg/server/api/console/v1/schema/schema.go pkg/server/api/console/v1/types/types.go
	$(RM) -f pkg/server/api/complianceportal/v1/schema/schema.go pkg/server/api/complianceportal/v1/types/types.go
	$(RM) -f pkg/server/api/mcp/v1/server/server.go pkg/server/api/mcp/v1/types/types.go
	$(RM) -f $(RELAY_SCHEMAS)
	$(RM) -f pkg/llm/registry_gen.go
	find apps -type d -name __generated__ -exec $(RM) -rf {} +

.PHONY: stack-up
stack-up: compose/step-ca/certs/root_ca.crt compose/keycloak/probo-realm.json ## Start the docker stack as a deamon
	$(DOCKER_COMPOSE) up -d

.PHONY: stack-down
stack-down: ## Stop the docker stack
	$(DOCKER_COMPOSE) down

.PHONY: stack-ps
stack-ps: ## List the docker stack containers
	$(DOCKER_COMPOSE) ps

.PHONY: psql
psql: ## Open a psql shell to the postgres container
	$(DOCKER_COMPOSE) exec postgres psql -U probod -d probod

compose/step-ca/certs/root_ca.crt:
	# step-ca runs as UID 1000 and creates 0700 dirs. On Linux CI the host
	# user cannot traverse them, so `-f` never sees root_ca.crt and a host
	# chmod cannot fix ownership. Open perms from inside the container.
	@$(MKDIR) compose/step-ca
	@chmod a+rwx compose/step-ca
	$(DOCKER_COMPOSE) up -d acme-http-01-proxy step-ca
	@i=0; \
	while [ ! -f $@ ] && [ $$i -lt 60 ]; do \
		$(DOCKER_COMPOSE) exec -T -u 0 step-ca chmod -R a+rX /home/step 2>/dev/null || true; \
		sleep 1; \
		i=$$((i + 1)); \
	done
	@test -f $@ || ($(DOCKER_COMPOSE) logs step-ca >&2; echo "step-ca root CA not ready" >&2; exit 1)
	@$(DOCKER_COMPOSE) exec -T -u 0 step-ca chmod -R a+rX /home/step

compose/keycloak/certs/cert.pem:
	$(MKDIR) ./compose/keycloak/certs
	$(OPENSSL) req -x509 -newkey rsa:2048 -keyout compose/keycloak/certs/private-key.pem -out compose/keycloak/certs/cert.pem -days 3650 -nodes -subj "/CN=keycloak-saml-signing"

compose/keycloak/probo-realm.json: compose/keycloak/probo-realm.json.tmpl compose/keycloak/certs/cert.pem
	$(SED) \
	-e "s|CERTIFICATE_PLACEHOLDER|$$(awk 'NR==1 {printf "%s", $$0; next} {printf "\\\\n%s", $$0}' compose/keycloak/certs/cert.pem)|g" \
	-e "s|PRIVATE_KEY_PLACEHOLDER|$$(awk 'NR==1 {printf "%s", $$0; next} {printf "\\\\n%s", $$0}' compose/keycloak/certs/private-key.pem)|g" \
	$@.tmpl > $@

apps/console/dist/index.html apps/compliance-portal/dist/index.html apps/employee-portal/dist/index.html:
	$(MKDIR) $(dir $@)
	$(ECHO) dev-server > $@


.PHONY: sandbox-create
sandbox-create: ## Create a Lima sandbox VM for this worktree
	./contrib/lima/sandbox.sh create

.PHONY: sandbox-start
sandbox-start: ## Start the Lima sandbox VM
	./contrib/lima/sandbox.sh start

.PHONY: sandbox-boot-logs
sandbox-boot-logs: ## Show the Lima sandbox VM boot logs
	./contrib/lima/sandbox.sh boot-logs

.PHONY: sandbox-stop
sandbox-stop: ## Stop (hibernate) the Lima sandbox VM
	./contrib/lima/sandbox.sh stop

.PHONY: sandbox-delete
sandbox-delete: ## Delete the Lima sandbox VM
	./contrib/lima/sandbox.sh delete

.PHONY: sandbox-ssh
sandbox-ssh: ## Open a shell in the Lima sandbox VM
	./contrib/lima/sandbox.sh ssh

.PHONY: sandbox-status
sandbox-status: ## Show Lima sandbox VM status and IP
	./contrib/lima/sandbox.sh status

.PHONY: deadcode
deadcode:
	$(GO_TOOL) deadcode ./... | grep -v "With" | grep -v "UnmarshalBigIntScalar" | grep -v "^e2e/"
