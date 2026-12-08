package render

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

	"foundation-terminal/internal/bundle"
	xdraw "golang.org/x/image/draw"
)

var (
	plateMu    sync.Mutex
	plateCache = map[string]image.Image{}
	plateOrder []string
)

func cachePlateLocked(key string, src image.Image) image.Image {
	plateCache[key] = src
	plateOrder = append(plateOrder, key)
	if len(plateOrder) > 2 {
		delete(plateCache, plateOrder[0])
		plateOrder = plateOrder[1:]
	}
	return src
}

func plateImage(name string) image.Image {
	// The architectural plate is not painted. The file may remain on disk.
	if name == "banner" {
		return nil
	}
	plateMu.Lock()
	defer plateMu.Unlock()
	if im, ok := plateCache[name]; ok {
		return im
	}
	b, err := bundle.Walls.ReadFile("walls/" + name + ".png")
	if err != nil {
		return nil
	}
	src, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return cachePlateLocked(name, src)
}

// BlitPlate copies a rectangle of a stored plate. A panel-sized plate
// copied from 0,0 is the file itself.
func (c *Canvas) BlitPlate(name string, sx, sy, dx, dy, w, h int) bool {
	src := plateImage(name)
	if src == nil || w < 1 || h < 1 {
		return false
	}
	draw.Draw(c.Image(), image.Rect(dx, dy, dx+w, dy+h), src, image.Pt(sx, sy), draw.Src)
	return true
}

// PlateDark reports whether a stored plate is dark enough that type drawn
// on it should be light. Plates drawn in code are not photographs.
func PlateDark(name string) bool {
	src := plateImage(name)
	if src == nil {
		return false
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return false
	}
	sx, sy := w/24, h/32
	if sx < 1 {
		sx = 1
	}
	if sy < 1 {
		sy = 1
	}
	var sum, n int
	for y := b.Min.Y; y < b.Max.Y; y += sy {
		for x := b.Min.X; x < b.Max.X; x += sx {
			r, g, bl, _ := src.At(x, y).RGBA()
			sum += (19595*int(r>>8) + 38470*int(g>>8) + 7471*int(bl>>8)) >> 16
			n++
		}
	}
	if n == 0 {
		return false
	}
	return sum/n < 128
}

func WallpaperNames() []string {
	return []string{
		"redact", "redact-b", "redact-c",
		"ebook-complete", "ebook-tomes", "ebook-monthly", "ebook-wanderers",
		"seal", "site19", "dossier", "chamber", "classes",
		"camera", "plan", "lab", "restricted", "minimal",
		"scp173", "scp049", "scp096", "scp682", "scp914", "o5", "emergency",
	}
}

// PaintWallpaper draws a full-bleed plate in the canvas's current transform.
// Callers that need a thumbnail should render at native size and scale the image.
func PaintWallpaper(c *Canvas, name string) {
	if name == "" || name == "banner" {
		name = "seal"
	}
	if paintPlate(c, name) {
		return
	}
	switch name {
	case "site19":
		plate(c, "SITE-19", "PRIMARY CONTAINMENT", "sites")
	case "dossier":
		dossier(c)
	case "chamber":
		chamber(c)
	case "classes":
		classSheet(c)
	case "camera":
		camera(c)
	case "plan":
		plan(c)
	case "lab":
		lab(c)
	case "restricted":
		restricted(c)
	case "minimal":
		minimal(c)
	case "scp173", "scp049", "scp096", "scp682", "scp914":
		famous(c, name)
	case "o5":
		o5(c)
	case "emergency":
		emergency(c)
	default:
		plate(c, "SCP FOUNDATION", "ARCHIVAL TERMINAL", "seal")
	}
}

// PaintSleep draws one of the plates Jason sent for the suspended screen,
// including the architectural banner. Boot and home do not use this.
func PaintSleep(c *Canvas, name string) {
	if name == "" {
		name = "banner"
	}
	if src := sleepImage(name); src != nil {
		paintImage(c, src)
		return
	}
	if name == "banner" {
		if src := sleepImage("redact"); src != nil {
			paintImage(c, src)
			return
		}
	}
	PaintWallpaper(c, name)
}

func sleepImage(name string) image.Image {
	plateMu.Lock()
	defer plateMu.Unlock()
	key := "sleep:" + name
	if im, ok := plateCache[key]; ok {
		return im
	}
	b, err := bundle.Walls.ReadFile("walls/" + name + ".png")
	if err != nil {
		return nil
	}
	src, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return cachePlateLocked(key, src)
}

func paintImage(c *Canvas, src image.Image) {
	b := src.Bounds()
	if b.Dx() == W && b.Dy() == H {
		draw.Draw(c.Image(), image.Rect(0, 0, W, H), src, b.Min, draw.Src)
		return
	}
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	draw.Draw(c.Image(), dst.Bounds(), dst, image.Point{}, draw.Src)
}

func paintPlate(c *Canvas, name string) bool {
	src := plateImage(name)
	if src == nil {
		return false
	}
	b := src.Bounds()
	if b.Dx() == W && b.Dy() == H {
		draw.Draw(c.Image(), image.Rect(0, 0, W, H), src, b.Min, draw.Src)
		return true
	}
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	draw.Draw(c.Image(), dst.Bounds(), dst, image.Point{}, draw.Src)
	return true
}

func plate(c *Canvas, title, sub, icon string) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(0, 0, W, 28, t.Oxide)
	c.Rect(0, H-28, W, 28, t.Oxide)
	c.Icon(icon, 418, 360, 400, t.Bone, t.Bg)
	c.Tracked("sansSemi", 36, "SCP FOUNDATION", 330, 860, 4, t.Bone)
	c.Label("sansBold", 72, title, 180, 940, t.Bone)
	c.DoubleRule(280, 1060, 680, t.Bone)
	c.Tracked("sans", 32, sub, 360, 1100, 3, t.Dim)
}

func dossier(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(90, 120, W-180, H-240, t.BgAlt)
	c.Stroke(90, 120, W-180, H-240, 4, t.Bone)
	c.Rect(90, 120, W-180, 160, t.Plate)
	c.Tracked("sansSemi", 28, "FILE", 130, 160, 3, t.PlateFg)
	c.Label("sansBold", 64, "CLASSIFIED", 130, 210, t.PlateFg)
	c.Label("mono", 32, "FT-PW5  /  DOSSIER", 130, 340, t.Bone)
	for i := 0; i < 6; i++ {
		y := 460 + float64(i)*90
		c.Rect(150, y, 700, 28, t.Line2)
		if i%2 == 0 {
			c.Rect(150, y, 280, 28, t.Bone)
		}
	}
	c.Label("sans", 28, "EXCERPT ONLY  ·  SOURCE EPUB UNTOUCHED", 150, 1100, t.Dim)
}

func chamber(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Stroke(160, 280, 916, 900, 6, t.Bone)
	c.Stroke(280, 420, 676, 620, 4, t.Bone2)
	c.Rect(560, 280, 120, 40, t.Bg)
	c.Rect(600, 250, 40, 80, t.Oxide)
	c.Label("sansSemi", 28, "CONTAINMENT CELL", 160, 200, t.Bone)
	c.Label("mono", 24, "PLAN  ·  NOT TO SCALE", 160, 1220, t.Dim)
}

func classSheet(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Tracked("sansSemi", 28, "OBJECT CLASSES", 80, 80, 3, t.Bone)
	names := []string{"safe", "euclid", "keter", "thaumiel", "apollyon", "archon", "explained", "neutralized", "pending", "esoteric", "decommissioned", "unclassified"}
	for i, n := range names {
		col := i % 3
		row := i / 3
		x := 80 + float64(col)*380
		y := 180 + float64(row)*340
		c.Rect(x, y, 340, 300, t.BgAlt)
		c.Icon(n, x+70, y+30, 200, t.Bone, t.BgAlt)
		c.Label("sansSemi", 24, n, x+24, y+250, t.Bone)
	}
}

func camera(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	m := 70.0
	c.Rect(m, m, 80, 8, t.Bone)
	c.Rect(m, m, 8, 80, t.Bone)
	c.Rect(W-m-80, m, 80, 8, t.Bone)
	c.Rect(W-m-8, m, 8, 80, t.Bone)
	c.Rect(m, H-m-8, 80, 8, t.Bone)
	c.Rect(m, H-m-80, 8, 80, t.Bone)
	c.Rect(W-m-80, H-m-8, 80, 8, t.Bone)
	c.Rect(W-m-8, H-m-80, 8, 80, t.Bone)
	c.Label("mono", 28, "CAM-19  ·  LOCAL  ·  NO FEED", 90, 120, t.Dim)
	c.Icon("seal", 418, 620, 400, t.Line2, t.Bg)
}

func plan(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.SetLine(t.Bone, 4)
	c.Stroke(120, 200, 1000, 1100, 4, t.Bone)
	c.Rect(120, 680, 1000, 16, t.Bone)
	c.Rect(560, 200, 16, 1100, t.Bone)
	c.Rect(200, 300, 280, 200, t.Bg)
	c.Stroke(200, 300, 280, 200, 3, t.Bone2)
	c.Rect(700, 860, 300, 240, t.Bg)
	c.Stroke(700, 860, 300, 240, 3, t.Oxide)
	c.Label("sansSemi", 26, "FACILITY DIAGRAM", 120, 140, t.Bone)
}

func lab(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(0, 980, W, 280, t.BgAlt)
	c.Rect(80, 980, W-160, 8, t.Bone)
	for i := 0; i < 5; i++ {
		x := 140 + float64(i)*200
		c.Stroke(x, 700, 120, 280, 4, t.Bone)
		c.Rect(x+30, 640, 60, 60, t.Bone)
	}
	c.Label("sansSemi", 28, "RESEARCH BAY", 80, 160, t.Bone)
	c.Label("mono", 24, "BENCH  ·  NO APPARATUS DETAIL", 80, 210, t.Dim)
}

func restricted(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Hatch(0, 0, W, 220, 14, t.Line2)
	c.Rect(0, 220, W, 8, t.Oxide)
	c.Tracked("sansBold", 48, "RESTRICTED", 180, 420, 6, t.Bone)
	c.Label("sans", 32, "SITE DESIGNATION REDACTED", 180, 520, t.Dim)
	c.Rect(180, 620, 700, 48, t.Bone)
	c.Rect(180, 700, 480, 48, t.Bone)
	c.Label("sans", 24, "INTERFACE PLATE  ·  NOT A DOSSIER", 180, 820, t.Dim)
}

func minimal(c *Canvas) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(0, 0, 24, H, t.Oxide)
	c.Tracked("sansSemi", 28, "SCP FOUNDATION", 80, 700, 4, t.Bone)
	c.Rect(80, 780, 420, 6, t.Bone)
	c.Label("sans", 26, "ARCHIVAL TERMINAL", 80, 820, t.Dim)
}

func famous(c *Canvas, name string) {
	t := c.Theme
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(0, 0, W, 20, t.Oxide)
	icon := map[string]string{
		"scp173": "scp173", "scp049": "scp049", "scp096": "scp096",
		"scp682": "scp682", "scp914": "scp914",
	}[name]
	des := map[string]string{
		"scp173": "SCP-173", "scp049": "SCP-049", "scp096": "SCP-096",
		"scp682": "SCP-682", "scp914": "SCP-914",
	}[name]
	c.Icon(icon, 318, 280, 600, t.Bone, t.Bg)
	c.Label("sansBold", 80, des, 360, 980, t.Bone)
	c.DoubleRule(300, 1100, 640, t.Bone)
	c.Tracked("sans", 28, "ARCHIVAL PLATE", 420, 1140, 3, t.Dim)
}

func o5(c *Canvas) {
	c.Rect(0, 0, W, H, rgb(236, 232, 224))
	c.Rect(80, 780, W-160, 3, rgb(20, 18, 16))
	c.Tracked("sans", 32, "O5", 540, 700, 8, rgb(20, 18, 16))
	c.Label("serif", 36, "Overwatch interface", 380, 820, rgb(20, 18, 16))
}

func emergency(c *Canvas) {
	t := Terminal()
	c.Rect(0, 0, W, H, t.Bg)
	c.Rect(0, 520, W, 360, t.Oxide)
	c.Tracked("sansBold", 42, "CONTAINMENT", 180, 600, 4, t.Ink)
	c.Label("sansBold", 64, "EMERGENCY", 180, 680, t.Ink)
	c.Label("sans", 28, "FORM SPECIMEN  ·  NOT A LIVE ALERT", 180, 940, t.Dim)
}

func (c *Canvas) SetLine(col color.Color, w float64) {
	c.DC.SetColor(col)
	c.DC.SetLineWidth(w)
}
