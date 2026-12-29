# probod-bootstrap

## Calendar feed signing

Before installing or upgrading, set `PROBOD_CALENDAR_FEED_SECRET` for
bootstrap and Compose, or `probod.calendar-feed-secret` in a mounted
configuration. This setting is required even if nobody subscribes to a
calendar. Leave application encryption settings unchanged.

If you already provide a dedicated signing secret, reuse it. Otherwise
generate one **once** with `openssl rand -hex 32` in a secure environment.
Store the 64 lowercase hexadecimal characters (without a trailing newline)
in your secret manager. Use the same value on every replica and across
restarts and restores. `make dev-config` and Lima manage a local secret
automatically.

Changing the signer invalidates previously issued feed URLs. After all
replicas have upgraded, users with old links may need to use **Add to
calendar** again and replace their subscriptions.
