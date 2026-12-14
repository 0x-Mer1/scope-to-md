#!/usr/bin/env bash
# Rebuild and reinstall scope-to-md from this directory. Keeps the previous
# binary as scope-to-md.bak so a bad build can be rolled back with one mv.
set -euo pipefail

SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NAME=scope-to-md

if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
  cat <<'USAGE'
Rebuild scope-to-md from this directory and reinstall it over the running copy.
Pulls with git first when this directory is a checkout. The previous binary is
kept as <binary>.bak.

  ./update.sh
USAGE
  exit 0
fi

have() { command -v "$1" >/dev/null 2>&1; }

if ! have go; then
  echo "error: go is required to rebuild" >&2
  exit 1
fi

# 1. Refresh the source when this is a git checkout.
if [ -d "$SRC/.git" ] && have git; then
  echo "[+] git pull"
  if ! git -C "$SRC" pull --ff-only --quiet; then
    echo "[-] git pull failed; continuing with the local source" >&2
  fi
fi

# 2. Locate the installed binary.
TARGET="$(command -v "$NAME" 2>/dev/null || true)"
if [ -z "$TARGET" ]; then
  if [ -w /usr/local/bin ] 2>/dev/null; then TARGET=/usr/local/bin/$NAME; else TARGET="$HOME/.local/bin/$NAME"; fi
fi

# 3. Build next to the running binary, then swap.
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
echo "[+] Building"
( cd "$SRC" && GOCACHE="${GOCACHE:-$SRC/.gocache}" CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w" -o "$TMP/$NAME" ./cmd/scope-to-md )

if ! "$TMP/$NAME" --help >/dev/null 2>&1; then
  echo "error: the new binary failed its smoke test; nothing was changed" >&2
  exit 1
fi

NEW_SUM="$(sha256sum "$TMP/$NAME" | cut -d" " -f1)"
if [ -f "$TARGET" ]; then
  OLD_SUM="$(sha256sum "$TARGET" | cut -d" " -f1)"
  if [ "$NEW_SUM" = "$OLD_SUM" ]; then
    echo "[+] $TARGET is already up to date (sha256 ${NEW_SUM:0:12})"
    exit 0
  fi
  cp -p "$TARGET" "$TARGET.bak"
  echo "[+] Previous binary kept at $TARGET.bak"
fi

mkdir -p "$(dirname "$TARGET")"
install -m 0755 "$TMP/$NAME" "$TARGET"
echo "[+] Updated $TARGET (sha256 ${NEW_SUM:0:12})"
