# Changelog

All notable changes to `probod-bootstrap` will be documented in this file.

## Unreleased

### Added

- `probod-bootstrap exec [-format yaml|json] -- <command> [args...]` builds
  the configuration in memory, starts the command with `-cfg-stdin`, and
  writes the marshaled config to the child's stdin. File generation remains
  the default. The child environment drops `PROBOD_*` after bootstrap has
  resolved those values.

## [0.7.1] - 2026-12-30

### Added

- `PROBOD_BEDROCK_ENABLED=true` registers Amazon Bedrock using the
  server's AWS identity. Set `PROBOD_BEDROCK_REGION` to override
  `PROBOD_AWS_REGION` and `PROBOD_BEDROCK_ENDPOINT` for a regional
  Bedrock Runtime VPC endpoint
- Set a model when an agent overrides the default provider. A Bedrock
  default requires `PROBOD_AGENT_DEFAULT_MODEL_NAME`

## [0.6.1] - 2026-12-16

### Fixed

- Built with Go 1.27.5 (up from 1.27.4) to pick up the standard-library
  security fixes in `net/http`, `mime`, `mime/multipart`,
  `encoding/json`, and `encoding/json/v2` (CVE-2026-97044,
  CVE-2026-97047, CVE-2026-97048, CVE-2026-97049, and CVE-2026-97053)
- Updated `golang.org/x/net` to v0.64.0 to fix CVE-2026-97044 (unbounded
  Unicode hostname conversion) and CVE-2026-97047 (unbounded HTTP trailers
  from a backend)

## [0.6.0] - 2026-12-09

### Added

- `PROBOD_API_RATE_LIMIT` writes `api.rate-limit`. It uses the same
  shape as `PROBOD_API_GRAPHQL_RATE_LIMIT`. A `magic-link` entry is
  one budget for send, open, and verify together. Without that entry,
  the group uses `default`. When neither is set, the group allows 10
  requests per 60 seconds per client IP

## [0.5.1] - 2026-12-08

### Fixed

- The release build no longer fails when the email templates are not
  built. The binary no longer links the email template package it never
  used, which also makes it smaller

## [0.5.0] - 2026-12-08

### Added

- `PROBOD_TRACING_ENABLED=false` writes `unit.tracing.enabled: false`,
  which keeps the OTLP exporter from starting. Inbound W3C trace ids
  still reach the logs. The default is true, so an unset variable
  leaves tracing on. An empty `PROBOD_TRACING_ADDR` does not turn it off

## [0.4.4] - 2026-11-20

### Fixed

- Built with Go 1.27.4 (up from 1.27.3) to pick up the standard-library
  security fix in `net/http` (CVE-2026-97054)

## [0.4.3] - 2026-10-21

### Fixed

- Built with Go 1.27.3 (up from 1.27.2) to pick up the standard-library
  security fix in `crypto/x509` (CVE-2026-111943)

## [0.4.2] - 2026-09-03

### Fixed

- Bumped golang.org/x/crypto to 0.56.0, addressing denial-of-service on
  deadlocked SSH channels (CVE-2026-78662, CVE-2026-56855)

## [0.4.1] - 2026-07-01

### Changed

- String configuration defaults now defer to `probod`'s built-in values when the corresponding environment variable is unset

## [0.4.0] - 2026-06-30

### Added

- `--format` flag: pass `--format json` to emit the resolved configuration as JSON instead of YAML

### Fixed

- Empty-valued env vars are now omitted from the generated configuration file

## [0.3.0] - 2026-06-30

### Added

- AWS Systems Manager Parameter Store resolution: env values prefixed with `awsps://<parameter-name>` are fetched at startup using the standard AWS SDK credential chain and cached per run
- Secrets Manager prefix `awssm://<secret-id>` as an explicit alias alongside the existing `aws://<secret-id>` prefix

## [0.2.0] - 2026-06-24

### Breaking Changes

- **All bootstrap env vars are now prefixed with `PROBOD_`** (e.g. `AUTH_COOKIE_SECRET` → `PROBOD_AUTH_COOKIE_SECRET`). Deployments must rename every bootstrap env var before upgrading.

### Added

- AWS Secrets Manager resolution: env values prefixed with `aws://<secret-id>` are fetched at startup using the standard AWS SDK credential chain and cached per run

## [0.1.2] - 2026-06-11

### Changed

- Support email updated to hello@probo.com

## [0.1.1] - 2026-05-08

### Fixed

- Fix builder tracing address default port

### Security

- Upgrade go to 1.26.3

## [0.1.0] - 2026-04-27

### Added

- First independent release. Generates a `probod` configuration file from environment variables. Previously shipped without a version string and bundled with the monorepo `vX.Y.Z` tag.
