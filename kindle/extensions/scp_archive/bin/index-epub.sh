#!/bin/sh
# Index every EPUB in documents (including one nested directory). Each book
# gets its own sidecar; the books themselves are always opened read-only.
cd "$(dirname "$0")/.." || exit 1
mkdir -p state/epub-index logs
# /mnt/us is noexec on current Paperwhite firmware. Run the small indexer
# from tmpfs just as launch.sh runs the terminal itself.
INDEX=/var/tmp/foundation-index-epub
if ! cp -f ./bin/index-epub "$INDEX" >> logs/index.log 2>&1; then
    exit 1
fi
chmod 777 "$INDEX" 2>/dev/null
trap 'rm -f "$INDEX"' EXIT INT TERM
DOC=/mnt/us/documents
COUNT=0
FAILED=0
for BOOK in "$DOC"/*.epub "$DOC"/*/*.epub; do
    [ -f "$BOOK" ] || continue
    COUNT=$((COUNT + 1))
    echo "Indexing $BOOK" >> logs/index.log
    if ! "$INDEX" -out state/epub-index "$BOOK" >> logs/index.log 2>&1; then
        FAILED=$((FAILED + 1))
    fi
done
if [ "$COUNT" -eq 0 ]; then
    if command -v eips >/dev/null 2>&1; then
        eips 1 12 "No EPUB in documents/."
    fi
    exit 1
fi
if command -v eips >/dev/null 2>&1; then
    if [ "$FAILED" -eq 0 ]; then
        eips 1 12 "Indexed $COUNT EPUBs. Terminal will merge them."
    else
        eips 1 12 "Indexed EPUBs; $FAILED failed. See logs/index.log."
    fi
fi
[ "$FAILED" -eq 0 ]
