# probod-bootstrap

## Calendar feed signing

Audit-program calendar subscriptions contain a signed token valid for up
to five years. Existing installations need no change: with no override,
Probo derives the same signing secret from `PROBOD_ENCRYPTION_KEY` as before.
Pin that secret before removing or changing the original encryption key.

1. If `PROBOD_CALENDAR_FEED_SECRET` (`probod.calendar-feed-secret`) is
   already set, keep that exact value. It takes precedence over the
   derived signer. Otherwise, reproduce the [original derivation](../../pkg/probodconfig/calendar.go)
   in a trusted environment using your secret manager or deployment tooling:

   ```text
   key = base64_decode(original encryption key)
   signer = lowercase_hex(SHA256(ASCII("audit-program-calendar-feed:") || key))
   ```

   Use the resolved key value, not a secret reference. Require exactly
   32 decoded bytes. `||` means concatenate the prefix (including the colon)
   with those raw bytes, without a separator or newline. Do not hash the
   base64 text. Keep both secrets out of command arguments, logs and shell
   history. If the original key is unavailable, recover it or the existing
   signer from a trusted backup before continuing.
2. Store the signer's 64 lowercase hexadecimal characters in your secret
   manager. Set `PROBOD_CALENDAR_FEED_SECRET` or `probod.calendar-feed-secret`
   on every replica, keeping the original encryption settings unchanged.
3. Restart the replicas and test a **previously issued** subscription URL
   before changing encryption settings. A different valid signing secret
   invalidates existing links. Keep the pinned signer across restores.

For a **new** installation, generate a separate stable secret once with
`openssl rand -hex 32` in a secure environment. Use the same 64 lowercase
hex characters across restarts, replicas, and restores. Do not generate
a fresh value for an existing installation. Without the original single
encryption key, the explicit signing secret is required.
