// Package memlimit keeps archive decoding below the Kindle's OOM threshold.
package memlimit

import (
	"os"
	"runtime/debug"
	"strconv"
)

// Apply sets a soft memory ceiling and a tighter GC target before an archive
// or EPUB is unpacked. The environment remains available for device testing.
// The catalog, EPUB indexer, and native artwork share the PW5 with its paused
// system services. A 256 MB target left too little headroom and could make a
// council portrait plus an index merge trip the kernel OOM killer.
func Apply() {
	if v := os.Getenv("GOGC"); v == "" {
		debug.SetGCPercent(25)
	}
	mb := 144
	if v := os.Getenv("SCP_ARCHIVE_MEMORY_LIMIT_MB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			mb = n
		}
	}
	debug.SetMemoryLimit(int64(mb) * 1024 * 1024)
}
