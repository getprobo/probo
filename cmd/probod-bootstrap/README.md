# probod-bootstrap

`probod-bootstrap` builds a `probod` configuration from `PROBOD_*` environment
variables. Use `exec` to pipe it directly to `probod`, or omit `exec` to
write a file. Both modes accept `-format yaml` (default) or `-format json`.

## Run without a configuration file

With both binaries on `PATH` and the [environment](#environment) set, run:

```sh
probod-bootstrap exec -- probod
```

Bootstrap starts `probod -cfg-stdin`, writes the resolved configuration to
the child's standard input, then closes the pipe. It waits for the child,
forwards `SIGINT` and `SIGTERM` on Unix, and returns the child's exit status.
The child inherits the environment except for `PROBOD_*` variables.

Put bootstrap flags before the required `--` separator and child arguments
after the command. For example, this sends JSON configuration and requests
human-readable **logs** from `probod`:

```sh
probod-bootstrap exec -format json -- probod -format pretty
```

`exec` rejects `-output`. The child must support `-cfg-stdin`; do not pass
`-cfg-file` or `-cfg-stdin` yourself. Use a trusted child: it receives the
resolved secrets, including any local encryption keys.

## Write a configuration file

The default output is `/etc/probod/config.yml`. To use another path:

```sh
probod-bootstrap -output ./config.yml
probod -cfg-file ./config.yml
```

Bootstrap prints the path, not the configuration. It creates new files
with mode `0600` on Unix but does not tighten permissions on existing files.
Keep the file private. The [container entrypoint](../../entrypoint.sh) uses
file mode, not `exec`; it generates or reuses the file at `CONFIG_FILE`.

## Environment

Set `PROBOD_AUTH_COOKIE_SECRET`, `PROBOD_AUTH_PASSWORD_PEPPER` and
`PROBOD_OAUTH2_SERVER_SIGNING_KEY` (a PEM-encoded RSA private key). Choose
one encryption configuration:

- `PROBOD_ENCRYPTION_KEY`: a Base64-encoded 32-byte local AES key.
- `PROBOD_ENCRYPTION_KEYS`: a JSON map of named keys, plus
  `PROBOD_ENCRYPTION_WRITE_KEY` to select the writer.

Keep secrets stable across restarts and replicas. If you use SAML, set both
`PROBOD_SAML_CERTIFICATE` and `PROBOD_SAML_PRIVATE_KEY`. If either is missing,
bootstrap generates a new pair on every run.

See [`.env.example`](../../.env.example) for service settings and secret
references. Bootstrap reads the process environment, not a `.env` file.

For key setup, AWS permissions, backfill and rollback, see the
[application encryption migration guide](../../pkg/encryptionmigration/README.md).
`probod` runs the migration worker; bootstrap does not migrate stored data.
