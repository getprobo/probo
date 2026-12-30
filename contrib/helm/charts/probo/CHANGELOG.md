# Changelog

All notable changes to the Probo Helm chart will be documented in this file.

## Unreleased

### Added

- `probo.taskDue.interval` sets `PROBOD_TASK_DUE_INTERVAL`, the seconds
  between scans for tasks due within 24 hours. The default is 3600

## [0.38.3] - 2026-12-30

### Added

- Bedrock is off by default. With `probo.bedrock.enabled` set to `true`,
  a nonempty `probo.bedrock.defaultModelName` takes precedence over
  `probo.openai.modelName` for the default agent. Bedrock uses the pod's
  AWS identity and can use a separate region and VPC endpoint

## [0.37.0] - 2026-12-09

### Added

- `probo.rateLimit` sets `PROBOD_API_RATE_LIMIT`. The map uses the same
  shape as `probo.graphql.rateLimit`. A `magic-link` entry is one
  budget for send, open, and verify together. Without that entry, the
  group uses `default`. When neither is set, the group allows 10
  requests per 60 seconds per client IP

## [0.36.0] - 2026-12-08

### Upgrading

- `probo.tracing.enabled: false` now keeps the trace exporter from
  starting. A chart install that left it false still exported to
  `localhost:4318`, because the chart only omitted the tracing
  variables. An install that needs export must set
  `probo.tracing.enabled: true` and `probo.tracing.addr`.
  `helm upgrade --reuse-values` keeps `enabled: false`

## [0.35.0] - 2026-12-04

### Upgrading

- `probo.openai.modelName` and `probo.openai.maxTokens` now take
  effect when `probo.openai.apiKey` is set, as `probo.openai.baseUrl`
  does. If your values file pins `gpt-4o` or `4096`, as the old
  production example did, remove those lines or set `gpt-6.2-sol` and
  `32768`. Check `probo.slackbot.modelName` and the per-agent
  `modelName` and `maxTokens` copied from that example too.
  `helm upgrade --reuse-values` keeps the old defaults
- If you set `probo.openai.apiKey` and also set
  `PROBOD_AGENT_DEFAULT_MODEL_NAME` or `PROBOD_AGENT_DEFAULT_MAX_TOKENS`
  through `extraEnv` or `extraEnvFrom`, move them to
  `probo.openai.modelName` and `probo.openai.maxTokens`. The chart now
  sets them: a duplicate in `extraEnv` is rejected under server-side
  apply, and the chart's value overrides `extraEnvFrom`. Without
  `probo.openai.apiKey`, keep setting them through `extraEnv`

### Changed

- `probo.openai.modelName` defaults to `gpt-6.2-sol` and
  `probo.openai.maxTokens` to `32768`. OpenAI shuts down GPT-4o on
  2027-01-14, and GPT-6 reasoning tokens count against the output
  limit
- Default `appVersion` is now `0.364.0`, which drops the temperature and
  top_p that GPT-6 models reject

### Fixed

- `probo.openai.modelName` and `probo.openai.maxTokens` set
  `PROBOD_AGENT_DEFAULT_MODEL_NAME` and
  `PROBOD_AGENT_DEFAULT_MAX_TOKENS`. They set names probod does not
  read, so probod always used its built-in defaults

### Removed

- `probo.openai.temperature`, which no agent ever read. Per-agent
  `temperature` values still apply; GPT-6 models take none

## [0.34.0] - 2026-11-24

### Added

- `probo.auditLogRetention.interval` and `probo.auditLogRetention.retention`
  set `PROBOD_AUDIT_LOG_RETENTION_INTERVAL` and
  `PROBOD_AUDIT_LOG_RETENTION`, in seconds. Defaults stay one day and
  90 days

### Changed

- Default `appVersion` is now `0.358.0`

## [0.33.0] - 2026-11-19

### Added

- `probo.feedbackUrl` sets `PROBOD_FEEDBACK_URL` from a Secret. Empty
  hides the MCP `submit_feedback` tool
- `probo.graphql.rateLimit` sets `PROBOD_API_GRAPHQL_RATE_LIMIT`, which
  overrides the default or per-mutation limit and window for the
  Connect `@rateLimit` directive

### Changed

- Default `appVersion` is now `0.352.0`

## [0.32.0] - 2026-11-04

### Added

- `probo.notificationWeekly.weekday` and `probo.notificationWeekly.hour`
  set `PROBOD_NOTIFICATION_WEEKLY_WEEKDAY` and
  `PROBOD_NOTIFICATION_WEEKLY_HOUR`, which choose when the weekly
  notification digest is sent. Weekday uses Go's `time.Weekday` (0 is
  Sunday); hour is UTC. Defaults to Monday, 16:00

### Changed

- Default `appVersion` is now `0.339.0`

## [0.31.0] - 2026-10-30

### Added

- `probo.openai.baseUrl` and `probo.anthropic.baseUrl` set
  `PROBOD_OPENAI_BASE_URL` and `PROBOD_ANTHROPIC_BASE_URL`. Empty
  keeps api.openai.com and api.anthropic.com. Use them for Azure
  OpenAI or another compatible gateway.

### Changed

- Default `appVersion` is now `0.334.0`

## [0.30.0] - 2026-10-29

### Added

- `extraEnv` and `extraEnvFrom` values add environment variables (including
  `valueFrom` references to Secrets) to the `probod` container. This allows
  configuring any `PROBOD_*` setting the chart has no dedicated value for, such
  as the Google Workspace, Vercel, and Sentry connectors, without forking the
  chart. `extraEnv` entries must not repeat a variable the chart already sets
  (Kubernetes rejects duplicate names under server-side apply), and rendering
  fails if `extraEnv` lists the same name twice. `extraEnvFrom` has the lowest
  precedence.

### Changed

- Default `appVersion` is now `0.333.0`

## [0.29.0] - 2026-10-28

### Added

- `probo.faro.enabled`, `probo.faro.collectorUrl`, and
  `probo.faro.apiKey` turn on Grafana Faro browser telemetry. The API
  key is stored in the chart secret

### Changed

- Default `appVersion` is now `0.332.0`

## [0.28.0] - 2026-10-23

### Changed

- Default `appVersion` is now `0.326.0`
- Bundled demo PostgreSQL image is now `18.6`

## [0.27.0] - 2026-10-20

### Changed

- Default `appVersion` is now `0.318.1`
- `s3.accessKeyId` and `s3.secretAccessKey` are no longer unconditionally
  required when `seaweedfs.enabled=false` and `s3.endpoint` is empty. Leave
  both blank to authenticate via the AWS SDK default credential chain (EKS
  Pod Identity, IRSA, instance role). Setting exactly one of the two still
  fails at render time. A non-empty `s3.endpoint` still requires both keys;
  an empty pair fails at render time. `seaweedfs.enabled=true` (the default)
  keeps using bundled SeaweedFS and does not read these values.

## [0.26.0] - 2026-10-06

### Added

- `probo.taskRecurrence.interval` sets `PROBOD_TASK_RECURRENCE_INTERVAL`,
  how often the recurring-task worker scans. Defaults to 300 seconds

### Changed

- Default `appVersion` is now `0.304.0`

## [0.25.0] - 2026-09-24

### Added

- `linear` and `linear-sync` example OAuth2 connector configs
  (`clientId`, `clientSecret`, and `linear-sync`'s webhook-signing
  `webhookSecret`) documented for Linear task sync
- `probo.cookieBanner.tcfCmpId` sets the IAB TCF CMP ID; self-hosted
  instances that register their own CMP with IAB Europe set this to
  that ID

### Changed

- Default `appVersion` is now `0.296.0`

## [0.24.0] - 2026-09-16

### Changed

- Default `appVersion` is now `0.290.0`

## [0.23.0] - 2026-09-16

### Removed

- Tracker-pattern to org-third-party linking (the mapping worker, import,
  policy, and console no longer write or display the org third party;
  catalog identification is now the sole vendor path)

## [0.22.0] - 2026-09-15

### Added

- `probo.identityFederation.azureTerraformModuleSource` Helm value, used to
  build the Azure connector install snippet
- `probo.identityFederation.cloudformationTemplateUrl`,
  `probo.identityFederation.terraformModuleSource`, and
  `probo.identityFederation.gcpTerraformModuleSource` documented on the
  production values example and the Helm README

## [0.21.0] - 2026-09-03

### Added

- `probo.identityFederation.gcpTerraformModuleSource` Helm value, used to
  build the GCP connector install snippet

## [0.20.0] - 2026-09-01

### Added

- `probo.identityFederation.cloudformationTemplateUrl` and `probo.identityFederation.terraformModuleSource` Helm values, used to build the AWS connector's quick-create link and install snippet

## [0.19.0] - 2026-08-24

### Added

- Example Helm values for connecting a GitHub App connector (`appId`, `clientId`, `clientSecret`, `slug`, `privateKey`), and Secret wiring for the app's private key and client secret

### Changed

- Default `appVersion` updated to `probod v0.265.0`

## [0.18.0] - 2026-08-21

### Added

- Helm values for the per-organization cloud identity issuer: signing key, key id, retired-key rotation, and issuer base URL
- Helm values for outbound webhook delivery tuning: sender interval, request timeout, cache TTL, stale-after threshold, retry base/max, and max concurrency

### Changed

- Default `appVersion` updated to `probod v0.264.0`

## [0.17.0] - 2026-08-18

### Added

- Helm values for deploying the Probot Slack bot: Slack OAuth, signing
  secret, and durable delivery worker wiring, plus the Anthropic API key
  required when the Slackbot's LLM provider is set to Anthropic

### Changed

- Default `appVersion` updated to `probod v0.262.0`

## [0.16.0] - 2026-08-17

### Added

- Support for externally terminated portal TLS: skips ACME environment variables and account-key secret, and disables the HAProxy TCP map, when a chart deployment runs in external TLS mode

## [0.15.0] - 2026-08-10

### Changed

- Default `appVersion` updated to `probod v0.254.0`, which restricts console access to users with an active organization membership.

## [0.14.0] - 2026-08-07

### Added

- Helm value `probo.geolocation.subdivisionProvider` to enable IP-to-subdivision lookups for resolving state/province privacy regulations and jurisdiction on consent records

## [0.13.0] - 2026-07-29

### Added

- `probo.auth.cookieSameSite` Helm value to configure the auth cookie's `SameSite` attribute (`lax`, `strict`, or `none`; default: `lax`)

### Changed

- Default `appVersion` updated to `probod v0.240.0`

## [0.12.0] - 2026-07-28

### Added

- `probo.auth.emailConfirmationTokenValidity` Helm value to configure the email-confirmation token lifetime (default: 3600 seconds / 1 hour)

### Changed

- Default `appVersion` updated to `probod v0.238.0`

## [0.11.0] - 2026-07-25

### Added

- `probo.itam.deviceEnrollmentTokenValidity` Helm value to configure the device enrollment token lifetime (default: 604800 seconds / 7 days)

### Changed

- Default `appVersion` updated to `probod v0.235.0`

## [0.10.0] - 2026-06-30

### Added

- `probo.api.graphql.*` Helm values to tune GraphQL request limits (parser token cap, complexity limit, query cache size) for all three endpoints

### Fixed

- GraphQL endpoint is now protected against alias-flooding DoS (GHSA-prh2-g8pv-m7p9)

### Changed

- Default `appVersion` updated to `probod v0.222.0`
- Bootstrap resolver now supports AWS Systems Manager Parameter Store (`awsps://` prefix)

## [0.9.1] - 2026-06-25

### Changed

- Bump `kubernetes-ingress` (haproxy-ingress) dependency to `1.52.0`

## [0.9.0] - 2026-06-24

### Breaking Changes

- **Bootstrap env var names now use the `PROBOD_` prefix** (e.g. `AUTH_COOKIE_SECRET` → `PROBOD_AUTH_COOKIE_SECRET`), matching probod-bootstrap v0.2.0. Existing env injection must be updated before upgrading.

### Changed

- Default `appVersion` updated to `probod v0.219.0`

## [0.8.0] - 2026-06-19

### Added

- `probo.oauth2.cimdAllowedClientIds` config slot: list of HTTPS client metadata document URLs allowed for CIMD OAuth clients (e.g. MCP connectors); leave empty to disable CIMD

### Changed

- Default `appVersion` updated to `probod v0.216.0`

## [0.7.0] - 2026-06-12

### Added

- `commonThirdPartyEnrichment` agent config slot (provider/modelName/temperature/maxTokens) for the new common third-party enricher
- `commonThirdPartyEnrichmentWorker` config slot (interval, maxConcurrency, staleAfter, agentTimeout, agentMaxTurns, confidenceThreshold, maxAttempts) for tuning the background worker

### Changed

- Default `appVersion` updated to `probod v0.209.0`
- `commonThirdPartyEnrichmentWorker.confidenceThreshold` of `0` is now rendered correctly (was previously dropped by Helm's falsy-numeric truthiness)

## [0.6.0] - 2026-06-11

### Changed

- Default `appVersion` updated to `probod v0.208.0`
- Tracker mapping config restored to support linking (not create-only)
- References updated to probo.com

### Removed

- `thirdPartyDisambiguation` agent config slot and
  `trackerMappingWorker.disambiguationAgentTimeout` removed (disambiguation
  agent dropped upstream)

## [0.5.0] - 2026-06-09

### Added

- Expose dedicated `thirdPartyDisambiguation` and `trackerEnrichment` agent config slots (provider/model/temperature/maxTokens), each falling back to `trackerMapping` when the provider is unset
- `trackerMappingWorker.disambiguationAgentTimeout` to size the disambiguation sub-agent independently from the main mapping agent

### Changed

- Default `appVersion` to `probod v0.206.0`

## [0.4.0] - 2026-06-05

### Added

- `SMTP_HELLO_NAME` environment variable to configure the EHLO/HELO hostname

### Changed

- Default `appVersion` to `probod v0.203.0`

## [0.3.0] - 2026-06-02

### Added

- Expose third-party vetting worker tuning (interval, concurrency, stale-after, agent timeout, max-turns) in values

### Changed

- Default `appVersion` to `probod v0.201.0`

## [0.2.1] - 2026-06-01

### Changed

- Default `appVersion` to `probod v0.200.1`
- Raise default tracker mapping and common-pattern enrichment agent `maxTurns` to 10 in `values.yaml` and `values-production.yaml.example`

## [0.2.0] - 2026-06-01

### Added

- Expose tracker-mapping and common-pattern-enrichment worker tuning (interval, concurrency, stale-after, agent timeout, max-turns) in values
- Wire `OAUTH2_SERVER_SIGNING_KEY` and add early validation for required base64 and PEM secrets

### Changed

- Default `appVersion` to `probod v0.200.0`
- Raise default agent `maxTokens` to 4096 in `values-production.yaml.example` to leave headroom for reasoning models
- Align `PG_ADDR` with `postgresql.host`/`port`
- Isolate the main service/deployment with component labels so Chrome pods are not selected by server traffic
- Document required secret formats, managed PostgreSQL prerequisites, ACME account key persistence, and Azure Blob compatibility caveats for S3 proxy deployments

## [0.1.0] - 2026-05-25

### Added

- Initial Helm chart for deploying Probo (`probod v0.192.0`) with configurable PostgreSQL, SeaweedFS object storage, ingress, SAML, SMTP, and connector OAuth credentials

### Changed

- Container images are pulled from the `artifact.probo.inc` OCI registry
- Firecrawl API key is now configured under `agents.tools.firecrawl.apiKey`; `FIRECRAWL_ENDPOINT` is no longer configurable
- Access-review connectors now require `clientSecret`

### Removed

- SearXNG search backend — Firecrawl is the only supported web search provider
