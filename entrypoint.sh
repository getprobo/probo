#!/bin/bash
set -e

# Configuration file path
CONFIG_FILE="${CONFIG_FILE:-/etc/probod/config.yml}"

# Even a partial encryption configuration must pass bootstrap validation
# instead of falling back to stale keys on a persistent volume.
if [[ -n "$PROBOD_ENCRYPTION_BACKEND" || -n "$PROBOD_ENCRYPTION_KEY" ||
      -n "$PROBOD_KMS_KEY_ARN" || -n "$PROBOD_CALENDAR_FEED_SECRET" ]]; then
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
