package device

// The panel is not assumed. The interface is drawn once, at the design size
// render carries, and then fitted to whatever screen the device reports. That
// is a resample of a finished frame, not a second layout engine, so a Kindle
// this author has never held still lays out correctly: the same code path, the
// same fonts, the same hit targets, mapped onto the device's own pixels.

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"foundation-terminal/internal/render"
)

// Panel is a screen. Known says the resolution matched a Kindle whose
// published panel size it is; an unknown panel still fits, it simply has no
// name to print.
type Panel struct {
	W, H  int
	Name  string
	Known bool
}

// kindlePanels are published panel sizes. They exist only so the terminal can
// name the device in its status line; the fit does not depend on the name
// being right, and a wrong name is a cosmetic bug rather than a broken one.
var kindlePanels = []struct {
	W, H int
	Name string
}{
	{600, 800, "Kindle 1-3"},
	{758, 1024, "Kindle 4-5, Touch, Paperwhite 1-2"},
	{824, 1200, "Kindle DX"},
	{1072, 1448, "Voyage, Oasis, Paperwhite 3-4, Kindle 8-11"},
	{1236, 1648, "Paperwhite 11"},
	{1264, 1680, "Paperwhite 12, Oasis 2-3, Colorsoft"},
	{1860, 2480, "Scribe"},
}

var (
	panelMu     sync.Mutex
	activePanel Panel
)

// SetPanel records the panel to fit to. Call it before the first frame: the
// preview server, the tests, and anybody debugging a device the probe read
// wrong all need to put a different panel in place.
func SetPanel(p Panel) {
	panelMu.Lock()
	activePanel = p
	panelMu.Unlock()
}

// Active is the panel frames are fitted to. Before anything is set it is the
// design panel, which fits nothing and costs nothing.
func Active() Panel {
	panelMu.Lock()
	defer panelMu.Unlock()
	p := activePanel
	if p.W <= 0 || p.H <= 0 {
		return Panel{W: render.W, H: render.H}
	}
	return p
}

// ParseSize reads "758x1024". It is used by -panel and by FOUNDATION_PANEL.
func ParseSize(s string) (Panel, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	i := strings.IndexAny(s, "x,×")
	if i <= 0 || i == len(s)-1 {
		return Panel{}, false
	}
	w, err := strconv.Atoi(s[:i])
	if err != nil || w <= 0 {
		return Panel{}, false
	}
	h, err := strconv.Atoi(s[i+1:])
	if err != nil || h <= 0 {
		return Panel{}, false
	}
	return Panel{W: w, H: h, Name: KindleName(w, h), Known: isKnownKindle(w, h)}, true
}

// KindleName names a published Kindle panel, or says the resolution is new.
func KindleName(w, h int) string {
	if name, ok := kindleName(w, h); ok {
		return name
	}
	return "Kindle"
}

func kindleName(w, h int) (string, bool) {
	for _, k := range kindlePanels {
		if k.W == w && k.H == h {
			return k.Name, true
		}
	}
	return "", false
}

func isKnownKindle(w, h int) bool {
	_, ok := kindleName(w, h)
	return ok
}

// Probe asks the device what screen it has, and falls back to the design
// panel, which is the Paperwhite 11 and therefore the common case.
func Probe() Panel {
	if s := os.Getenv("FOUNDATION_PANEL"); s != "" {
		if p, ok := ParseSize(s); ok {
			SetPanel(p)
			return p
		}
	}
	for _, read := range []func() (Panel, bool){readVirtualSize, readFramebufferInfo} {
		if p, ok := read(); ok {
			SetPanel(p)
			return p
		}
	}
	// Nothing to read: the device is a Paperwhite 11, or the framebuffer is
	// hidden. Drawing at the design size needs no fit at all.
	p := Panel{W: render.W, H: render.H, Name: "Paperwhite 11", Known: true}
	SetPanel(p)
	return p
}

// readVirtualSize reads "1236,1648". The graphics class publishes it on every
// Kindle with a colour panel, and it is the cheapest honest answer.
func readVirtualSize() (Panel, bool) {
	b, err := os.ReadFile("/sys/class/graphics/fb0/virtual_size")
	if err != nil {
		return Panel{}, false
	}
	f := strings.FieldsFunc(strings.TrimSpace(string(b)), func(r rune) bool {
		return r == ',' || r == 'x' || r == 'X'
	})
	if len(f) != 2 {
		return Panel{}, false
	}
	w, err1 := strconv.Atoi(f[0])
	h, err2 := strconv.Atoi(f[1])
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return Panel{}, false
	}
	return Panel{W: w, H: h, Name: KindleName(w, h), Known: isKnownKindle(w, h)}, true
}

// fbVarScreenInfo is the front of the driver's variable screen info: the
// resolution, then enough padding to cover the whole struct the driver writes.
type fbVarScreenInfo struct {
	xres, yres uint32
	_          [37]uint32 // the rest of the 156-byte struct
}

// fbIOGETVSCREENINFO is the Linux FBIOGET_VSCREENINFO request, written out
// longhand: direction read, type 'F', number 0x20, and the size of the struct
// above. A request the kernel does not know is a plain failure, so a device
// that never had this path costs nothing.
const fbIOGETVSCREENINFO = 2<<30 | 156<<16 | 0x46<<8 | 0x20

// readFramebufferInfo asks the driver directly, for a device whose sysfs node
// is missing but whose /dev/fb0 is openable. A request the kernel does not
// know is a plain failure, so a wrong guess costs nothing.
func readFramebufferInfo() (Panel, bool) {
	f, err := os.Open("/dev/fb0")
	if err != nil {
		return Panel{}, false
	}
	defer f.Close()
	var info fbVarScreenInfo
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fbIOGETVSCREENINFO, uintptr(unsafe.Pointer(&info)))
	if errno != 0 || info.xres == 0 || info.yres == 0 {
		return Panel{}, false
	}
	w, h := int(info.xres), int(info.yres)
	return Panel{W: w, H: h, Name: KindleName(w, h), Known: isKnownKindle(w, h)}, true
}

// Fitted reports whether the device's panel is the panel the interface is
// drawn at, which is the Paperwhite path: no resample, no extra work.
func (p Panel) Fitted() bool {
	return p.W == render.W && p.H == render.H
}

// TouchSpace is the panel and the design size a tap is translated between. The
// caller passes the interface's design size, which render owns.
func TouchSpace(designW, designH int) Space {
	p := Active()
	return Space{PanelW: p.W, PanelH: p.H, DesignW: designW, DesignH: designH}
}

func (p Panel) String() string {
	if p.Known {
		return fmt.Sprintf("%s · %dx%d", p.Name, p.W, p.H)
	}
	return fmt.Sprintf("%dx%d", p.W, p.H)
}

// fit resamples a finished frame to the active panel and returns the path to
// present. A panel that is already the design size is returned untouched, so
// the Paperwhite pays nothing for the other Kindles.
func fit(path string) (string, error) {
	p := Active()
	if p.Fitted() {
		return path, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return path, err
	}
	src, err := decodeFrame(f)
	f.Close()
	if err != nil {
		return path, err
	}
	g, ok := src.(*image.Gray)
	if !ok {
		return path, nil // not a plain gray frame; present it as drawn
	}
	b := g.Bounds()
	if b.Dx() == p.W && b.Dy() == p.H {
		return path, nil
	}
	out := path + ".fit"
	if err := writeGrayPGM(out, resample(g, p.W, p.H)); err != nil {
		return path, err
	}
	return out, nil
}

// resample fits a frame to the panel. A smaller panel averages a box of source
// pixels, so a 1236-wide page on a 758-wide panel keeps every stroke instead
// of dropping some of them; a larger one interpolates, so a Scribe gets an
// even page rather than a blocky one. Both end on a gray image, which is the
// only shape the panel path writes.
func resample(src *image.Gray, dw, dh int) *image.Gray {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewGray(image.Rect(0, 0, dw, dh))
	if dw <= 0 || dh <= 0 || sw <= 0 || sh <= 0 {
		return dst
	}
	if dw < sw && dh < sh {
		boxAverage(src, dst)
		return dst
	}
	bilinear(src, dst)
	return dst
}

// boxAverage averages the source box that covers each destination pixel, in
// two passes, so no part of the source has to be held twice.
func boxAverage(src, dst *image.Gray) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()
	tmp := image.NewGray(image.Rect(0, 0, sw, dh))
	for dy := 0; dy < dh; dy++ {
		y0 := dy * sh / dh
		y1 := (dy + 1) * sh / dh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if y1 > sh {
			y1 = sh
		}
		for x := 0; x < sw; x++ {
			sum := 0
			for y := y0; y < y1; y++ {
				sum += int(src.GrayAt(sb.Min.X+x, sb.Min.Y+y).Y)
			}
			tmp.SetGray(x, dy, gray8(sum/(y1-y0)))
		}
	}
	for dx := 0; dx < dw; dx++ {
		x0 := dx * sw / dw
		x1 := (dx + 1) * sw / dw
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if x1 > sw {
			x1 = sw
		}
		n := x1 - x0
		for y := 0; y < dh; y++ {
			sum := 0
			for x := x0; x < x1; x++ {
				sum += int(tmp.GrayAt(x, y).Y)
			}
			dst.SetGray(dx, y, gray8(sum/n))
		}
	}
}

// bilinear samples the four neighbours around each destination pixel, in
// 8-bit fixed point. It is only used when the panel is larger than the
// interface, where the alternative is visible blocks.
func bilinear(src, dst *image.Gray) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()
	maxX, maxY := sw-1, sh-1
	for dy := 0; dy < dh; dy++ {
		fy := float64(dy) * float64(sh) / float64(dh)
		y0 := int(fy)
		if y0 > maxY {
			y0 = maxY
		}
		y1 := y0 + 1
		if y1 > maxY {
			y1 = maxY
		}
		wy := int((fy - float64(y0)) * 256)
		for dx := 0; dx < dw; dx++ {
			fx := float64(dx) * float64(sw) / float64(dw)
			x0 := int(fx)
			if x0 > maxX {
				x0 = maxX
			}
			x1 := x0 + 1
			if x1 > maxX {
				x1 = maxX
			}
			wx := int((fx - float64(x0)) * 256)
			a := int(src.GrayAt(sb.Min.X+x0, sb.Min.Y+y0).Y)
			b := int(src.GrayAt(sb.Min.X+x1, sb.Min.Y+y0).Y)
			c := int(src.GrayAt(sb.Min.X+x0, sb.Min.Y+y1).Y)
			d := int(src.GrayAt(sb.Min.X+x1, sb.Min.Y+y1).Y)
			top := a*(256-wx) + b*wx
			bot := c*(256-wx) + d*wx
			dst.SetGray(dx, dy, gray8((top*(256-wy)+bot*wy)>>16))
		}
	}
}

func gray8(v int) color.Gray {
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return color.Gray{Y: uint8(v)}
}
