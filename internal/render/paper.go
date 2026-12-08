package render

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"sync"
	"unsafe"
)

// A sheet is the paper the terminal is printed on. It is generated per page
// from that page's seed, then pressed into the flat stock colours so the
// grain runs under the ink. There are no stains drawn on top of the type,
// and no hairlines: those read as blood and scratches once the page is scaled.

type sheetKey struct {
	seed    int64
	r, g, b uint8
	wear    int
}

// A sheet is stored as offsets from the stock colour, not as a second RGBA
// panel. PressPaper runs over two million pixels on every interaction.
type deltaSheet struct {
	d    []int8
	warm int8
}

var (
	sheetMu     sync.Mutex
	sheetCache  = map[sheetKey]*deltaSheet{}
	sheetOrder  []sheetKey
	sheetBuilds int
	paperClamp  = newPaperClamp()
)

// newPaperClamp covers a byte plus two signed deltas. The offset makes every
// possible sum a valid index, so the pixel loop needs no saturation branches.
func newPaperClamp() [768]uint8 {
	var table [768]uint8
	for i := range table {
		table[i] = clamp8(i - 256)
	}
	return table
}

// SheetBuilds is how many sheets were milled. A repeated key must not increase it.
func SheetBuilds() int {
	sheetMu.Lock()
	defer sheetMu.Unlock()
	return sheetBuilds
}

// PressPaper replaces flat stock fills with this page's sheet.
// wear is how handled the sheet is: lists stay at 0, a case file
// steps up as you turn its pages.
func (c *Canvas) PressPaper(seed int64, wear int) {
	if wear < 0 {
		wear = 0
	}
	if wear > 6 {
		wear = 6
	}
	base := c.Theme.Bg
	sheet := sheetFor(seed, base, wear)
	if sheet == nil || len(sheet.d) < W*H {
		return
	}
	// The common shapes are a handful of exact stock colours. Compare the packed
	// value once, instead of walking a slice for every flat pixel on the page.
	unused := ^uint32(0) // 24-bit colour values can never collide with this.
	keys := [4]uint32{unused, unused, unused, unused}
	add := func(col color.NRGBA) {
		if col.R == base.R && col.G == base.G && col.B == base.B {
			return
		}
		k := uint32(col.R) | uint32(col.G)<<8 | uint32(col.B)<<16
		for _, have := range keys {
			if k == have {
				return
			}
		}
		for i := range keys {
			if keys[i] == unused {
				keys[i] = k
				return
			}
		}
	}
	add(c.Theme.BgAlt)
	add(rgb(244, 239, 228))
	if c.Theme.Plate.R > 200 && c.Theme.Plate.G > 190 && c.Theme.Plate.B > 180 {
		add(c.Theme.Plate)
	}
	baseKey := uint32(base.R) | uint32(base.G)<<8 | uint32(base.B)<<16
	k0, k1, k2, k3 := keys[0], keys[1], keys[2], keys[3]
	dp := c.Image().Pix
	stride := c.Image().Stride
	sd := sheet.d
	warm := int(sheet.warm)
	p := 0
	for y := 0; y < H; y++ {
		i := y * stride
		for x := 0; x < W; x++ {
			// RGBA pixels are four-byte aligned. One native load is considerably
			// cheaper than assembling a colour from three byte loads on ARM.
			v := *(*uint32)(unsafe.Pointer(&dp[i])) & 0x00ffffff
			if v == baseKey || v == k0 || v == k1 || v == k2 || v == k3 {
				d := int(sd[p])
				dp[i] = paperClamp[int(dp[i])+d+warm+256]
				dp[i+1] = paperClamp[int(dp[i+1])+d+256]
				dp[i+2] = paperClamp[int(dp[i+2])+d-warm+256]
			}
			p++
			i += 4
		}
	}
}

func sheetFor(seed int64, base color.NRGBA, wear int) *deltaSheet {
	key := sheetKey{seed, base.R, base.G, base.B, wear}
	sheetMu.Lock()
	defer sheetMu.Unlock()
	if im, ok := sheetCache[key]; ok {
		return im
	}
	im := millSheet(seed, base, wear)
	sheetBuilds++
	sheetCache[key] = im
	sheetOrder = append(sheetOrder, key)
	if len(sheetOrder) > 4 {
		delete(sheetCache, sheetOrder[0])
		sheetOrder = sheetOrder[1:]
	}
	return im
}

func sheetImage(base color.NRGBA, sheet *deltaSheet) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	if sheet == nil || len(sheet.d) < W*H {
		return img
	}
	warm := int(sheet.warm)
	for p := 0; p < W*H; p++ {
		i := p * 4
		d := int(sheet.d[p])
		img.Pix[i] = clamp8(int(base.R) + d + warm)
		img.Pix[i+1] = clamp8(int(base.G) + d)
		img.Pix[i+2] = clamp8(int(base.B) + d - warm)
		img.Pix[i+3] = 255
	}
	return img
}

func buildSheet(seed int64, base color.NRGBA, wear int) *image.RGBA {
	return sheetImage(base, millSheet(seed, base, wear))
}

// millSheet keeps each pixel as the amount the flat stock has to move.
func millSheet(seed int64, base color.NRGBA, wear int) *deltaSheet {
	rng := rand.New(rand.NewSource(seed))
	// Which way the sheet was lying when it was pressed.
	light := int(uint64(seed) >> 8 % 4)
	// Whole-sheet grade, so two pages are different stocks, not one stamp shifted.
	grade := int(uint64(seed)>>3%17) - 8 // -8..8
	warm := int(uint64(seed)>>17%7) - 3  // -3..3
	if wear > 0 {
		warm += 2 + wear/2
		grade -= wear
	}

	const cw, ch = 62, 82
	coarse := noiseGrid(rng, cw, ch)
	blurGrid(coarse, cw, ch, 2)

	// Tooth lives at a scale you can still see when the page is small.
	const mw, mh = 36, 48
	mottle := noiseGrid(rng, mw, mh)
	blurGrid(mottle, mw, mh, 1)

	const ts = 64
	tooth := make([]float64, ts*ts)
	for i := range tooth {
		tooth[i] = rng.Float64()*2 - 1
	}

	sheet := &deltaSheet{d: make([]int8, W*H), warm: int8(warm)}
	diag := math.Hypot(W, H)
	var lx, ly float64
	switch light {
	case 0:
		lx, ly = 0, 0
	case 1:
		lx, ly = W, 0
	case 2:
		lx, ly = 0, H
	default:
		lx, ly = W, H
	}
	lightAmp := 42.0 + float64(wear)*2
	p := 0
	for y := 0; y < H; y++ {
		fy := float64(y)
		cy := fy / (H / float64(ch-1))
		my := fy / (H / float64(mh-1))
		for x := 0; x < W; x++ {
			fx := float64(x)
			c := bilerp(coarse, cw, ch, fx/(W/float64(cw-1)), cy)
			m := bilerp(mottle, mw, mh, fx/(W/float64(mw-1)), my)
			g := tooth[(y%ts)*ts+(x%ts)]
			// Broad press and tooth. The mid-size term stays small so it
			// does not turn into blotches.
			d := c*12 + m*6
			dist := math.Hypot(fx-lx, fy-ly) / diag
			d += (0.5 - dist) * (lightAmp + 22)
			d += g * (10 + float64(wear))
			if wear > 0 && x < 120 {
				d -= float64(120-x) * (0.08 + float64(wear)*0.015)
			}
			if d > 52 {
				d = 52
			}
			if d < -56 {
				d = -56
			}
			sheet.d[p] = int8(grade + int(d))
			p++
		}
	}
	// Dust. Dots only — a speck has no direction, so it cannot become a hairline.
	specks := 70 + wear*40
	for n := 0; n < specks; n++ {
		x := rng.Intn(W - 2)
		y := rng.Intn(H - 2)
		k := int8(16 + rng.Intn(18+wear*2))
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				if rng.Float64() < 0.35 {
					continue
				}
				p := (y+dy)*W + (x + dx)
				// Overlapping specks can darken one pixel more than once.
				// Saturate instead of wrapping a dark speck into a white one.
				d := int(sheet.d[p]) - int(k)
				if d < -128 {
					d = -128
				}
				sheet.d[p] = int8(d)
			}
		}
	}
	return sheet
}

func noiseGrid(rng *rand.Rand, w, h int) []float64 {
	buf := make([]float64, w*h)
	for i := range buf {
		buf[i] = rng.Float64()*2 - 1
	}
	return buf
}

func blurGrid(buf []float64, w, h, passes int) {
	tmp := make([]float64, len(buf))
	for p := 0; p < passes; p++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				var s, n float64
				for dy := -1; dy <= 1; dy++ {
					yy := y + dy
					if yy < 0 || yy >= h {
						continue
					}
					for dx := -1; dx <= 1; dx++ {
						xx := x + dx
						if xx < 0 || xx >= w {
							continue
						}
						s += buf[yy*w+xx]
						n++
					}
				}
				tmp[y*w+x] = s / n
			}
		}
		copy(buf, tmp)
	}
}

func bilerp(buf []float64, w, h int, x, y float64) float64 {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	maxX := float64(w - 1)
	maxY := float64(h - 1)
	if x > maxX {
		x = maxX
	}
	if y > maxY {
		y = maxY
	}
	x0 := int(x)
	y0 := int(y)
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	tx := x - float64(x0)
	ty := y - float64(y0)
	a := buf[y0*w+x0]
	b := buf[y0*w+x1]
	c := buf[y1*w+x0]
	d := buf[y1*w+x1]
	return a*(1-tx)*(1-ty) + b*tx*(1-ty) + c*(1-tx)*ty + d*tx*ty
}

func clamp8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
