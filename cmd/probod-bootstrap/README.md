# probod-bootstrap

## Calendar feed signing

Audit-program calendar subscriptions contain a signed token valid for up
to five years. Existing installations need no change: with no override,
Probo derives the same signing secret from `PROBOD_ENCRYPTION_KEY` as before.
Pin that secret before removing or changing the original encryption key.

1. On a trusted host, use the current rendered YAML or JSON configuration
   and a private directory. The output file must not already exist.

   ```sh
   probod-bootstrap encryption export-calendar-secret \
     -cfg-file /etc/probod/config.yml -out /run/private/calendar-feed-secret
   ```

2. Save the exact contents of the new `0600` file in your secret manager.
   Set `PROBOD_CALENDAR_FEED_SECRET` (or `probod.calendar-feed-secret` in
   a mounted config) on every replica and remove the temporary file. The
   export contains only the active signing secret, with no trailing newline.
3. Keep the original encryption settings in place and test an existing
   subscription on the upgraded replicas. The explicit secret takes
   precedence; a different valid secret will invalidate existing links.

For a **new** installation, generate a separate stable secret once with
`openssl rand -hex 32` in a secure environment. Use the same 64 lowercase
hex characters across restarts, replicas, and restores. Do not generate
a fresh value for an existing installation. Without the original single
encryption key, the explicit signing secret is required.
