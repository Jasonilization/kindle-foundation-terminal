package render

import (
	"image/color"
	"math"
	"testing"
)

func TestSheetDiffersByPage(t *testing.T) {
	base := rgb(244, 239, 228)
	a := buildSheet(1, base, 2)
	b := buildSheet(2, base, 4)
	var diff float64
	n := 0
	for i := 0; i < len(a.Pix); i += 16 {
		diff += math.Abs(float64(a.Pix[i]) - float64(b.Pix[i]))
		n++
		r, g, bl := int(a.Pix[i]), int(a.Pix[i+1]), int(a.Pix[i+2])
		if r > g+16 || g > bl+18 {
			t.Fatalf("sheet went red at byte %d: %d %d %d", i, r, g, bl)
		}
	}
	if diff/float64(n) < 2 {
		t.Fatalf("two pages are almost the same sheet: mean diff %f", diff/float64(n))
	}
}

func TestCachedSheetIsNotRebuilt(t *testing.T) {
	base := rgb(244, 239, 228)
	before := SheetBuilds()
	a := sheetFor(99, base, 1)
	b := sheetFor(99, base, 1)
	if SheetBuilds() != before+1 {
		t.Fatalf("a cached sheet was milled again: %d", SheetBuilds()-before)
	}
	if a != b {
		t.Fatal("the cache handed back a new sheet")
	}
}

func TestPressLeavesInk(t *testing.T) {
	c := New(Terminal())
	c.Rect(40, 40, 80, 40, color.NRGBA{16, 16, 16, 255})
	c.PressPaper(9, 0)
	img := c.Image()
	ink := img.RGBAAt(50, 50)
	if ink.R != 16 || ink.G != 16 || ink.B != 16 {
		t.Fatalf("ink moved: %+v", ink)
	}
	paper := img.RGBAAt(200, 200)
	flat := Terminal().Bg
	if paper.R == flat.R && paper.G == flat.G && paper.B == flat.B {
		t.Fatal("stock was left flat")
	}
}

func TestPressMatchesSheetOnEveryStock(t *testing.T) {
	theme := Terminal()
	theme.Bg = rgb(240, 235, 224)
	theme.BgAlt = rgb(228, 221, 206)
	theme.Plate = rgb(250, 246, 238)
	c := NewPlain(theme)
	c.Rect(10, 20, 80, 60, theme.BgAlt)
	c.Rect(100, 20, 80, 60, rgb(244, 239, 228))
	c.Rect(190, 20, 80, 60, theme.Plate)
	c.Rect(280, 20, 80, 60, theme.Ink)
	const seed, wear = int64(731), 3
	sheet := sheetFor(seed, theme.Bg, wear)
	before := append([]byte(nil), c.Image().Pix...)
	c.PressPaper(seed, wear)
	after := c.Image().Pix
	warm := int(sheet.warm)
	for p := 0; p < W*H; p++ {
		i := p * 4
		col := color.NRGBA{before[i], before[i+1], before[i+2], before[i+3]}
		stock := col == theme.Bg || col == theme.BgAlt || col == rgb(244, 239, 228) || col == theme.Plate
		if !stock {
			if after[i] != before[i] || after[i+1] != before[i+1] || after[i+2] != before[i+2] {
				t.Fatalf("non-stock pixel %d changed", p)
			}
			continue
		}
		d := int(sheet.d[p])
		want := [3]uint8{
			clamp8(int(col.R) + d + warm),
			clamp8(int(col.G) + d),
			clamp8(int(col.B) + d - warm),
		}
		if after[i] != want[0] || after[i+1] != want[1] || after[i+2] != want[2] {
			t.Fatalf("stock pixel %d: got %d %d %d, want %d %d %d", p, after[i], after[i+1], after[i+2], want[0], want[1], want[2])
		}
	}
}
