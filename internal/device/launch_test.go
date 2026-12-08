package device

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLaunchUnloadsThenStarts(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fb := `#!/bin/sh
printf '%s\n' "$*" >> "$FBINK_LOG"
if [ "$1" = "-h" ]; then
    exit 0
fi
exit 0
`
	app := `#!/bin/sh
printf '%s\n' "$*" > "$FOUNDATION_ROOT/ran.txt"
exit 0
`
	if err := os.WriteFile(filepath.Join(binDir, "fbink"), []byte(fb), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "fbink-legacy"), []byte(fb), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "foundation-terminal"), []byte(app), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "fbink-calls.txt")
	mounts := filepath.Join(dir, "mounts")
	if err := os.WriteFile(mounts, []byte("/dev/sda1 /mnt/us vfat rw,exec 0 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join("..", "..", "kindle", "extensions", "foundation_terminal", "bin", "launch.sh")
	cmd := exec.Command(script)
	cmd.Env = append(os.Environ(),
		"FOUNDATION_ROOT="+dir,
		"FOUNDATION_TEST=1",
		"FOUNDATION_MOUNTS="+mounts,
		"FBINK_LOG="+logPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("launch exited: %v\n%s", err, out)
	}
	ran, err := os.ReadFile(filepath.Join(dir, "ran.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ran), "-device") {
		t.Fatalf("terminal was not started: %s", ran)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(calls)
	if !strings.Contains(text, "UNLOADING") || !strings.Contains(text, "LOADING KINDLE") {
		t.Fatalf("unload/load messages were not drawn:\n%s", text)
	}
}
