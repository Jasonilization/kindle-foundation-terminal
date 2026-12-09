#!/bin/sh
cd "$(dirname "$0")/.." || exit 1
mkdir -p backups
STAMP=$(date +%Y%m%d%H%M%S 2>/dev/null || echo now)
if [ -f state/state.json ]; then
    cp -p state/state.json "backups/state-$STAMP.json"
fi
if command -v eips >/dev/null 2>&1; then
    eips 1 12 "State copied to backups/."
fi
