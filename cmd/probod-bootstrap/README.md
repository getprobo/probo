# probod-bootstrap

`probod-bootstrap` resolves environment variables and writes a `probod`
configuration file. The defaults are `-format yaml` and
`-output /etc/probod/config.yml`. Protect the output: it contains resolved
secrets, including any local encryption keys.

For key configuration, AWS permissions, upgrades and rollback, see the
[application encryption migration guide](../../pkg/encryptionmigration/README.md).
With named keys, `probod` polls PostgreSQL for a migration request matching
its write key. Operators [start and stop backfill in PostgreSQL](../../pkg/encryptionmigration/README.md#control-backfill-in-postgresql).
Bootstrap does not connect to the database or verify stored values.
