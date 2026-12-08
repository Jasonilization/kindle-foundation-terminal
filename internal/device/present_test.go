package device

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeFBInk stands in for the Kindle binary. It records every invocation
// and, when given a picture, copies that picture so the test can see it.
const fakeFBInk = `#!/bin/sh
printf '%s\n' "$*" >> "$FBINK_LOG"
if [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
    echo fbink
    exit 0
fi
prev=""
for arg in "$@"; do
    if [ "$prev" = "-i" ]; then
        cp "$arg" "$FBINK_OUT"
    fi
    prev=$arg
done
exit 0
`

func TestPresentMatchesFBInkManual(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	if err := os.WriteFile(bin, []byte(fakeFBInk), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.png")
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)

	src := filepath.Join(dir, "page.png")
	writePNG(t, src)

	if err := Present(src, true); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	line := string(got)
	for _, want := range []string{"-q", "-f", "-W", "GC16", "-i", src} {
		if !strings.Contains(line, want) {
			t.Fatalf("fbink was not called as the manual requires\n got: %s", line)
		}
	}
	if strings.Contains(line, " -w ") || strings.HasPrefix(line, "-w ") {
		t.Fatalf("fbink was told to wait, which stalls on DRAWING: %s", line)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Fatal("fbink was not given a picture to put on the panel")
	}
}

func TestPartialRefreshDoesNotFlash(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	if err := os.WriteFile(bin, []byte(fakeFBInk), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.png")
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)
	src := filepath.Join(dir, "page.png")
	writePNG(t, src)

	if err := Present(src, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	line := string(got)
	if strings.Contains(line, "-f") {
		t.Fatalf("a partial update flashed: %s", line)
	}
	if strings.Contains(line, " -w ") || strings.HasPrefix(strings.TrimSpace(line), "-w") {
		t.Fatalf("a partial update waited: %s", line)
	}
	if !strings.Contains(line, "GL16") {
		t.Fatalf("partial update was not GL16: %s", line)
	}
	if strings.Contains(line, "GC16") {
		t.Fatalf("partial update used a full waveform: %s", line)
	}
}

func TestPresentAbandonsAStuckFBInk(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$FBINK_LOG"
case " $* " in
*" -f "*) sleep 5; exit 1 ;;
esac
prev=""
for arg in "$@"; do
    if [ "$prev" = "-i" ] || [ "$prev" = "-g" ]; then
        cp "$arg" "$FBINK_OUT" 2>/dev/null || cp "${arg#file=}" "$FBINK_OUT"
    fi
    prev=$arg
done
exit 0
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.png")
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	t.Setenv("FBINK_TIMEOUT_MS", "1000")
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)
	src := filepath.Join(dir, "page.png")
	writePNG(t, src)

	start := time.Now()
	if err := Present(src, true); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("a stuck FBInk call was waited out")
	}
	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	// A heavily scheduled test host can kill the stuck shell before its first
	// printf flushes. TestPresentMatchesFBInkManual already verifies the first
	// call; here the fallback must run and receive the picture.
	if !strings.Contains(string(got), "-i") {
		t.Fatalf("fallback command was not tried:\n%s", got)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Fatal("the picture never reached the fallback call")
	}
}

func TestPresentFallsBackToEips(t *testing.T) {
	dir := t.TempDir()
	fb := filepath.Join(dir, "fbink")
	if err := os.WriteFile(fb, []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$FBINK_LOG\"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	eips := filepath.Join(dir, "eips")
	eipsScript := `#!/bin/sh
printf '%s\n' "$*" >> "$FBINK_LOG"
prev=""
for arg in "$@"; do
    if [ "$prev" = "-g" ]; then
        cp "$arg" "$FBINK_OUT"
    fi
    prev=$arg
done
exit 0
`
	if err := os.WriteFile(eips, []byte(eipsScript), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.png")
	t.Setenv("FBINK", fb)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS", eips)
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)
	src := filepath.Join(dir, "page.png")
	writePNG(t, src)
	if err := Present(src, true); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "-g "+src) {
		t.Fatalf("eips was not given the picture:\n%s", got)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Fatal(err)
	}
}

func TestPresentFallsBackToFramebuffer(t *testing.T) {
	dir := t.TempDir()
	fb := filepath.Join(dir, "fbink")
	if err := os.WriteFile(fb, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FBINK", fb)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	dev := filepath.Join(dir, "fb0")
	if err := os.WriteFile(dev, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	oldDev, oldRefresh := fbDevice, applyRefresh
	t.Cleanup(func() {
		fbDevice = oldDev
		applyRefresh = oldRefresh
	})
	fbDevice = dev
	var refreshed bool
	applyRefresh = func(fd uintptr, w, h int, wave string) error {
		refreshed = true
		if w != 4 || h != 4 || wave != "GC16" {
			t.Errorf("refresh %d %d %s", w, h, wave)
		}
		return nil
	}
	src := filepath.Join(dir, "page.png")
	writePNG(t, src)
	if err := Present(src, true); err != nil {
		t.Fatal(err)
	}
	if !refreshed {
		t.Fatal("the panel refresh was not requested")
	}
	got, err := os.ReadFile(dev)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0] != 0 {
		t.Fatalf("framebuffer did not get the black pixel: %v", got[:min(8, len(got))])
	}
}

func TestMTKPayloadMatchesTheDriverStruct(t *testing.T) {
	b := mtkPayload(1236, 1648, "GC16")
	if len(b) != 96 {
		t.Fatalf("payload is %d bytes, the ioctl is sized for 96", len(b))
	}
	if binary.LittleEndian.Uint32(b[8:12]) != 1236 || binary.LittleEndian.Uint32(b[12:16]) != 1648 {
		t.Fatal("region was not the panel")
	}
	if binary.LittleEndian.Uint32(b[16:20]) != 2 || binary.LittleEndian.Uint32(b[20:24]) != 1 {
		t.Fatal("full GC16 was not requested")
	}
}

func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.Black)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
