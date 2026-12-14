#!/usr/bin/env bash
# Install scope-to-md. Builds from source when Go is available, otherwise uses
# the prebuilt dist/scope-to-md. Safe to re-run.
set -euo pipefail

PREFIX=""
FROM_BINARY=0
FORCE=0
while [ $# -gt 0 ]; do
  case "$1" in
    --prefix)   PREFIX="${2:-}"; [ -n "$PREFIX" ] || { echo "error: --prefix needs a directory" >&2; exit 2; }; shift 2 ;;
    --from-binary) FROM_BINARY=1; shift ;;
    --force)    FORCE=1; shift ;;
    -h|--help)
      cat <<'USAGE'
Install scope-to-md. Builds from source when Go is available, otherwise installs
the prebuilt dist/scope-to-md. Safe to re-run.

OPTIONS
  --prefix DIR     install into DIR/bin (default: /usr/local when writable,
                   otherwise ~/.local)
  --from-binary    install dist/scope-to-md without building
  --force          reinstall even when the binary already exists
  -h, --help       show this help

EXAMPLES
  ./install.sh
  ./install.sh --prefix ~/.local
  ./install.sh --from-binary --force
USAGE
      exit 0 ;;
    *) echo "error: unknown option $1" >&2; exit 2 ;;
  esac
done

SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NAME=scope-to-md

if [ -z "$PREFIX" ]; then
  if [ -w /usr/local/bin ] 2>/dev/null; then
    PREFIX=/usr/local
  else
    PREFIX="$HOME/.local"
  fi
fi
DEST="$PREFIX/bin"

have() { command -v "$1" >/dev/null 2>&1; }

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if [ "$FROM_BINARY" -eq 0 ] && have go; then
  echo "[+] Building from source ($(go version | awk '{print $3}'))"
  ( cd "$SRC" && GOCACHE="${GOCACHE:-$SRC/.gocache}" CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w" -o "$TMP/$NAME" ./cmd/scope-to-md )
elif [ -f "$SRC/dist/$NAME" ]; then
  echo "[+] Go not used; installing the prebuilt binary in dist/"
  cp "$SRC/dist/$NAME" "$TMP/$NAME"
else
  echo "error: no Go toolchain and no dist/$NAME to install" >&2
  exit 1
fi

chmod 0755 "$TMP/$NAME"
if ! "$TMP/$NAME" --help >/dev/null 2>&1; then
  echo "error: the built binary does not run on this machine" >&2
  exit 1
fi

mkdir -p "$DEST"
if [ -e "$DEST/$NAME" ] && [ "$FORCE" -eq 0 ]; then
  echo "[-] $DEST/$NAME already exists; reinstalling (use update.sh next time)"
fi
install -m 0755 "$TMP/$NAME" "$DEST/$NAME"

echo "[+] Installed $DEST/$NAME ($(stat -c %s "$DEST/$NAME" 2>/dev/null || echo "?") bytes)"

case ":$PATH:" in
  *":$DEST:"*) ;;
  *) echo
     echo "[!] $DEST is not on your PATH. Add this to your shell profile:"
     echo "      export PATH=\"$DEST:\$PATH\"" ;;
esac

if [ -z "${HACKER_API_TOKEN_US:-}${BUGCROWD_API_TOKEN:-}" ]; then
  echo
  echo "[!] No Hacker API token found in this shell. Add it to your shell profile:"
  echo "      export HACKER_API_TOKEN_US=\"Token <id>:<secret>\""
fi

echo
echo "Try:  $NAME \"Vinted Bug Bounty\""
