#!/bin/sh
# Second step of the owner reset. Removes only the local PIN hash.
cd "$(dirname "$0")/.." || exit 1
if [ ! -f state/RESET_REQUESTED ]; then
    if command -v eips >/dev/null 2>&1; then
        eips 1 12 "Request the reset first."
    fi
    exit 1
fi
rm -f state/RESET_REQUESTED
if [ -f state/state.json ]; then
    cp -p state/state.json "backups/state-before-reset-$(date +%Y%m%d%H%M%S 2>/dev/null || echo now).json"
    # Drop the auth object. A small python/awk is not assumed; rewrite via sed is fragile.
    # The terminal itself clears auth when this marker is present.
    echo confirmed > state/RESET_CONFIRMED
fi
if command -v eips >/dev/null 2>&1; then
    eips 1 12 "Access code will clear on next launch."
fi
