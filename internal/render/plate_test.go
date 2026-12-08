package render

import "testing"

func TestRedactedPlatesStaySelectable(t *testing.T) {
	names := WallpaperNames()
	if len(names) < 3 || names[0] != "redact" || names[1] != "redact-b" || names[2] != "redact-c" {
		t.Fatalf("picker %v", names)
	}
	for _, name := range names {
		if name == "banner" {
			t.Fatal("architectural banner is not a selectable plate")
		}
	}
	c := NewPlain(Terminal())
	PaintWallpaper(c, "banner")
	r, _, _, _ := c.Image().At(400, 800).RGBA()
	if r>>8 < 180 {
		t.Fatalf("banner request painted a dark plate (%d)", r>>8)
	}
}
