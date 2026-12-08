package render

import (
	"bytes"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	"foundation-terminal/internal/bundle"
	xdraw "golang.org/x/image/draw"
)

type markMeta struct {
	File string `json:"file"`
	Mode string `json:"mode"`
}

var (
	markOnce  sync.Once
	markMu    sync.Mutex
	markFiles map[string]string
	markImg   map[string]image.Image
	markOrder []string
)

func ensureMarks() {
	markOnce.Do(func() {
		markFiles = map[string]string{}
		markImg = map[string]image.Image{}
		raw, err := bundle.Insignia.ReadFile("insignia/manifest.json")
		if err != nil {
			return
		}
		var man map[string]markMeta
		if json.Unmarshal(raw, &man) != nil {
			return
		}
		for key, meta := range man {
			markFiles[key] = meta.File
		}
	})
}

// loadMark decodes one insignia. Decoding every plate at startup is about
// 140MB, which is enough to take down a Paperwhite while KUAL is still up.
func loadMark(key string) image.Image {
	if key == "" {
		return nil
	}
	ensureMarks()
	markMu.Lock()
	defer markMu.Unlock()
	if im, ok := markImg[key]; ok {
		return im
	}
	low := strings.ToLower(key)
	if low != key {
		if im, ok := markImg[low]; ok {
			return im
		}
		key = low
	}
	file := markFiles[key]
	if file == "" {
		return nil
	}
	b, err := bundle.Insignia.ReadFile("insignia/" + file)
	if err != nil {
		return nil
	}
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	// Most terminal marks are never drawn larger than 512px. The wide council
	// plate is the exception: its small Roman numerals and member icons need
	// the native 1024px source for the full-plate and cropped-portrait views.
	// The cache remains bounded, and only this one plate retains the extra pixels.
	limit := 512
	if key == "o5:banner" {
		limit = 1024
	}
	bounds := im.Bounds()
	if bounds.Dx() > limit || bounds.Dy() > limit {
		scale := float64(limit) / float64(bounds.Dx())
		if bounds.Dy() > bounds.Dx() {
			scale = float64(limit) / float64(bounds.Dy())
		}
		w, h := int(float64(bounds.Dx())*scale), int(float64(bounds.Dy())*scale)
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, bounds, xdraw.Src, nil)
		im = dst
	}
	markImg[key] = im
	markOrder = append(markOrder, key)
	if len(markOrder) > 12 {
		delete(markImg, markOrder[0])
		markOrder = markOrder[1:]
	}
	return im
}

// Mark draws a wiki insignia. It returns false when that record has no
// published mark, and the caller leaves the space empty.
func (c *Canvas) Mark(key string, x, y, s float64) bool {
	if key == "" || s < 8 {
		return false
	}
	return c.MarkFit(key, x, y, s, s)
}

// MarkCover fills the rectangle, cropping the edges so the artwork is larger.
func (c *Canvas) MarkCover(key string, x, y, w, h float64) bool {
	im := loadMark(key)
	if im == nil || w < 8 || h < 8 {
		return false
	}
	b := im.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	if sw < 1 || sh < 1 {
		return false
	}
	scale := w / sw
	if sh*scale < h {
		scale = h / sh
	}
	dw, dh := int(sw*scale), int(sh*scale)
	if dw < 1 || dh < 1 {
		return false
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, b, xdraw.Over, nil)
	ox := (dw - int(w)) / 2
	oy := (dh - int(h)) / 2
	if ox < 0 {
		ox = 0
	}
	if oy < 0 {
		oy = 0
	}
	draw.Draw(c.Image(), image.Rect(int(x), int(y), int(x)+int(w), int(y)+int(h)), dst, image.Point{ox, oy}, draw.Over)
	return true
}

// FitRect returns the largest centered rectangle with source's aspect ratio
// that fits inside destination. Empty or degenerate input returns an empty rect.
// Both rectangles may have non-zero origins; only source's dimensions matter.
func FitRect(source, destination image.Rectangle) image.Rectangle {
	if source.Empty() || destination.Empty() {
		return image.Rectangle{}
	}
	sw, sh := float64(source.Dx()), float64(source.Dy())
	scale := float64(destination.Dx()) / sw
	if sh*scale > float64(destination.Dy()) {
		scale = float64(destination.Dy()) / sh
	}
	w, h := int(sw*scale), int(sh*scale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	x := destination.Min.X + (destination.Dx()-w)/2
	y := destination.Min.Y + (destination.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// MarkCropFit draws a source rectangle from a mark, contained and centered in
// the destination without stretching. The crop is intersected with the source
// bounds; no cropped or scaled image is retained in the mark cache.
func (c *Canvas) MarkCropFit(key string, crop image.Rectangle, x, y, w, h float64) bool {
	im := loadMark(key)
	if im == nil || w < 8 || h < 8 {
		return false
	}
	crop = crop.Intersect(im.Bounds())
	destination := image.Rect(int(x), int(y), int(x+w), int(y+h))
	fitted := FitRect(crop, destination)
	if fitted.Empty() {
		return false
	}
	// Scale straight into the canvas. A temporary RGBA portrait used another
	// 2–3 MB on every member view, exactly when a completed EPUB merge could
	// also be requesting memory on the Kindle.
	xdraw.ApproxBiLinear.Scale(c.Image(), fitted, im, crop, xdraw.Over, nil)
	return true
}

// MarkFit draws a mark inside a rectangle without stretching it.
func (c *Canvas) MarkFit(key string, x, y, w, h float64) bool {
	im := loadMark(key)
	if im == nil || w < 8 || h < 8 {
		return false
	}
	b := im.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	if sw < 1 || sh < 1 {
		return false
	}
	scale := w / sw
	if sh*scale > h {
		scale = h / sh
	}
	dw, dh := int(sw*scale), int(sh*scale)
	if dw < 1 || dh < 1 {
		return false
	}
	ox := int(x + (w-float64(dw))/2)
	oy := int(y + (h-float64(dh))/2)
	xdraw.ApproxBiLinear.Scale(c.Image(), image.Rect(ox, oy, ox+dw, oy+dh), im, b, xdraw.Over, nil)
	return true
}
