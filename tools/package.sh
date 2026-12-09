#!/bin/sh
# Assembles the two release zips into dist/.
#
#   tools/package.sh
#
# SCP-Archive-Kindle-<version>.zip
#     Everything the terminal needs. Unzip it onto the Kindle drive and the
#     tree lands in the right place: extensions/ and documents/.
#
# SCP-Archive-Artwork-<version>.zip
#     The article photographs, optional and large. Unzip it into
#     extensions/scp_archive/bin/ if you want images in the case
#     files. The core archive is complete without them.
#
# The artwork is staged, not copied twice: the bundle keeps the only copy on
# disk and the full zip is assembled from a staging directory.
set -eu

cd "$(dirname "$0")/.."
ROOT=$(pwd)
PKG="$ROOT/kindle/extensions/scp_archive"
DOC="$ROOT/kindle/documents"
BUNDLE="$ROOT/internal/bundle"
VERSION=$(sed -n 's#.*<version>\(.*\)</version>.*#\1#p' "$PKG/config.xml" | head -1)
[ -n "$VERSION" ] || VERSION=0.0.0

DIST="$ROOT/dist"
STAGE="$DIST/stage"
CORE="$DIST/SCP-Archive-Kindle-$VERSION.zip"
ART="$DIST/SCP-Archive-Artwork-$VERSION.zip"

rm -rf "$STAGE"
mkdir -p "$STAGE/extensions/scp_archive"

echo "version $VERSION"
if [ ! -x "$PKG/bin/scp-archive" ] || [ ! -x "$PKG/bin/index-epub" ]; then
    echo "binaries are missing. Running tools/build.sh first." >&2
    "$ROOT/tools/build.sh"
fi

cp -R "$PKG/." "$STAGE/extensions/scp_archive/"
mkdir -p "$STAGE/documents"
[ -f "$DOC/SCP Archive.sh" ] && cp "$DOC/SCP Archive.sh" "$STAGE/documents/"

# The photographs stay out of the core zip: the archive text is already
# inside the binary, so the core works on its own and the artwork becomes a
# separate, optional 257 MB download rather than a toll on everyone.
rm -f "$STAGE/extensions/scp_archive/bin"/images-*.zip

rm -f "$CORE" "$ART"
(cd "$STAGE" && zip -qr -X "$CORE" extensions documents) 2>/dev/null || {
    echo "zip is not available; making a tar.gz instead" >&2
    (cd "$STAGE" && tar czf "$CORE.tar.gz" extensions documents)
    CORE="$CORE.tar.gz"
}

if ls "$BUNDLE"/images-*.zip >/dev/null 2>&1; then
    (cd "$BUNDLE" && zip -qr -X "$ART" images-*.zip) 2>/dev/null || true
fi

du -h "$CORE" 2>/dev/null || ls -l "$CORE"
[ -f "$ART" ] && du -h "$ART"
rm -rf "$STAGE"
echo "core has no artwork; unzip the Artwork zip into extensions/scp_archive/bin/ for photographs"