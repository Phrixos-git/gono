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
