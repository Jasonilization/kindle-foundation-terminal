#!/bin/sh
cd "$(dirname "$0")/.." || exit 1
LAST=$(ls -1 backups/state-*.json 2>/dev/null | tail -n 1)
if [ -z "$LAST" ]; then
    if command -v eips >/dev/null 2>&1; then
        eips 1 12 "No backup found."
    fi
    exit 1
fi
mkdir -p state
cp -p state/state.json "backups/state-prerestore.json" 2>/dev/null
cp -p "$LAST" state/state.json
if command -v eips >/dev/null 2>&1; then
    eips 1 12 "Restored latest backup."
fi
