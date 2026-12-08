package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"foundation-terminal/internal/bundle"
	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	W = 1236
	H = 1648
)

type Theme struct {
	ID      string
	Name    string
	Kicker  string
	Bg      color.NRGBA
	BgAlt   color.NRGBA
	Bone    color.NRGBA
	Bone2   color.NRGBA
	Dim     color.NRGBA
	Ink     color.NRGBA
	Ink2    color.NRGBA
	Line    color.NRGBA
	Line2   color.NRGBA
	Oxide   color.NRGBA
	Plate   color.NRGBA
	PlateFg color.NRGBA
	Dark    bool
	Hatch   bool
	Sparse  bool // O5: fewer ornaments, same information
}

func Themes() []Theme {
	return []Theme{Terminal(), Archival(), Restricted(), Medical(), O5(), Emergency()}
}

func ByID(id string) Theme {
	for _, t := range Themes() {
		if t.ID == id {
			return t
		}
	}
	return Terminal()
}

func g(v uint8) color.NRGBA { return color.NRGBA{v, v, v, 255} }

func Terminal() Theme {
	return Theme{
		ID: "terminal", Name: "CASE FILE", Kicker: "SCP FOUNDATION",
		Bg: rgb(244, 239, 228), BgAlt: rgb(232, 225, 210),
		Bone: g(16), Bone2: g(36), Dim: g(80),
		Ink: g(16), Ink2: g(48),
		Line: g(16), Line2: g(168),
		Oxide: g(16), Plate: rgb(244, 239, 228), PlateFg: g(16),
		Dark: false,
	}
}

func Archival() Theme {
	return Theme{
		ID: "archival", Name: "FOUNDATION ARCHIVAL", Kicker: "ARCHIVAL NETWORK  ·  PAPER FILE",
		Bg: rgb(232, 226, 214), BgAlt: rgb(220, 214, 200),
		Bone: rgb(16, 15, 13), Bone2: rgb(48, 44, 38), Dim: rgb(74, 68, 60),
		Ink: rgb(232, 226, 214), Ink2: rgb(196, 189, 176),
		Line: rgb(16, 15, 13), Line2: rgb(150, 142, 128),
		Oxide: g(16), Plate: g(16), PlateFg: g(236),
		Dark: false,
	}
}

func Restricted() Theme {
	t := Terminal()
	t.ID, t.Name = "restricted", "RESTRICTED TERMINAL"
	t.Kicker = "SITE-██  ·  RESTRICTED ARCHIVE"
	t.Hatch = true
	t.Oxide = g(16)
	return t
}

func Medical() Theme {
	return Theme{
		ID: "medical", Name: "MEDICAL DIVISION", Kicker: "SITE-17  ·  MEDICAL DIVISION",
		Bg: rgb(226, 230, 228), BgAlt: rgb(210, 216, 214),
		Bone: rgb(18, 28, 26), Bone2: rgb(40, 58, 54), Dim: rgb(62, 82, 76),
		Ink: rgb(226, 230, 228), Ink2: rgb(190, 200, 196),
		Line: rgb(18, 28, 26), Line2: rgb(140, 156, 150),
		Oxide: g(16), Plate: g(18), PlateFg: g(236),
		Dark: false,
	}
}

func O5() Theme {
	t := Terminal()
	t.ID, t.Name = "o5", "O5 COUNCIL"
	t.Kicker = "OVERWATCH  ·  O5"
	t.Sparse = true
	return t
}

func Emergency() Theme {
	t := Terminal()
	t.ID, t.Name = "emergency", "CONTAINMENT EMERGENCY"
	t.Kicker = "EMERGENCY  ·  CONTAINMENT"
	t.Oxide = g(16)
	t.Plate = g(16)
	t.PlateFg = g(236)
	return t
}

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{r, g, b, 255} }

type Hot struct {
	R  image.Rectangle
	ID string
}

type Canvas struct {
	DC    *gg.Context
	Theme Theme
	Hot   []Hot
	faces map[string]font.Face
	fonts map[string]*opentype.Font
}

func New(theme Theme) *Canvas { return newCanvas(theme, true) }

func NewPlain(theme Theme) *Canvas { return newCanvas(theme, false) }

func newCanvas(theme Theme, spine bool) *Canvas {
	dc := gg.NewContext(W, H)
	c := &Canvas{DC: dc, Theme: theme, faces: map[string]font.Face{}, fonts: map[string]*opentype.Font{}}
	c.mustFont("sans", bundle.Sans)
	c.mustFont("sansMed", bundle.SansMed)
	c.mustFont("sansSemi", bundle.SansSemi)
	c.mustFont("sansBold", bundle.SansBold)
	c.mustFont("serif", bundle.Serif)
	c.mustFont("serifBold", bundle.SerifBold)
	c.mustFont("mono", bundle.Mono)
	c.mustFont("monoBold", bundle.MonoBold)
	c.mustFont("display", bundle.Display)
	c.reset(theme, spine)
	return c
}

// Reset prepares a canvas for another complete frame without allocating a new
// panel-sized image or discarding its font and glyph caches. The returned image
// from the previous frame is reused; callers must finish with it before Reset.
func (c *Canvas) Reset(theme Theme) {
	c.reset(theme, true)
}

func (c *Canvas) reset(theme Theme, spine bool) {
	c.DC = gg.NewContextForRGBA(c.Image())
	c.Theme = theme
	c.Hot = c.Hot[:0]
	c.Clear(theme.Bg)
	if !spine || !theme.Dark {
		if spine && !theme.Dark {
			c.Rect(0, 0, 4, H, theme.Line)
		}
		return
	}
	if theme.Hatch {
		c.Hatch(0, 0, 18, H, 7, theme.Line)
	} else if !theme.Sparse {
		c.Rect(0, 0, 8, H, theme.Line)
	} else {
		c.Rect(0, 0, 4, H, theme.Line)
	}
}

var (
	parsedMu sync.Mutex
	parsed   = map[string]*opentype.Font{}
)

func (c *Canvas) mustFont(name string, b []byte) {
	parsedMu.Lock()
	f := parsed[name]
	parsedMu.Unlock()
	if f == nil {
		var err error
		f, err = opentype.Parse(b)
		if err != nil {
			panic(err)
		}
		parsedMu.Lock()
		if old := parsed[name]; old != nil {
			f = old
		} else {
			parsed[name] = f
		}
		parsedMu.Unlock()
	}
	c.fonts[name] = f
}

func (c *Canvas) face(name string, size float64) font.Face {
	key := fmt.Sprintf("%s/%.1f", name, size)
	if f, ok := c.faces[key]; ok {
		return f
	}
	src := c.fonts[name]
	if src == nil {
		src = c.fonts["sans"]
	}
	face, err := opentype.NewFace(src, &opentype.FaceOptions{
		Size: size, DPI: 72, Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
	c.faces[key] = face
	return face
}

func (c *Canvas) Image() *image.RGBA { return c.DC.Image().(*image.RGBA) }

// FitImage draws im inside the rectangle, scaled down to fit, centered.
func (c *Canvas) FitImage(im image.Image, x, y, w, h float64) {
	if im == nil || w < 4 || h < 4 {
		return
	}
	b := im.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	if sw < 1 || sh < 1 {
		return
	}
	scale := w / sw
	if sh*scale > h {
		scale = h / sh
	}
	dw, dh := sw*scale, sh*scale
	dst := image.NewRGBA(image.Rect(0, 0, int(dw), int(dh)))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, b, xdraw.Over, nil)
	ox := int(x + (w-dw)/2)
	oy := int(y + (h-dh)/2)
	draw.Draw(c.Image(), image.Rect(ox, oy, ox+int(dw), oy+int(dh)), dst, image.Point{}, draw.Over)
}

// CoverImage fills the rectangle, cropping whatever does not fit.
func (c *Canvas) CoverImage(im image.Image, x, y, w, h float64) {
	if im == nil || w < 4 || h < 4 {
		return
	}
	b := im.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	if sw < 1 || sh < 1 {
		return
	}
	scale := w / sw
	if sh*scale < h {
		scale = h / sh
	}
	dw, dh := int(sw*scale+0.5), int(sh*scale+0.5)
	if dw < 1 || dh < 1 {
		return
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, b, xdraw.Over, nil)
	sx := (dw - int(w)) / 2
	sy := (dh - int(h)) / 2
	if sx < 0 {
		sx = 0
	}
	if sy < 0 {
		sy = 0
	}
	draw.Draw(c.Image(), image.Rect(int(x), int(y), int(x+w), int(y+h)), dst, image.Pt(sx, sy), draw.Src)
}

func (c *Canvas) Clear(col color.Color) {
	c.DC.SetColor(col)
	c.DC.Clear()
}

// Rect fills an axis-aligned rectangle. The vector path a general fill uses
// costs a rasterizer run per rectangle; a terminal page is hundreds of them.
func (c *Canvas) Rect(x, y, w, h float64, col color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if opaque, ok := col.(color.NRGBA); ok && opaque.A == 255 {
		x0 := int(math.Floor(x))
		y0 := int(math.Floor(y))
		x1 := int(math.Ceil(x + w))
		y1 := int(math.Ceil(y + h))
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 > W {
			x1 = W
		}
		if y1 > H {
			y1 = H
		}
		if x1 <= x0 || y1 <= y0 {
			return
		}
		im := c.Image()
		dp := im.Pix
		stride := im.Stride
		for yy := y0; yy < y1; yy++ {
			i := yy*stride + x0*4
			for xx := x0; xx < x1; xx++ {
				dp[i] = opaque.R
				dp[i+1] = opaque.G
				dp[i+2] = opaque.B
				dp[i+3] = 255
				i += 4
			}
		}
		return
	}
	c.DC.SetColor(col)
	c.DC.DrawRectangle(x, y, w, h)
	c.DC.Fill()
}

func (c *Canvas) Stroke(x, y, w, h, lw float64, col color.Color) {
	c.DC.SetColor(col)
	c.DC.SetLineWidth(lw)
	c.DC.DrawRectangle(x+lw/2, y+lw/2, w-lw, h-lw)
	c.DC.Stroke()
}

func (c *Canvas) Line(x1, y1, x2, y2, lw float64, col color.Color) {
	c.DC.SetColor(col)
	c.DC.SetLineWidth(lw)
	c.DC.DrawLine(x1, y1, x2, y2)
	c.DC.Stroke()
}

func (c *Canvas) DoubleRule(x, y, w float64, col color.Color) {
	c.Rect(x, y, w, 3, col)
	c.Rect(x, y+6, w, 1, col)
}

func (c *Canvas) Hatch(x, y, w, h, gap float64, col color.Color) {
	if gap < 4 {
		gap = 4
	}
	c.DC.SetColor(col)
	c.DC.SetLineWidth(2)
	for yy := y - w; yy < y+h; yy += gap {
		x1, y1 := x, yy
		x2, y2 := x+w, yy+w
		if y1 < y {
			d := y - y1
			x1 += d
			y1 = y
		}
		if y2 > y+h {
			d := y2 - (y + h)
			x2 -= d
			y2 = y + h
		}
		if x2 < x || x1 > x+w || y2 < y || y1 > y+h {
			continue
		}
		c.DC.DrawLine(x1, y1, x2, y2)
	}
	c.DC.Stroke()
}

func (c *Canvas) Hit(x, y, w, h int, id string) {
	if id == "" || w <= 0 || h <= 0 {
		return
	}
	c.Hot = append(c.Hot, Hot{R: image.Rect(x, y, x+w, y+h), ID: id})
}

func (c *Canvas) HitAt(x, y int) string {
	return HitTest(c.Hot, x, y)
}

func HitTest(hot []Hot, x, y int) string {
	id := ""
	for _, h := range hot {
		if x >= h.R.Min.X && x < h.R.Max.X && y >= h.R.Min.Y && y < h.R.Max.Y {
			id = h.ID
		}
	}
	return id
}

func (c *Canvas) measure(face font.Face, s string) float64 {
	return float64(font.MeasureString(face, s)) / 64
}

func (c *Canvas) TextWidth(fontName string, size float64, s string) float64 {
	return c.measure(c.face(fontName, size), s)
}

func (c *Canvas) Triangle(x, y, s float64, col color.Color) {
	c.DC.SetColor(col)
	c.DC.NewSubPath()
	c.DC.MoveTo(x, y)
	c.DC.LineTo(x+s, y+s*0.55)
	c.DC.LineTo(x, y+s*1.1)
	c.DC.ClosePath()
	c.DC.Fill()
}

func (c *Canvas) Label(fontName string, size float64, s string, x, y float64, col color.Color) (w, h float64) {
	if s == "" {
		return 0, size
	}
	face := c.face(fontName, size)
	m := face.Metrics()
	ascent := m.Ascent.Ceil()
	descent := m.Descent.Ceil()
	d := &font.Drawer{
		Dst:  c.Image(),
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(int(math.Round(x)), int(math.Round(y))+ascent),
	}
	d.DrawString(s)
	return c.measure(face, s), float64(ascent + descent)
}

func (c *Canvas) LabelRight(fontName string, size float64, s string, right, y float64, col color.Color) {
	face := c.face(fontName, size)
	w := c.measure(face, s)
	c.Label(fontName, size, s, right-w, y, col)
}

func (c *Canvas) Tracked(fontName string, size float64, s string, x, y, track float64, col color.Color) float64 {
	face := c.face(fontName, size)
	cx := x
	for _, r := range s {
		ch := string(r)
		c.Label(fontName, size, ch, cx, y, col)
		cx += c.measure(face, ch) + track
	}
	return cx - x
}

func (c *Canvas) Fit(fontName string, size float64, s string, maxW float64) string {
	face := c.face(fontName, size)
	if c.measure(face, s) <= maxW {
		return s
	}
	ellipsis := "…"
	lo, hi := 0, len([]rune(s))
	rs := []rune(s)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		try := string(rs[:mid]) + ellipsis
		if c.measure(face, try) <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo <= 0 {
		return ellipsis
	}
	return string(rs[:lo]) + ellipsis
}

func (c *Canvas) Wrap(fontName string, size float64, s string, maxW float64) []string {
	face := c.face(fontName, size)
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := ""
	for _, w := range words {
		try := w
		if cur != "" {
			try = cur + " " + w
		}
		if c.measure(face, try) <= maxW {
			cur = try
			continue
		}
		if cur != "" {
			lines = append(lines, cur)
		}
		if c.measure(face, w) <= maxW {
			cur = w
			continue
		}
		// hard break
		rs := []rune(w)
		buf := ""
		for _, r := range rs {
			t := buf + string(r)
			if c.measure(face, t) > maxW && buf != "" {
				lines = append(lines, buf)
				buf = string(r)
			} else {
				buf = t
			}
		}
		cur = buf
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func (c *Canvas) Paragraph(fontName string, size, leading float64, s string, x, y, maxW float64, col color.Color, maxLines int) float64 {
	lines := c.Wrap(fontName, size, s, maxW)
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = c.Fit(fontName, size, lines[maxLines-1], maxW)
	}
	for _, ln := range lines {
		c.Label(fontName, size, ln, x, y, col)
		y += leading
	}
	return y
}

// Gray16 quantizes to 16 levels for an e-ink check. No dither.
func Gray16(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	s, d := src.Pix, dst.Pix
	n := len(s)
	if len(d) < n {
		n = len(d)
	}
	for i := 0; i+3 < n; i += 4 {
		y8 := (19595*uint32(s[i]) + 38470*uint32(s[i+1]) + 7471*uint32(s[i+2]) + 1<<15) >> 16
		q := uint8((y8 / 17) * 17)
		d[i], d[i+1], d[i+2], d[i+3] = q, q, q, 255
	}
	return dst
}
