#!/usr/bin/env bash
set -euo pipefail

# Publish a signed desktop release to the static updater tree (docs/plan/TASK-UPDATER-SERVER.md §3.4).
#
#   scripts/publish-update.sh <version> <artifacts-dir> <dest-dir> <base-url> [notes]
#
# Example:
#   scripts/publish-update.sh 0.2.0 ./target/bundle /srv/senjapos/updates \
#     https://updates.senjapos.id/files "Perbaikan sinkronisasi offline."
#
# <artifacts-dir> must contain the CI output:
#   SenjaPOS_<version>_x64-setup.exe   (+ .sig)
#   SenjaPOS.app.tar.gz                (+ .sig)   renamed to SenjaPOS_<version>_aarch64.app.tar.gz
#
# Ordering is the release procedure, not a suggestion: artifacts are copied first and the
# manifest is written last, because the manifest is the commit point. A client that reads
# between the two steps must never see a URL that 404s.

usage() {
  cat >&2 <<'EOF'
usage: scripts/publish-update.sh <version> <artifacts-dir> <dest-dir> <base-url> [notes]

  version        SemVer to publish, e.g. 0.2.0 (must be higher than the installed one)
  artifacts-dir  directory holding the CI output and its .sig files
  dest-dir       updater tree, e.g. /srv/senjapos/updates
  base-url       public URL prefix for files, e.g. https://updates.senjapos.id/files
  notes          release notes shown by the app (optional)
EOF
}

if [ "$#" -lt 4 ]; then
  usage
  exit 2
fi

VERSION=$1
ARTIFACTS=$2
DEST=$3
BASE=${4%/}
NOTES=${5:-}

WIN_NAME="SenjaPOS_${VERSION}_x64-setup.exe"
MAC_NAME="SenjaPOS_${VERSION}_aarch64.app.tar.gz"

fail() {
  echo "publish-update: $*" >&2
  exit 1
}

command -v jq >/dev/null 2>&1 || fail "jq is required to build a correctly escaped manifest"
[ -d "$ARTIFACTS" ] || fail "artifact directory not found: $ARTIFACTS"
[ -n "$VERSION" ] || fail "version must be a valid SemVer, e.g. 0.2.0"

WIN_SRC="$ARTIFACTS/$WIN_NAME"
MAC_SRC="$ARTIFACTS/$MAC_NAME"
[ -f "$MAC_SRC" ] || MAC_SRC="$ARTIFACTS/SenjaPOS.app.tar.gz"

[ -f "$WIN_SRC" ] || fail "missing Windows installer: $WIN_SRC"
[ -f "$MAC_SRC" ] || fail "missing macOS bundle: $MAC_SRC"
[ -f "$WIN_SRC.sig" ] || fail "missing signature: $WIN_SRC.sig"
[ -f "$MAC_SRC.sig" ] || fail "missing signature: $MAC_SRC.sig"

# A published version is immutable. Replacing an artifact in place breaks every client that
# already downloaded the old bytes under the same URL, so require a new version instead.
install -d -m 0755 "$DEST/files"
for name in "$WIN_NAME" "$MAC_NAME"; do
  [ ! -e "$DEST/files/$name" ] ||
    fail "$name is already published; bump the version (roll back with a higher version, never a lower one)"
done

install -m 0644 "$WIN_SRC" "$DEST/files/$WIN_NAME"
install -m 0644 "$MAC_SRC" "$DEST/files/$MAC_NAME"

# The signature goes into JSON as its file *contents*, with the trailing newline stripped.
WIN_SIG=$(tr -d '\r\n' <"$WIN_SRC.sig")
MAC_SIG=$(tr -d '\r\n' <"$MAC_SRC.sig")
[ -n "$WIN_SIG" ] || fail "empty signature: $WIN_SRC.sig"
[ -n "$MAC_SIG" ] || fail "empty signature: $MAC_SRC.sig"

TMP=$(mktemp "$DEST/latest.json.XXXXXX")
trap 'rm -f "$TMP"' EXIT

jq -n \
  --arg version "$VERSION" \
  --arg notes "$NOTES" \
  --arg pub_date "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --arg mac_sig "$MAC_SIG" \
  --arg mac_url "$BASE/$MAC_NAME" \
  --arg win_sig "$WIN_SIG" \
  --arg win_url "$BASE/$WIN_NAME" \
  '{
    version: $version,
    notes: $notes,
    pub_date: $pub_date,
    platforms: {
      "darwin-aarch64": {signature: $mac_sig, url: $mac_url},
      "windows-x86_64": {signature: $win_sig, url: $win_url}
    }
  }' >"$TMP"

chmod 0644 "$TMP"
mv "$TMP" "$DEST/latest.json"

echo "Published $VERSION"
echo "  manifest: $DEST/latest.json"
echo "  windows:  $DEST/files/$WIN_NAME"
echo "  macOS:    $DEST/files/$MAC_NAME"
