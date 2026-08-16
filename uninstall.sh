#!/usr/bin/env sh
set -eu

BIN_DIR="${BIN_DIR:-$HOME/.local/bin}"
TARGET="$BIN_DIR/gono"

DATA_DIR="${DATA_DIR:-$HOME/.local/share/gono}"
DB_PATH="${DB_PATH:-$DATA_DIR/gono.db}"

BACKUP_DIR="${BACKUP_DIR:-$DATA_DIR/gono-backups}"

backup_sqlite() {
  if ! command -v sqlite3 >/dev/null 2>&1; then
    echo "sqlite3 command is required to create a dump backup." >&2
    exit 1
  fi

  mkdir -p "$BACKUP_DIR"

  TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
  BACKUP_FILE="$BACKUP_DIR/gono-dump-${TIMESTAMP}.sql"

  sqlite3 "$DB_PATH" .dump > "$BACKUP_FILE"

  echo "Backup saved to $BACKUP_FILE"
}

remove_binary() {
  if [ ! -e "$TARGET" ]; then
    echo "gono binary is not installed at $TARGET"
    return
  fi

  if [ ! -f "$TARGET" ]; then
    echo "refusing to remove non-regular file: $TARGET" >&2
    exit 1
  fi

  rm -f "$TARGET"
  echo "Removed binary: $TARGET"
}

remove_database() {
  if [ ! -e "$DB_PATH" ]; then
    echo "SQLite database not found: $DB_PATH"
    return
  fi

  if [ ! -f "$DB_PATH" ]; then
    echo "refusing to remove non-regular file: $DB_PATH" >&2
    exit 1
  fi

  printf "Do you want to save a memo backup before removing SQLite database? [y/N]: "
  read -r answer

  case "$answer" in
    y|Y|yes|YES)
      backup_sqlite
      ;;
    *)
      echo "Skipping backup."
      ;;
  esac

  rm -f "$DB_PATH"
  echo "Removed SQLite database: $DB_PATH"

  rmdir "$DATA_DIR" 2>/dev/null || true
}

remove_binary
remove_database

echo "gono uninstalled."
