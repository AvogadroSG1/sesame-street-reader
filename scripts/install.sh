#!/bin/sh
# Builds and installs sesame-street-reader and its standalone runtime Python
# sidecar for local use outside this repository.
#
# Idempotent and non-interactive.
#
# Environment overrides:
#   INSTALL_DIR     directory for the binary (default: $HOME/.local/bin)
#   XDG_DATA_HOME   base user data directory when absolute (default: $HOME/.local/share)
#   SIDECAR_VENV    path for the standalone sidecar venv
#                   (default: <data dir>/sesame-street-reader/sidecar/.venv)
#   SESAME_MODEL_CACHE
#                   optional directory for the sidecar's Hugging Face model cache
set -eu

INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
while [ "$INSTALL_DIR" != "/" ]; do
    case "$INSTALL_DIR" in
        */) INSTALL_DIR="${INSTALL_DIR%/}" ;;
        *) break ;;
    esac
done

case "${XDG_DATA_HOME:-}" in
    /*) DATA_DIR="$XDG_DATA_HOME" ;;
    *) DATA_DIR="$HOME/.local/share" ;;
esac
while [ "$DATA_DIR" != "/" ]; do
    case "$DATA_DIR" in
        */) DATA_DIR="${DATA_DIR%/}" ;;
        *) break ;;
    esac
done

SIDECAR_VENV="${SIDECAR_VENV:-$DATA_DIR/sesame-street-reader/sidecar/.venv}"

mise install
go mod download

mkdir -p "$INSTALL_DIR"
tmp_bin="$(mktemp "$INSTALL_DIR/.sesame-street-reader.XXXXXX")"
trap 'rm -f "$tmp_bin"' EXIT INT TERM

go build -o "$tmp_bin" .
chmod 0755 "$tmp_bin"
mv -f "$tmp_bin" "$INSTALL_DIR/sesame-street-reader"

mkdir -p "$(dirname "$SIDECAR_VENV")"
UV_PROJECT_ENVIRONMENT="$SIDECAR_VENV" uv sync --locked --no-dev --project sidecar
UV_PROJECT_ENVIRONMENT="$SIDECAR_VENV" uv run --locked --no-dev --project sidecar python sidecar/prefetch_gliner.py

if [ ! -x "$SIDECAR_VENV/bin/python" ]; then
    echo "error: expected executable sidecar Python at $SIDECAR_VENV/bin/python" >&2
    exit 1
fi

echo "Installed binary:  $INSTALL_DIR/sesame-street-reader"
echo "Installed sidecar: $SIDECAR_VENV/bin/python"

case ":${PATH:-}:" in
    *":$INSTALL_DIR:"*) ;;
    *)
        echo "warning: $INSTALL_DIR is not on PATH; add it to your shell profile (e.g. export PATH=\"$INSTALL_DIR:\$PATH\")" >&2
        ;;
esac
