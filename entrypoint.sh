#!/bin/bash
set -e

# Configuration file path
CONFIG_FILE="${CONFIG_FILE:-/etc/probod/config.yml}"

if [[ -n "$PROBOD_ENCRYPTION_BACKEND" || -n "$PROBOD_KMS_KEY_ARN" ]]; then
  echo "Error: PROBOD_ENCRYPTION_BACKEND and PROBOD_KMS_KEY_ARN were removed; use PROBOD_ENCRYPTION_KEYS" >&2
  exit 1
fi

# Empty Compose substitutions must not override a mounted configuration.
# A partial named keyring must still pass bootstrap validation.
if [[ -n "${PROBOD_ENCRYPTION_KEY:-}" || -v PROBOD_ENCRYPTION_KEYS ||
  -v PROBOD_ENCRYPTION_WRITE_KEY ]]; then
  echo "Generating configuration file from environment variables at: $CONFIG_FILE"
  probod-bootstrap -output "$CONFIG_FILE"
elif [ -f "$CONFIG_FILE" ]; then
  echo "Using existing configuration file at: $CONFIG_FILE"
else
  echo "Error: no encryption settings provided and no config file found at $CONFIG_FILE" >&2
  exit 1
fi

# Execute probod with the generated config
exec probod -cfg-file "$CONFIG_FILE" "$@"
