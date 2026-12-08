package device

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWaitMarkIsOneCenteredPlate(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	if err := os.WriteFile(bin, []byte(fakeFBInk), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.pgm")
	plate := filepath.Join(dir, "emblem.pgm")
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)
	old := markPath
	markPath = plate
	t.Cleanup(func() { markPath = old })

	WaitMark()

	got, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	line := string(got)
	if strings.Count(line, "\n") != 1 {
		t.Fatalf("the emblem was drawn more than once:\n%s", line)
	}
	if strings.Contains(line, "-f") || strings.Contains(line, " -w ") || strings.HasPrefix(strings.TrimSpace(line), "-w") {
		t.Fatalf("the emblem flashed or waited: %s", line)
	}
	if !strings.Contains(line, "GL16") {
		t.Fatalf("the emblem was not a partial update: %s", line)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "foundation-spin-*"))
	if len(matches) != 0 {
		t.Fatalf("spin frames were built: %v", matches)
	}

	f, err := os.Open(plate)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, err := decodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	b := im.Bounds()
	if b.Dx() != 1236 || b.Dy() != 1648 {
		t.Fatalf("plate %v", b)
	}
	minx, miny := b.Dx(), b.Dy()
	maxx, maxy := -1, -1
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, _, _, _ := im.At(x, y).RGBA()
			if r>>8 < 80 {
				if x < minx {
					minx = x
				}
				if y < miny {
					miny = y
				}
				if x > maxx {
					maxx = x
				}
				if y > maxy {
					maxy = y
				}
			}
		}
	}
	if maxx < 0 {
		t.Fatal("the emblem was not drawn")
	}
	cx := (minx + maxx) / 2
	cy := (miny + maxy) / 2
	if abs(cx-1236/2) > 6 || abs(cy-1648/2) > 6 {
		t.Fatalf("emblem center %d,%d, panel center %d,%d, box (%d,%d)-(%d,%d)", cx, cy, 1236/2, 1648/2, minx, miny, maxx, maxy)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
