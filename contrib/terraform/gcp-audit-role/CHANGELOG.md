# Changelog

All notable changes to the Terraform `getprobo/audit-role/gcp` module will
be documented in this file.

## Unreleased

## [0.3.0] - 2026-12-18

### Added

- Grant `roles/compute.viewer` so asset discovery can list Compute
  Engine instances, VPC networks, subnets, firewall rules, and routes.
  Existing applies must run again. Until they do, those list calls
  return 403, the kind fails, and `last_seen_at` does not move.
- That new `roles/compute.viewer` grant is what allows discovery of
  the additional asset types: persistent disks, addresses, forwarding
  rules, and backend services. Buckets, Cloud SQL, GKE clusters, and
  Cloud DNS zones are listed with the existing
  `roles/iam.securityReviewer` grant. No additional role is required.

## [0.2.0] - 2026-09-07

### Added

- Document how to point the root `google` provider at the Cloud de
  Confiance (S3NS) universe; the service account this module creates
  gets a `.s3ns.iam.gserviceaccount.com` email in that universe.

### Changed

- Replace project-wide `roles/logging.viewer` with
  `roles/logging.viewAccessor` on the `_Required` bucket `_AllLogs`
  view. The impersonated token can read Admin Activity and the other
  `_Required` audit logs, not application logs in `_Default`. Apply a
  Probo release that queries that view before or with this module;
  applying the module first leaves last login unknown until Probo is
  upgraded. If Cloud Logging default resource settings moved `_Required`
  off `global`, set `required_bucket_location`.

## [0.1.1] - 2026-09-07

### Changed

- Document the optional Google Admin console Users-read role on
  `probo-audit` so the same WIF token can read 2-Step Verification
  enrollment. Cloud IAM cannot grant that; skip it and MFA stays unknown.

## [0.1.0] - 2026-09-03

### Added

- Initial module: Workload Identity Federation pool, OIDC provider, and
  read-only `probo-audit` service account for the GCP connector.
