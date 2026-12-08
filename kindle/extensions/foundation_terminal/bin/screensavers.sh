#!/bin/sh
# Copies plates into the Linkss screensaver folder when that hack is installed.
# Existing images are moved aside, not deleted.
# The architectural banner is not a sleep plate and is not copied.
cd "$(dirname "$0")/.." || exit 1
SRC=wallpapers
if [ ! -d "$SRC" ]; then
    SRC=/mnt/us/foundation-terminal/wallpapers
fi
if [ ! -d "$SRC" ]; then
    if command -v eips >/dev/null 2>&1; then
        eips 1 12 "No wallpaper folder yet."
        eips 1 14 "Export plates from the terminal."
    fi
    exit 1
fi

copy_plates() {
    dest=$1
    mkdir -p "$dest"
    for f in "$SRC"/*.png; do
        [ -f "$f" ] || continue
        base=$(basename "$f")
        if [ "$base" = "banner.png" ]; then
            continue
        fi
        cp -p "$f" "$dest/$base"
    done
}

DEST=/mnt/us/linkss/screensavers
if [ ! -d /mnt/us/linkss ]; then
    copy_plates /mnt/us/foundation-terminal/screensavers-ready
    if command -v eips >/dev/null 2>&1; then
        eips 1 12 "Linkss not installed."
        eips 1 14 "Plates copied to screensavers-ready."
    fi
    exit 0
fi
mkdir -p "$DEST" /mnt/us/foundation-terminal/backups/screensavers
for f in "$DEST"/*; do
    [ -e "$f" ] || continue
    mv "$f" /mnt/us/foundation-terminal/backups/screensavers/
done
copy_plates "$DEST"
if command -v eips >/dev/null 2>&1; then
    eips 1 12 "Screensaver plates installed."
    eips 1 14 "Previous images were backed up."
fi
