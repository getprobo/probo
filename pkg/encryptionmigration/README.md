# Application encryption and key migration

**Configuration selects the writer. PostgreSQL requests the backfill.**
Deploy the keys needed to read existing data, switch `write-key` for new
writes, then drain every old writer. Only then insert a request for the
new key. Deleting the request stops the scan; it does not undo writes.

- [Configure keys](#configure-encryption) and [AWS access](#aws-permissions-and-availability)
- [Check Slack ownership](#slack-upgrade-preflight) and [roll out a new writer](#roll-from-local-to-kms)
- [Start, inspect or stop a scan](#control-backfill-in-postgresql)
- [Interpret the cursor and retries](#worker-behavior)
- [Retire a reader](#before-retiring-a-reader) or [reverse the migration](#rollback-and-rotation)

## Before deployment

Back up PostgreSQL and retain all required keys and their IDs separately.
Rehearse the rollout on an isolated restore. Check for a restored migration
request **before starting any replicas**: a matching writer would resume it.

`probod` applies pending schema migrations at startup. The
[key migration schema](../coredata/migrations/20261229T164523Z.sql) creates
the empty migration request table and deletes cached plaintext TLS keys,
not encrypted certificates. The migration role needs corresponding table
and cache permissions.
The worker needs `SELECT` and `UPDATE`
on `encryption_migration` and the [encrypted sources](#worker-behavior), plus
`SELECT` and `DELETE` on `cached_certificates`. Operators need `SELECT`,
`INSERT (target)` and `DELETE` on `encryption_migration`. Collect worker logs
from every replica sharing the database.

Keep the cookie secret private and identical across replicas and restarts.
Mounted configurations that relied on the old built-in default must now
set it explicitly. If missing, generate it once with `openssl rand -base64 32`
and store it securely. Do not use the development examples in production.

### Slack upgrade preflight

**Do not run old and new Slack handlers or workers together.** Old code
can write unowned interactive commands. Pause new Slack requests and
installation changes. Let the old version finish pending commands, then
stop all old handlers, background workers and retention jobs before
starting the new version. If these cannot be isolated, use a maintenance
window with all old replicas stopped. Keep the original AES key and do
not request a migration during this cutover.

Run on the primary after draining, before backfill and before retiring
the old key:

```sql
SELECT count(*) AS unowned_commands FROM slackbot_interactive_commands
WHERE tenant_id IS NULL OR organization_id IS NULL;
```

If the count is nonzero, **keep the original local reader** until the
rows are reconciled or cleared. Active unowned rows cannot be dispatched
automatically; expired completed or dead-lettered rows age out normally
via Probot retention. Do not infer historical ownership from a current
installation: a workspace can be reinstalled elsewhere. Reconcile only
with authoritative historical evidence of both tenant and organization,
or wait for retention cleanup if the rows are already completed or
dead-lettered. During backfill, scanning `slackbot_interactive_commands`
validates every row's tenant and organization GIDs and halts the pass if
any row has `NULL` owner columns.

Resume Slack only on upgraded binaries. New interactive commands use the
active installation for the verified payload's workspace, not the actor's
home team, and persist tenant and organization. Older commands with a
global queue ID are eligible only if both owner columns were previously
recorded and agree with the organization GID. Account-link `response_url`
rows in `slackbot_bind_callbacks` have no `tenant_id` column and isolate
encryption by `(team_id, user_id)` instead, so existing rows migrate
directly without an ownership preflight blocker.

## Configure encryption

Existing installations can keep `PROBOD_ENCRYPTION_KEY` (`probod.encryption-key`),
the base64-encoded 32-byte AES key. This configuration still writes the original
untagged AES-GCM format and never runs the worker. It also reads tagged local
`v1` values so upgraded instances can coexist during reader preparation.
Do not replace the original key or combine it with named settings.

For **reader preparation**, replace the single-key setting with this
fragment of the mounted config. Substitute the original AES key and your
full KMS key ARN. Only a `local` entry named `v1` can read untagged AES
values. Keep it as the writer at this stage.

```yaml
probod:
  encryption:
    keys:
      v1: {backend: local, key: "<existing base64 key>"}
      v2: {backend: aws-kms, key: "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"}
    write-key: v1
```

| Environment variable | Mounted config under `probod` | Meaning |
| --- | --- | --- |
| `PROBOD_ENCRYPTION_KEYS` | `encryption.keys` | Secret JSON map of IDs to `{backend,key}` objects in the environment; a map in YAML. |
| `PROBOD_ENCRYPTION_WRITE_KEY` | `encryption.write-key` | Required ID for new writes. |

For [bootstrap](../../cmd/probod-bootstrap/README.md), supply the entire map
as JSON or an `aws://`, `awssm://` or `awsps://` reference. Protect both the
input and rendered config as secrets. The [container entrypoint](../../entrypoint.sh)
regenerates the config for a nonempty single key or **any defined** named-key
variable, even if empty. With a mounted config, unset all key variables.
For Helm use the [chart values and Secret format](../../contrib/helm/charts/probo/README.md#encryption-backends).

Use stable, non-secret key IDs (1–64 ASCII letters, digits, `.`, `_`, `-`).
Never rename an ID or change its material in place. Named values authenticate
the keyring header and expected tenant (or `(team_id, user_id)` for
`slackbot_bind_callbacks`), supplied by the application rather than read
from the ciphertext. This isolates ciphertexts across tenants (and across
Slack callback pairs), without distinguishing two rows within the same scope.
Unknown keys, missing owners and authentication failures are errors, not a
signal to try another key.

Untagged AES has no authenticated tenant or scope. The application checks
ownership before reading it, but backfill cannot detect a historical swap.
Use a named writer and migrate existing data to get cryptographic binding.
Named header version 2 is incompatible with earlier, unreleased version 1
values. This is independent of the key ID `v1` used for released local AES.

For a **new, empty installation**, configure only the desired writer and leave
`encryption_migration` empty. For a new local key use `openssl rand -base64 32`.
For a KMS-only installation, omit `v1` and set `write-key: v2` from the
start. For existing data, follow the [rollout](#roll-from-local-to-kms).

With only `aws-kms` keys configured, Probo sends **values** to KMS `Encrypt`
and `Decrypt` and never obtains the encryption key or a data key. Plaintext
is still used in process, including in the TLS and webhook signing caches.
Any `local` entry requires its AES key in memory until removed.

## AWS permissions and availability

Use a customer-managed symmetric `ENCRYPT_DECRYPT` key and a dedicated
workload role. Set each `aws-kms` entry's `key` to a full key ARN, not an alias.
The SDK derives the region from that ARN and uses its standard credential
chain, independently of S3 settings. Grant the daemon this policy
for each configured KMS key, substituting the real ARN; the key policy must
allow its role directly or enable IAM delegation:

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
body logging. Encryption context is visible in CloudTrail. For stored values
it contains either the tenant ID (`tenant`) or the Slack callback keys
(`slack_team` and `slack_user` for `slackbot_bind_callbacks`), along with
the hex-encoded keyring and message headers (`keyring`, `header`), chunk
index (`chunk`) and the fixed `purpose` above. It does not expose the
secret value. The startup check uses `probe=startup` instead of scope and
keyring keys; allow that context too if adding IAM conditions.

Every configured KMS key, even a reader, must pass a startup `Encrypt`/`Decrypt`
round trip. This checks access, not stored data. KMS failures never fall back
to a local key. A KMS outage can prevent startup and interrupt
features using encrypted data, including TLS certificate loading.

Budget one request per 4,096 bytes rounded up, plus retries. A 1 MiB
value takes 256 KMS calls per operation: migrating it from local to KMS
takes 512 calls to encrypt and verify, or 768 from another KMS key
including the original decryption.
Each chunk authenticates the encryption scope, keyring header, random message ID,
total size and chunk index via KMS encryption context.
A plaintext value is limited to 16 MiB, four concurrent requests
and a 30-second operation deadline, subject to earlier caller deadlines.
Check latency, quotas, costs and error rates before enabling writes.

## Roll from local to KMS

This sequence starts with a single local AES key. Keep the request table
empty throughout the reader and writer rollouts. Never insert a request
in anticipation of a future deployment.

1. **Upgrade the binaries first.** Follow the [Slack cutover](#slack-upgrade-preflight).
   Keep the original encryption configuration
   until all replicas, workers and scheduled jobs have upgraded. Binaries
   predating the keyring cannot read named writes, even with the same key.
   Old replicas can repopulate `cached_certificates` during the rollout.
   New replicas use encrypted `certificates` records and a process-local
   cache. If staying on the original configuration, clear the old cache
   after draining old binaries with `DELETE FROM cached_certificates;`.
   This does not erase old backups.
2. **Prepare readers.** Only after draining all pre-upgrade binaries,
   replace the legacy setting with the two named entries above. Use `v1`
   for the original local key and set `write-key: v1`.
   Wait for every replica, job and worker to have both readers.
3. **Switch writes.** Set `write-key: v2` everywhere. Wait for all previous
   writers and in-flight operations to drain. A replica cannot know what
   keys other instances or offline jobs still write.
4. **Start backfill** with the [SQL below](#control-backfill-in-postgresql).
   Leave both readers configured everywhere.
5. **Check the rollout** before removing `v1`.
   Follow [Before retiring a reader](#before-retiring-a-reader) below.

## Control backfill in PostgreSQL

Run and commit each step separately on the primary. Starting and stopping
a scan require no restart. Changing configured keys or the writer still
requires rolling out that configuration.

### Start

After draining old writers, supply the logical ID, never key material or an ARN:

```sql
INSERT INTO encryption_migration (target) VALUES ('v2');
```

Only one request can exist. A second insert fails; inspect the current row
instead of updating it in place. Each named-key replica polls once per second
and claims work only if its configured `write-key` matches `target`. A
mismatched request stays pending, even across restarts, and could activate
on a later writer change. A request never changes the configured writer.

### Inspect progress

```sql
SELECT target, source_index, last_id, last_sub, updated_at, available_at,
       lease_id IS NOT NULL AND available_at > now() AS leased,
       last_pass_at
FROM encryption_migration;
```

- **No row:** disabled. A row with NULL `source_index` has not been claimed.
  If it stays that way, check for a running named-key replica with the exact
  target as its writer.
- **Cursor:** `source_index` identifies the [source](#worker-behavior).
  `last_id` and `last_sub` mark the end of the last checkpointed full page
  in that source. NULL keys mean the scan starts at the beginning of it.
- **Timing:** `updated_at` changes on claims and checkpoints, even when
  retrying the same page. `available_at` is the lease expiry while leased
  or the next eligible claim time between pages. A lease can outlive a
  failed process. Check logs if the same cursor keeps returning.
- **Pass:** `last_pass_at` is NULL until the first completed scan and cache
  cleanup. It persists during the next scan. It is **not** a count of
  remaining values, a clean-pass flag or proof of readability. The worker
  repeats scans until you delete the row.

### Stop

To interrupt a scan or stop after a [quiet pass](#before-retiring-a-reader):

```sql
DELETE FROM encryption_migration WHERE target = 'v2' RETURNING target;
```

Run the [progress query](#inspect-progress) again and confirm the table is
empty. The delete waits for any transaction holding
the request lock. Once committed, it fences further writes, checkpoints
and cache purges from that request. In-flight provider calls can still
finish. Committed replacements persist; keep both readers. Reinserting a
request starts from the beginning with a fresh lease, even for the same ID.

## Worker behavior

The [worker](worker.go) leases one page at a time across all replicas.
`FOR UPDATE SKIP LOCKED` lets other replicas skip a busy request. A claim
gets a fresh UUID and a two-minute lease. A page has a 90-second deadline.
Every replacement, cache purge and checkpoint locks the request and checks
the lease ID, writer and expiry. KMS calls run outside these transactions.

### Source order

The [scan](migration.go) reads up to eight entries from one source, ordered
by the cursor columns below. A full page checkpoints its final key pair;
the next page starts strictly after it. A shorter page advances to the
next source and clears the key pair. An exact multiple of eight therefore
needs an additional empty page to advance.

| `source_index` | Value | Cursor |
| --- | --- | --- |
| 0 | `connectors.encrypted_connection` | `id` |
| 1 | `certificates.encrypted_ssl_private_key` | `id` |
| 2 | `webhook_subscriptions.encrypted_signing_secret` | `id` |
| 3 | `slackbot_installations.encrypted_access_token` | `id` |
| 4 | `slackbot_installations.encrypted_refresh_token` | `id` |
| 5 | `slackbot_bind_callbacks.encrypted_response_url` | `team_id`, `user_id` |
| 6 | `slackbot_interactive_commands.encrypted_payload` | `id` |
| 7 | `asana_webhook_handshakes.secret_ciphertext` | `nonce` |
| 8 | Asana `connectors.settings.webhooks.*.secret` | connector `id`, webhook key |
| 9 | Legacy `cached_certificates` cleanup | delete by `domain`, up to eight per batch |

### Per-value state and retries

The **ciphertext header** identifies the key used for an individual
value. The **database cursor** only records where to resume scanning.
There is no per-row migration flag. One Slack installation can have its
access token on `v2` while its refresh token is still on `v1`.

1. The [keyring](../crypto/cipher/keyring.go) checks for the configured
   writer's 78-byte header (`ProboKeyring`, version, algorithm and a
   64-byte zero-padded key ID) followed by a payload. A match skips the
   value **without decrypting it**. Normal decryption authenticates the
   header and encryption scope; the header check alone does not.
2. Otherwise the worker decrypts with the appropriate reader, encrypts
   with the writer, checks the new header and decrypts the replacement
   to compare plaintext. Each update commits separately and only if the
   stored ciphertext and owner still match the original. A concurrent edit or
   deletion counts as a conflict and does not block the checkpoint.
3. A successful page releases its lease and schedules the next claim one
   second later. If a page fails or a replica crashes before checkpointing,
   the next owner retries from the saved cursor after lease expiry. For
   example, if the fourth value fails, the first three committed replacements
   remain and their headers let the next attempt skip them. A persistent
   read or decryption error blocks that page until repaired.
4. At the end of the last source the worker starts purging the old TLS
   cache. A purge deleting fewer than eight rows completes the pass, sets
   `last_pass_at`, resets the cursor to source 0 and schedules another
   pass two minutes later to catch conflicts and writes behind the cursor.

## Before retiring a reader

1. Repeat the [Slack preflight](#slack-upgrade-preflight) and require the
   count to be zero, regardless of any previous `last_pass_at` value.
   Confirm all writers, including offline jobs, use the target key and old
   operations have drained. Keep both readers available. Collect logs from
   **all** replicas running `encryption-migration` against the same database.
2. Wait for an `encryption migration batch` log with `pass_complete=true`,
   then watch the **entire next pass**, through its completion log. Require
   no worker errors, no migrations and no conflicts during that interval.
   `scanned`, `migrated` and `conflicts` are **per batch**. The worker logs
   batches with migrations or conflicts and the end of a pass, not every
   batch. If anything changed or logs are missing, observe another full pass.
3. [Delete the request](#stop), keep the writer unchanged and let in-flight
   work finish. Confirm `SELECT count(*) FROM cached_certificates;` returns
   zero on the primary. Investigate any remaining legacy writers.
4. **A quiet pass is not proof that every value is readable.** The worker
   skips decryption for values already tagged with the target key.
   There is no built-in full-database verifier. Independently check every
   encrypted value in the [source list](#source-order) with only the target
   key, for example using an isolated restore of a fresh backup with no
   migration request. Startup and spot checks alone do not establish this.
   **If you cannot confirm it, keep the old reader configured.**
5. Only then remove the old reader from the runtime configuration and
   deployment secrets. Retain the old key separately for rollback and
   backup recovery.

## Rollback and rotation

Stop the current request **before** changing direction:

```sql
DELETE FROM encryption_migration WHERE target = 'v2' RETURNING target;
```

Confirm the table is empty and let in-flight work finish. Restore any missing
readers on every process while keeping the current writer. Switch writes
to `v1` everywhere and drain all `v2` writers. **Only then** start a new pass:

```sql
INSERT INTO encryption_migration (target) VALUES ('v1');
```

Repeat the [retirement checks](#before-retiring-a-reader)
with `v1` as the target before removing `v2`. This restores **named local**
encryption, not compatibility with binaries predating the keyring.
At the stop step, use `DELETE FROM encryption_migration WHERE target = 'v1' RETURNING target;`.
After KMS writes, rollback requires working KMS access. If a required key
is unavailable, restore access or recover a consistent backup and its keys.

Use the same sequence for local-to-local rotation or changing KMS ARNs:
add a new ID, prepare readers, switch writers, drain, migrate and complete
the retirement checks.
KMS automatic rotation under the **same ARN** needs no database rewrite.
Keep all keys required by retained backups enabled and recoverable.
