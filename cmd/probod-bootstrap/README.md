# Application encryption and rolling AWS KMS migration

`probod-bootstrap` normally renders the environment into a probod config.
The `encryption` subcommands below use an **already rendered** YAML or JSON
file and do not regenerate it. They never run automatically at startup.

## Choose a backend

| `PROBOD_ENCRYPTION_BACKEND` | Reads | Writes | Required settings |
| --- | --- | --- | --- |
| `local` (default) | AES-GCM | AES-GCM | `PROBOD_ENCRYPTION_KEY` |
| `local-write` | Both | AES-GCM | Legacy key and KMS key ARN |
| `kms-write` | Both | KMS | Legacy key and KMS key ARN |
| `kms` | KMS | KMS | `PROBOD_KMS_KEY_ARN` and `PROBOD_CALENDAR_FEED_SECRET`; unset the legacy key |

In a mounted config, use `probod.encryption-backend`, `probod.encryption-key`,
`probod.kms-key-arn` and `probod.calendar-feed-secret`. For Kubernetes, see
the [Helm settings](../../contrib/helm/README.md#encryption-backends).
The existing base64-encoded 32-byte local key and `aws://`, `awssm://` and
`awsps://` bootstrap references still work. Local installations need no KMS
configuration. Do not replace an existing local key with a newly generated one.

In `kms`, the application sends **values** to KMS `Encrypt` and `Decrypt`.
It never requests, receives or caches the encryption key or a data key.
Plaintext still exists in the process when used, including in the in-memory
TLS certificate and webhook signing caches. The calendar signing secret is a
separate application secret, not an encryption key. Only `local` and the
two transitional modes require the legacy AES key in memory.

For a **new, empty installation**, set `kms`, the full KMS key ARN, and a
stable random calendar signing secret (32 random bytes as 64 lowercase hex
characters, for example from `openssl rand -hex 32` in a secure environment).
Store it in your secret manager. Changing it invalidates existing calendar
links. For an **existing database**, follow the rolling procedure instead.

## AWS permissions and availability

Use a customer-managed symmetric `ENCRYPT_DECRYPT` key and a dedicated
workload role. Set `PROBOD_KMS_KEY_ARN` to the full key ARN, not an alias.
The SDK derives the region from that ARN and uses its standard credential
chain, independently of S3 settings. Grant the application and migration
roles this policy, substituting the real ARN; the KMS key policy must also
allow the roles directly or enable IAM delegation:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["kms:Encrypt", "kms:Decrypt"],
    "Resource": "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012",
    "Condition": {
      "StringEquals": {"kms:EncryptionContext:purpose": "probod-data"}
    }
  }]
}
```

No `GenerateDataKey`, key management, listing or `DescribeKey` permission is
needed. Bootstrap references to other secrets need separate read grants on
those resources. Allow HTTPS to the regional KMS endpoint and access to the
workload's credential provider. Trust only administrator-controlled AWS
endpoint overrides: the KMS endpoint receives plaintext. Do not enable SDK
body logging. Encryption context is visible in CloudTrail; it contains
format and field metadata, never the secret value.

All KMS-enabled modes require a successful startup `Encrypt`/`Decrypt`
round trip. This checks access, **not** whether every stored value is
readable. At runtime failed KMS operations return errors, with no retry
under the local key. A KMS outage can prevent startup and interrupt
features using encrypted data, including TLS certificate loading.

Budget for one request per 4,096 plaintext bytes (rounded up) on each
encryption or decryption, plus retries. For example, a 1 MiB Slack payload
requires 256 calls in each direction. The versioned format binds each
chunk to its field, random message ID, total size and chunk index via KMS
encryption context. A value is limited to 16 MiB, four concurrent requests
and a 30-second operation deadline, subject to earlier caller deadlines.
Check latency, quotas, costs and error rates before enabling writes.

## Roll from local to KMS

1. Back up PostgreSQL and retain the original key separately for recovery.
   Rehearse on a restored copy. Upgrade **all** instances, including workers
   and scheduled jobs, with the original configuration. Apply the normal
   database schema migrations. The upgrade clears the old unlogged
   `cached_certificates` table, which held copies of plaintext TLS private
   keys. New replicas use only the encrypted `certificates` table and a
   process-local TLS cache. Old replicas may repopulate the legacy cache
   until drained; if staying on `local`, clear it again after the rollout
   with `DELETE FROM cached_certificates;`. This does not erase old backups.
   Use a trusted host with the matching `probod-bootstrap` binary, protected
   config files and access to all rows. The migration role needs `SELECT`
   and `UPDATE` on the affected tables and `SELECT` and `DELETE` on
   `cached_certificates`. Verification requires only `SELECT`.
2. Preserve existing calendar URLs by exporting the signing secret from
   the current local config. Use a private directory and a new file:

   ```sh
   probod-bootstrap encryption export-calendar-secret \
     -cfg-file /etc/probod/config.yml -out /run/private/calendar-feed-secret
   ```

   The command writes only the signing secret to a new mode `0600` file,
   without a newline. Transfer it securely into `PROBOD_CALENDAR_FEED_SECRET`
   and remove the temporary copy. Do not print it or pass it on the command
   line. While the legacy key is present, probod derives the same secret
   when omitted and rejects a supplied value that does not match.
3. Set `local-write` with the same local key and the KMS ARN on **every**
   replica. Wait for all old processes to drain. This prepares dual readers
   before any KMS values are written.
4. Roll out `kms-write` with both keys. Wait for local writers and in-flight
   work to finish. Keep all processes in `kms-write` during the backfill.
   Use this stage's rendered config, with explicit `probod.pg.addr` and
   `probod.pg.database`. Check that it points to the intended primary.

   ```sh
   probod-bootstrap encryption migrate -to kms -cfg-file /etc/probod/config.yml
   probod-bootstrap encryption verify -cfg-file /etc/probod/config.yml
   ```

   The one-shot pass scans connectors (including nested Asana webhook
   secrets), certificate keys, webhook signing secrets, Slack installations,
   callbacks and interactive commands, and Asana handshakes. It skips values
   already in the target format, decrypts and compares each replacement
   before writing, and updates only if the old ciphertext still matches.
   It also clears `cached_certificates` after the scan. A failure leaves
   completed updates intact. Fix errors and rerun; a conflict means a
   concurrent write or deletion was skipped.

   `verify` performs no writes. It decrypts **every** value and counts those
   still in the other format as `pending`. It also fails if the legacy TLS
   cache is not empty. Both commands exit nonzero on errors, conflicts or
   pending values. Check the scanned count against the
   expected database. These are live scans, not a snapshot: drain stale
   processes and cached writes, then repeat migration and verification until
   a complete verification succeeds with no pending values.
5. Only then roll out `kms`, retaining the same ARN and calendar secret.
   Remove `PROBOD_ENCRYPTION_KEY` from the application, rendered configs
   and deployment secrets. Preserve restricted offline recovery access for
   old backups and rollback. Never downgrade directly to a local-only
   binary while KMS ciphertext may exist.

## Rollback and rotation

Before the first KMS write, revert `local-write` to `local` and remove the
ARN. After KMS writes, **KMS access is required to roll back**. From `kms`,
first restore the original local key and deploy `kms-write` everywhere.
Then deploy `local-write` everywhere, drain KMS writers and run:

```sh
probod-bootstrap encryption migrate -to local -cfg-file /etc/probod/config.yml
probod-bootstrap encryption verify -cfg-file /etc/probod/config.yml
```

Repeat on conflicts or pending values. Only after successful verification
return to `local` and remove the ARN. If KMS access is lost, restore it
before proceeding or recover a consistent backup with its original keys.

Prefer automatic KMS rotation **on the same key ARN**. AWS retains previous
key material for reads; no database rewrite or role change is needed.
Changing the ARN is not rotation: decryption is pinned to one key. To move
an upgraded installation to a different ARN, complete the reverse migration
to local first, then repeat the forward migration with the new ARN. This
temporarily reintroduces a local key. There is no direct dual-ARN mode.
Keep all keys required by retained backups enabled and recoverable.
