# Protect the application encryption key with AWS KMS

`PROBOD_ENCRYPTION_KEY` still accepts a base64-encoded 32-byte key. That mode
needs no KMS access. To protect the **same** key with KMS, replace its value
with the envelope emitted by `probod-bootstrap -wrap-encryption-key`. Do not
generate a new application key for an existing database.

The envelope is `awskms:v1:<KMS key ARN>:<base64 KMS ciphertext>`. It contains
the KMS `CiphertextBlob` for the **raw 32 bytes**, not for their base64 text.
Bootstrap validates and writes the envelope unchanged to `probod.encryption-key`
in YAML or JSON. A directly mounted config can use that same string.
Each `probod` process requests one KMS `Decrypt` at startup (the SDK may
retry), checks the key ARN and length, then keeps the key in memory. Values
still use local AES-256-GCM, with no format change, database rewrite, or
per-value KMS requests. Other keys, signing secrets and S3 settings are
independent.

## Access

Use a dedicated symmetric `ENCRYPT_DECRYPT` KMS key per deployment. Supply
the full key ARN, not an alias. Both commands use the AWS SDK default
credential chain, e.g. an instance role, EKS Pod Identity or IRSA. KMS uses
the region in the ARN, not `PROBOD_AWS_*`. Check that neither the environment
nor shared AWS profiles override the AWS endpoint before sending key material.
Allow HTTPS access to KMS and to the credential provider.

Example **runtime role** identity policy (replace the example key ARN):

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": "kms:Decrypt",
    "Resource": "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012",
    "Condition": {
      "StringEquals": {
        "kms:EncryptionContext:purpose": "probod-encryption-key"
      }
    }
  }]
}
```

For a separate, temporary **migration role**, use the same policy with
`kms:Encrypt` **instead of** `kms:Decrypt`. The KMS key policy must allow
those roles or delegate to IAM. Neither role needs key administration,
`kms:GenerateDataKey`, or `kms:DescribeKey`. The context is public and
case-sensitive. If bootstrap reads the setting from `aws://` / `awssm://`
or `awsps://`, independently grant access to that specific secret or
parameter and its decryption key as needed; configure the source region
with `AWS_REGION`.

## Migrate and roll back

1. Back up the current database and protect a recovery copy of its **existing**
   key separately. Upgrade `probod`, `probod-bootstrap` and, if applicable, the
   Helm chart to versions with envelope support before changing the setting.
2. On a trusted host, inject the existing `PROBOD_ENCRYPTION_KEY` from your
   secret manager. The migration command accepts the original base64 value
   or a bootstrap Secrets Manager or Parameter Store reference. It reads only
   this setting and writes no config file. Never pass the plaintext key as
   an argument, enable shell tracing, or log the environment.

   ```sh
   set -eu
   umask 077
   KMS_KEY_ARN='arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012'
   wrapped=$(probod-bootstrap -wrap-encryption-key "$KMS_KEY_ARN")
   test -n "$wrapped"
   unset PROBOD_ENCRYPTION_KEY
   ```

3. Store `$wrapped` as the new `PROBOD_ENCRYPTION_KEY` in your deployment
   secret, **not alongside** the old value. For Helm, put the single-line
   string in `probo.encryptionKey` in a protected values file; it flows
   through the existing Kubernetes Secret. For a secret reference, store
   the envelope as the referenced value. Protect the envelope and back it
   up with its ARN. Remove the migration role's access when done.
4. Restart a canary under the runtime role and verify a known pre-migration
   encrypted value (for example, exercise an existing connector), then
   verify a new write/read and roll out to all replicas. A successful
   startup alone cannot tell whether you wrapped the right 32-byte key.
   Review old generated configs, deployment history, backups and secret
   versions for retained plaintext copies.
5. To roll back, restore the **original** value or reference and restart
   before downgrading the binaries. Both old and new ciphertext use that key.

Malformed envelopes, access denial, disabled keys, unavailable KMS, and
invalid decrypt responses stop startup before application services start.
The KMS operation has a 30-second deadline. There is no generated key,
plaintext fallback or persistent decrypted cache. Existing processes can
continue with their in-memory key during an outage; avoid restarting them
until access is restored. Check the role, key state, region, networking,
context and CloudTrail on failure.

## Rotation

- **Automatic KMS material rotation** keeps the key ARN. KMS retains the
  previous material for decryption; no config or data change is needed.
- **Changing the KMS key ARN** requires rewrapping the same bytes. Use KMS
  `ReEncrypt` on the decoded ciphertext, specifying the old and new key
  ARNs and `purpose=probod-encryption-key` as both source and destination
  encryption contexts. Grant a temporary role `kms:ReEncryptFrom` on the
  old key and `kms:ReEncryptTo` on the new one only. Use
  `awskms:v1:<new key ARN>:<base64 returned CiphertextBlob>` as the new
  value. Grant the runtime role `kms:Decrypt` on the new key, repeat the
  canary and rollout, then narrow its access. Retain the old key and
  envelope for rollback and any backups still relying on them.
- **Changing the application key** is a different operation. It requires
  re-encryption of stored values and is not performed by this command.
  Losing the only usable envelope or deleting its KMS key without a
  recovery copy of the original application key makes the data unreadable.
