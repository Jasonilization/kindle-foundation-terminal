package render

import (
	"bytes"
	"image/png"
	"testing"

	"foundation-terminal/internal/bundle"
)

func TestOfficialEbookCoversAreFullResolutionPanelPlates(t *testing.T) {
	covers := []string{"ebook-complete", "ebook-tomes", "ebook-monthly", "ebook-wanderers"}
	names := WallpaperNames()
	for _, cover := range covers {
		found := false
		for _, name := range names {
			if name == cover {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s is not selectable", cover)
		}
		raw, err := bundle.Walls.ReadFile("walls/" + cover + ".png")
		if err != nil {
			t.Errorf("read %s: %v", cover, err)
			continue
		}
		im, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("decode %s: %v", cover, err)
			continue
		}
		if im.Bounds().Dx() != W || im.Bounds().Dy() != H {
			t.Errorf("%s dimensions = %v, want %dx%d", cover, im.Bounds(), W, H)
		}
		c := NewPlain(Terminal())
		PaintWallpaper(c, cover)
		// The center of every supplied cover is artwork, not the generated
		// fallback's bone-colored ARCHIVAL TERMINAL plate.
		r, g, b, _ := c.Image().At(W/2, H/2).RGBA()
		if r>>8 == 244 && g>>8 == 239 && b>>8 == 228 {
			t.Errorf("%s used the generated fallback", cover)
		}
	}
}
