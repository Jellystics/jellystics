#!/bin/sh

APP_BIN=/app/jellystics
DATA_DIR=/app/data
APP_UID=10001
APP_GID=10001

load_secrets() {
  # Treat all env vars that start with the prefix 'FILE__' as secrets,
  # loading their contents into a variable without the prefix.

  # Loop through all env vars starting with 'FILE__'
  for var in $(env | grep '^FILE__'); do
    var_name=$(echo "${var}" | cut -d= -f1)
    var_value=$(echo "${var}" | cut -d= -f2)

    # Ensure var value is a file
    if [ -f "${var_value}" ]; then

      # Strip 'FILE__' prefix to obtain corresponding variable name
      new_var_name="${var_name#FILE__}"

      # Notify user if original variable is being overwritten.
      if [ -n "$(printenv "$new_var_name")" ]; then
        echo "Warning: ${new_var_name} was already set but is being overwritten by $var_name"
      fi
      # Set the new variable with the secret value
      export "${new_var_name}=$(cat "${var_value}")"
    else
      echo "Error: Secret file '${var_value}' does not exist"
      exit 1
    fi
  done
}

# Run a command as the unprivileged user (only works when we are root).
as_app() {
  setpriv --reuid="$APP_UID" --regid="$APP_GID" --init-groups "$@"
}

# Give the data directory to the unprivileged user: images up to 1.8.0 ran as
# root and left root-owned files in the volume. Fails when that user still
# cannot write there (read-only or root-squashed mount, missing capabilities).
prepare_data_dir() {
  mkdir -p "$DATA_DIR/backups" "$DATA_DIR/imports"
  # -h: never follow a link out of the volume.
  find "$DATA_DIR" \( ! -user "$APP_UID" -o ! -group "$APP_GID" \) \
    -exec chown -h "$APP_UID:$APP_GID" {} +
  as_app test -w "$DATA_DIR" -a -w "$DATA_DIR/backups" -a -w "$DATA_DIR/imports"
}

# Load secrets (as root, so that root-only secret files stay readable)
load_secrets

# Started as root (the default): drop privileges. Started with --user: keep it.
if [ "$(id -u)" = "0" ]; then
  if prepare_data_dir; then
    export HOME=/app
    # Launch jellystics
    exec setpriv --reuid="$APP_UID" --regid="$APP_GID" --init-groups "$APP_BIN"
  fi
  echo "Warning: uid $APP_UID cannot use $DATA_DIR, running as root" >&2
fi

# Launch jellystics
exec "$APP_BIN"
