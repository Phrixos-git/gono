#!/usr/bin/env sh
set -eu

BIN_DIR="${BIN_DIR:-$HOME/.local/bin}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

mkdir -p "$BIN_DIR"
install -m 755 "$SCRIPT_DIR/Gono" "$BIN_DIR/gono"

case ":$PATH:" in
  *":$BIN_DIR:"*)
    echo "gono installed to $BIN_DIR/gono"
    ;;
  *)
    echo "gono installed to $BIN_DIR/gono"
    echo ""
    echo "Add this to your shell config:"
    echo "export PATH=\"$BIN_DIR:\$PATH\""
    ;;
esac

DATA_DIR="${DATA_DIR:-$HOME/.local/share/gono}"
DB_PATH="${DB_PATH:-$DATA_DIR/gono.db}"
BACKUP_DIR="${BACKUP_DIR:-$DATA_DIR/gono-backups}"

mkdir -p "$DATA_DIR"

if [ ! -e "$DB_PATH" ]; then
  DUMP_FILE="$(find "$BACKUP_DIR" -name 'gono-dump-*.sql' -type f | sort | tail -n 1 || true)"

  if [ -n "$DUMP_FILE" ]; then
    printf "Backup dump found: %s\n" "$DUMP_FILE"
    printf "Do you want to restore it? [y/N]: "
    read -r answer

    case "$answer" in
      y|Y|yes|YES)
        if ! command -v sqlite3 >/dev/null 2>&1; then
          echo "sqlite3 command is required to restore backup." >&2
          exit 1
        fi

        sqlite3 "$DB_PATH" < "$DUMP_FILE"
        echo "Restored database from $DUMP_FILE"
        ;;
      *)
        echo "Skipping restore."
        ;;
    esac
  fi
fi
