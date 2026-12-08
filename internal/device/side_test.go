package device

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestSideMarkStaysOnTheReadingColumn(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	if err := os.WriteFile(bin, []byte(fakeFBInk), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(dir, "args.txt")
	outPath := filepath.Join(dir, "seen.pgm")
	plate := filepath.Join(dir, "frame.pgm")
	g := image.NewGray(image.Rect(0, 0, 400, 900))
	for i := range g.Pix {
		g.Pix[i] = 230
	}
	if err := writeGrayPGM(plate, g); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	t.Setenv("FBINK_LOG", logPath)
	t.Setenv("FBINK_OUT", outPath)
	oldFrame, oldSide := framePath, sidePath
	framePath = plate
	sidePath = filepath.Join(dir, "side.pgm")
	t.Cleanup(func() {
		framePath = oldFrame
		sidePath = oldSide
	})

	SideMark()

	f, err := os.Open(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, err := decodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	ink := 0
	for y := 700; y < 820 && y < im.Bounds().Dy(); y++ {
		for x := 150; x < 270 && x < im.Bounds().Dx(); x++ {
			r, _, _, _ := im.At(x, y).RGBA()
			if r>>8 < 80 {
				ink++
			}
		}
	}
	if ink < 20 {
		t.Fatalf("the sidebar mark was not drawn (%d dark pixels)", ink)
	}
	r, _, _, _ := im.At(200, 400).RGBA()
	if r>>8 < 200 {
		t.Fatalf("the page center was covered (%d)", r>>8)
	}
}
