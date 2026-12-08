#!/bin/sh
cd "$(dirname "$0")/.." || exit 1
mkdir -p state
echo requested > state/RESET_REQUESTED
if command -v eips >/dev/null 2>&1; then
    eips 1 12 "Reset requested."
    eips 1 14 "Run Confirm access-code reset."
fi
