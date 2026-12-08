package device

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/render"
)

const (
	evKey         = 1
	evAbs         = 3
	evSyn         = 0
	absX          = 0x00
	absY          = 0x01
	absMTX        = 0x35
	absMTY        = 0x36
	absMTTracking = 0x39
	btnTouch      = 0x14a
	synReport     = 0
)

var panel sync.Mutex

type presentKey struct {
	bin   string
	wave  string
	flash bool
}

type presentChoice struct {
	form int
}

var workingFBInk = map[presentKey]presentChoice{}

// fbDevice and applyRefresh are the last-resort panel path. Tests point them
// at a stand-in so a failed FBInk can be shown to land on the framebuffer.
var (
	fbDevice     = "/dev/fb0"
	applyRefresh = refreshHardware
)

// Present paints a picture on the panel. FBInk is tried first, then the Kindle's
// own eips, then a direct write plus the Paperwhite 5 refresh command.
// full is the slow flashing update. A key, a page turn, and a sidebar tap
// pass false, which is GL16 and does not ask FBInk to flash or to wait.
func Present(path string, full bool) error {
	wave := "GL16"
	if full {
		wave = "GC16"
	}
	return presentWave(path, wave, full)
}

func presentWave(path, wave string, flash bool) error {
	panel.Lock()
	defer panel.Unlock()
	// The frame is drawn at the design size. On any other panel it is fitted
	// here, once, after everything else has already decided the frame is done.
	if fitted, ferr := fit(path); ferr == nil {
		path = fitted
	}
	// Once a driver and argument form work, use them directly. Reprobing every
	// fallback on each tap made the Paperwhite appear frozen.
	for key, choice := range workingFBInk {
		if key.wave != wave || key.flash != flash {
			continue
		}
		args := fbinkImageArgs(path, wave, flash)
		if choice.form >= len(args) || !runnable(key.bin) {
			delete(workingFBInk, key)
			continue
		}
		if err := runLimited(key.bin, args[choice.form]); err == nil {
			return nil
		}
		delete(workingFBInk, key)
		break
	}
	var last error
	for _, bin := range fbinkBins() {
		if !runnable(bin) {
			continue
		}
		timeouts := 0
		for form, args := range fbinkImageArgs(path, wave, flash) {
			err := runLimited(bin, args)
			if err == nil {
				key := presentKey{bin: bin, wave: wave, flash: flash}
				workingFBInk[key] = presentChoice{form: form}
				notePresent("fbink " + strings.Join(args, " "))
				return nil
			}
			last = err
			// Even an exec failure can be transient on the Kindle's noexec/tmpfs
			// hand-off. The quieter argument forms are cheap and must still run.
			// One wedged call can be a flag that waits. A second one means
			// this binary is not going to paint, so stop spending the launch on it.
			if errors.Is(err, context.DeadlineExceeded) {
				timeouts++
				if timeouts >= 2 {
					break
				}
			}
		}
	}
	if err := paintEips(path); err == nil {
		notePresent("eips " + path)
		return nil
	} else if err != nil {
		last = err
	}
	if err := writeFB(path, wave); err == nil {
		notePresent("framebuffer " + wave)
		return nil
	} else if err != nil {
		last = err
	}
	if last == nil {
		last = errors.New("panel was not updated")
	}
	return last
}

// fbinkImageArgs is ordered. The first form is the one in FBInk's manual.
// The rest are the same tool, asked a simpler way, for a build that rejects
// the flash flag or the -i switch.
func fbinkImageArgs(path, wave string, flash bool) [][]string {
	// -f is a black flash. -w blocks until the panel finishes. Neither belongs
	// on a partial update; the quiet forms stay as the fallback either way.
	args := [][]string{
		{"-q", "-W", wave, "-i", path},
		{"-q", "-g", "file=" + path, "-W", wave},
		{"-q", "-i", path},
	}
	if flash {
		args = append([][]string{{"-q", "-f", "-W", wave, "-i", path}}, args...)
	}
	return args
}

func fbinkBins() []string {
	if os.Getenv("FBINK_ONLY") == "1" {
		if b := os.Getenv("FBINK"); b != "" {
			return []string{b}
		}
		return nil
	}
	return uniqueNonEmpty([]string{
		os.Getenv("FBINK"),
		"/var/tmp/fbink",
		"/var/tmp/fbink-legacy",
		"/mnt/us/koreader/fbink",
		"/mnt/us/libkh/bin/fbink",
		"/mnt/us/extensions/foundation_terminal/bin/fbink",
		"/mnt/us/extensions/foundation_terminal/bin/fbink-legacy",
		"/usr/bin/fbink",
		"fbink",
	})
}

func eipsBins() []string {
	if b := os.Getenv("EIPS"); b != "" {
		return []string{b}
	}
	if os.Getenv("EIPS_ONLY") == "1" {
		return nil
	}
	return []string{"/usr/sbin/eips", "/usr/bin/eips", "/bin/eips", "eips"}
}

func paintEips(path string) error {
	var last error
	for _, bin := range eipsBins() {
		if !runnable(bin) {
			continue
		}
		for _, args := range [][]string{{"-g", path}, {"-f", "-g", path}} {
			err := runLimited(bin, args)
			if err == nil {
				return nil
			}
			last = err
			if errors.Is(err, context.DeadlineExceeded) || isExecErr(err) {
				break
			}
		}
	}
	if last == nil {
		last = errors.New("eips is not available")
	}
	return last
}

func presentBudget() time.Duration {
	budget := 1500 * time.Millisecond
	if v := os.Getenv("FBINK_TIMEOUT_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			budget = time.Duration(n) * time.Millisecond
		}
	}
	// A slow e-ink driver is not necessarily wedged. Very short timeouts
	// kill valid writes on a busy Paperwhite and cause spurious fallbacks.
	if budget < 500*time.Millisecond {
		budget = 500 * time.Millisecond
	}
	return budget
}

func runLimited(bin string, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), presentBudget())
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = 200 * time.Millisecond
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		notePresent(bin + " timed out: " + strings.Join(args, " "))
		return context.DeadlineExceeded
	}
	if err != nil {
		msg := strings.TrimSpace(buf.String())
		if len(msg) > 180 {
			msg = msg[:180]
		}
		notePresent(bin + " failed: " + strings.Join(args, " ") + " " + err.Error() + " " + msg)
	}
	return err
}

func runnable(bin string) bool {
	if bin == "" {
		return false
	}
	if bin == "fbink" || bin == "eips" {
		return true
	}
	info, err := os.Stat(bin)
	return err == nil && !info.IsDir()
}

func isExecErr(err error) bool {
	var ee *exec.Error
	return errors.As(err, &ee)
}

func uniqueNonEmpty(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func notePresent(msg string) {
	line := time.Now().UTC().Format(time.RFC3339) + " " + msg + "\n"
	roots := []string{"/mnt/us/extensions/foundation_terminal"}
	if r := os.Getenv("FOUNDATION_ROOT"); r != "" {
		roots = append([]string{r}, roots...)
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		f, err := os.OpenFile(root+"/logs/present.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			continue
		}
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

// refreshPanel asks the e-ink controller to show the buffer we just wrote.
// Without this the Home screen stays on the panel.
func refreshPanel() {
	for _, path := range []string{
		"/proc/eink_fb/update_display",
		"/sys/devices/platform/mxc_epdc_fb/update_display",
	} {
		_ = os.WriteFile(path, []byte("1\n"), 0)
	}
}

// Notice writes a plain status on the panel before the archive is loaded.
// eips returns immediately, so the Kindle is not a blank menu during launch.
func Notice(lines ...string) {
	msg := strings.Join(lines, " ")
	if fb := os.Getenv("FBINK"); fb != "" {
		if exec.Command(fb, "-qpm", "-y", "-5", msg).Run() == nil {
			return
		}
	}
	for _, candidate := range []string{"/var/tmp/fbink", "/var/tmp/fbink-legacy", "/mnt/us/extensions/foundation_terminal/bin/fbink", "/mnt/us/extensions/foundation_terminal/bin/fbink-legacy"} {
		if _, err := os.Stat(candidate); err != nil {
			continue
		}
		if exec.Command(candidate, "-qpm", "-y", "-5", msg).Run() == nil {
			return
		}
	}
	eips := "eips"
	for _, candidate := range []string{"/usr/sbin/eips", "/usr/bin/eips", "/bin/eips"} {
		if _, err := os.Stat(candidate); err == nil {
			eips = candidate
			break
		}
	}
	for i, line := range lines {
		_ = exec.Command(eips, "8", fmt.Sprintf("%d", 8+i*2), line).Run()
	}
}

// WaitMark paints one centered emblem and returns. It does not animate.
// The old spinner built twelve full-screen frames, which the Paperwhite
// killed (exit 137), and the emblem wandered off the panel center as it turned.
// A key, a page turn, and a sidebar step must not call this.
func WaitMark() {
	data, err := emblemPGM()
	if err != nil {
		Notice("LOADING")
		return
	}
	if err := os.WriteFile(markPath, data, 0o644); err != nil {
		Notice("LOADING")
		return
	}
	// GL16, no flash. The page that follows is the one the reader asked for.
	if err := Present(markPath, false); err != nil {
		Notice("LOADING")
	}
}

// SideMark paints a small emblem on the left reading column of the plate
// already on the panel. It does not replace the page with a centered mark.
func SideMark() {
	f, err := os.Open(framePath)
	if err != nil {
		return
	}
	src, err := decodeFrame(f)
	f.Close()
	if err != nil {
		return
	}
	g, ok := src.(*image.Gray)
	if !ok || g.Bounds().Dx() < 200 || g.Bounds().Dy() < 200 {
		return
	}
	em, err := sidebarEmblem(78)
	if err != nil || em == nil {
		return
	}
	ox, oy := 168, 720
	if oy+em.Bounds().Dy() > g.Bounds().Dy() {
		oy = g.Bounds().Dy() - em.Bounds().Dy() - 40
	}
	stampGray(g, em, ox, oy)
	if err := writeGrayPGM(sidePath, g); err != nil {
		return
	}
	_ = Present(sidePath, false)
}

var (
	markPath  = "/tmp/foundation-emblem.pgm"
	framePath = "/tmp/foundation-terminal-frame.pgm"
	sidePath  = "/tmp/foundation-side.pgm"
)

var (
	sideOnce sync.Once
	sideImg  *image.NRGBA
	sideErr  error
)

func sidebarEmblem(max int) (*image.NRGBA, error) {
	sideOnce.Do(func() {
		b, err := bundle.Insignia.ReadFile("insignia/emblem.png")
		if err != nil {
			sideErr = err
			return
		}
		src, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			sideErr = err
			return
		}
		sideImg = cropScale(src, max)
		if sideImg == nil {
			sideErr = errors.New("emblem was empty")
		}
	})
	return sideImg, sideErr
}

func stampGray(dst *image.Gray, src *image.NRGBA, ox, oy int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if a < 1024 {
				continue
			}
			yy := byte((19595*(r>>8) + 38470*(g>>8) + 7471*(bl>>8) + 128) >> 8)
			dx, dy := ox+x, oy+y
			if dx < 0 || dy < 0 || dx >= dst.Bounds().Dx() || dy >= dst.Bounds().Dy() {
				continue
			}
			base := dst.GrayAt(dx, dy).Y
			aa := int(a >> 8)
			out := byte((int(yy)*aa + int(base)*(255-aa)) / 255)
			dst.SetGray(dx, dy, color.Gray{Y: out})
		}
	}
}

func writeGrayPGM(path string, g *image.Gray) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	b := g.Bounds()
	if _, err := fmt.Fprintf(f, "P5\n%d %d\n255\n", b.Dx(), b.Dy()); err != nil {
		return err
	}
	if g.Stride == b.Dx() {
		_, err = f.Write(g.Pix)
		return err
	}
	for y := 0; y < b.Dy(); y++ {
		row := g.Pix[y*g.Stride : y*g.Stride+b.Dx()]
		if _, err := f.Write(row); err != nil {
			return err
		}
	}
	return nil
}

var (
	emblemOnce  sync.Once
	emblemBytes []byte
	emblemErr   error
)

func emblemPGM() ([]byte, error) {
	emblemOnce.Do(func() {
		emblemBytes, emblemErr = buildEmblemPGM()
	})
	return emblemBytes, emblemErr
}

// buildEmblemPGM is one gray plate, not twelve RGBA frames. The emblem is
// cropped to its ink and placed so that ink's center is the panel center.
func buildEmblemPGM() ([]byte, error) {
	b, err := bundle.Insignia.ReadFile("insignia/emblem.png")
	if err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	crop := cropScale(src, 480)
	if crop == nil {
		return nil, errors.New("emblem was empty")
	}
	const w, h = 1236, 1648
	pix := make([]byte, w*h)
	for i := range pix {
		pix[i] = 244
	}
	dw, dh := crop.Rect.Dx(), crop.Rect.Dy()
	ox := (w - dw) / 2
	oy := (h - dh) / 2
	for y := 0; y < dh; y++ {
		row := crop.Pix[y*crop.Stride:]
		for x := 0; x < dw; x++ {
			a := row[x*4+3]
			if a < 16 {
				continue
			}
			r, g, bl := row[x*4], row[x*4+1], row[x*4+2]
			y8 := byte((19595*uint32(r) + 38470*uint32(g) + 7471*uint32(bl) + 1<<15) >> 16)
			pix[(oy+y)*w+(ox+x)] = y8
		}
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "P5\n%d %d\n255\n", w, h)
	buf.Write(pix)
	return buf.Bytes(), nil
}

// cropScale trims transparent padding, then scales the ink so its longer
// side is max pixels. Centering the result centers the emblem, not the padding.
func cropScale(src image.Image, max int) *image.NRGBA {
	b := src.Bounds()
	minx, miny := b.Max.X, b.Max.Y
	maxx, maxy := b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			if a < 1024 {
				continue
			}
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
	if maxx < minx || maxy < miny || max < 1 {
		return nil
	}
	cw, ch := maxx-minx+1, maxy-miny+1
	dw, dh := max, max
	if cw >= ch {
		dh = max * ch / cw
		if dh < 1 {
			dh = 1
		}
	} else {
		dw = max * cw / ch
		if dw < 1 {
			dw = 1
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := miny + y*ch/dh
		if sy > maxy {
			sy = maxy
		}
		for x := 0; x < dw; x++ {
			sx := minx + x*cw/dw
			if sx > maxx {
				sx = maxx
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func writeFB(path, wave string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	src, err := decodeFrame(f)
	if err != nil {
		return err
	}
	b := src.Bounds()
	bpp := panelBPP()
	// A frame is fitted to the panel before it lands here, so these clamps
	// are the belt to that pair of braces: nothing bigger than the screen is
	// ever written into it.
	p := Active()
	width, height := b.Dx(), b.Dy()
	if width > p.W {
		width = p.W
	}
	if height > p.H {
		height = p.H
	}
	stride := panelStride(width, bpp)
	fb, err := os.OpenFile(fbDevice, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer fb.Close()
	row := make([]byte, stride)
	for y := 0; y < height; y++ {
		for i := range row {
			row[i] = 255
		}
		for x := 0; x < width; x++ {
			r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			y8 := byte((19595*r + 38470*g + 7471*bl + 1<<15) >> 24)
			switch bpp {
			case 32:
				off := x * 4
				if off+3 >= len(row) {
					continue
				}
				row[off], row[off+1], row[off+2], row[off+3] = y8, y8, y8, 255
			case 16:
				off := x * 2
				if off+1 >= len(row) {
					continue
				}
				v := uint16(y8>>3)<<11 | uint16(y8>>2)<<5 | uint16(y8>>3)
				binary.LittleEndian.PutUint16(row[off:], v)
			default:
				if x < len(row) {
					row[x] = y8
				}
			}
		}
		if _, err := fb.WriteAt(row, int64(y*stride)); err != nil {
			return err
		}
	}
	return applyRefresh(fb.Fd(), b.Dx(), height, wave)
}

func decodeFrame(r io.Reader) (image.Image, error) {
	br := bufio.NewReader(r)
	magic, err := br.Peek(2)
	if err != nil {
		return nil, err
	}
	if magic[0] == 'P' && magic[1] == '5' {
		return decodePGM(br)
	}
	return png.Decode(br)
}

func decodePGM(br *bufio.Reader) (image.Image, error) {
	if _, err := br.ReadString('\n'); err != nil {
		return nil, err
	}
	var w, h, maxv int
	if _, err := fmt.Fscan(br, &w, &h); err != nil {
		return nil, err
	}
	if _, err := fmt.Fscan(br, &maxv); err != nil {
		return nil, err
	}
	if _, err := br.ReadByte(); err != nil { // single whitespace after maxval
		return nil, err
	}
	img := image.NewGray(image.Rect(0, 0, w, h))
	if _, err := io.ReadFull(br, img.Pix); err != nil {
		return nil, err
	}
	return img, nil
}

func panelBPP() int {
	b, err := os.ReadFile("/sys/class/graphics/fb0/bits_per_pixel")
	if err != nil {
		return 8
	}
	n := 8
	fmt.Sscan(strings.TrimSpace(string(b)), &n)
	if n != 16 && n != 32 {
		return 8
	}
	return n
}

func panelStride(width, bpp int) int {
	if b, err := os.ReadFile("/sys/class/graphics/fb0/stride"); err == nil {
		var s int
		if _, err := fmt.Sscan(strings.TrimSpace(string(b)), &s); err == nil && s >= width {
			return s
		}
	}
	row := width * bpp / 8
	if row < 1 {
		row = width
	}
	if pad := row % 16; pad != 0 {
		row += 16 - pad
	}
	return row
}

// The Paperwhite 5 refresh command, taken from FBInk's MTK header.
// Size 96 is the value encoded in MXCFB_SEND_UPDATE_MTK (0x4060462e).
const mtkSendUpdate = 1080051246

func refreshHardware(fd uintptr, w, h int, wave string) error {
	buf := mtkPayload(w, h, wave)
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(mtkSendUpdate), uintptr(unsafe.Pointer(&buf[0])))
	if errno == 0 {
		return nil
	}
	refreshPanel()
	return errno
}

func mtkPayload(w, h int, wave string) []byte {
	b := make([]byte, 96)
	wf := uint32(2) // GC16
	mode := uint32(1)
	switch wave {
	case "GL16":
		wf = 3
		mode = 0
	case "A2":
		wf = 6
		mode = 0
	}
	binary.LittleEndian.PutUint32(b[8:], uint32(w))
	binary.LittleEndian.PutUint32(b[12:], uint32(h))
	binary.LittleEndian.PutUint32(b[16:], wf)
	binary.LittleEndian.PutUint32(b[20:], mode)
	binary.LittleEndian.PutUint32(b[24:], 1)
	binary.LittleEndian.PutUint32(b[28:], 0x1000) // ambient temperature
	binary.LittleEndian.PutUint32(b[80:], 1)      // history: DU
	binary.LittleEndian.PutUint32(b[84:], 2)      // history: GC16
	return b
}

// ReadTap blocks until a finger lands. Coordinates are scaled into the
// interface's own space, whatever panel they were read from.
func ReadTap(designW, designH int) (int, int, error) {
	sp := TouchSpace(designW, designH)
	path := findTouch()
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	// A finger-down is not a click. The key is wherever the finger lifts.
	// Returning on the first sample is what made the keyboard feel dead:
	// the touch landed between keys, and the redraw took so long that the
	// real key never got a turn.
	var s touchState
	buf := make([]byte, int(unsafe.Sizeof(rawEvent{})))
	for {
		if s.waiting() {
			_ = f.SetReadDeadline(time.Now().Add(140 * time.Millisecond))
		} else {
			_ = f.SetReadDeadline(time.Time{})
		}
		_, err := f.Read(buf)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				if x, y, ok := s.expire(sp); ok {
					return x, y, nil
				}
				continue
			}
			return 0, 0, err
		}
		ev, err := decode(buf)
		if err != nil {
			continue
		}
		if x, y, ok := s.push(ev.Type, ev.Code, ev.Value, sp); ok {
			return x, y, nil
		}
	}
}

type touchState struct {
	x, y    int
	have    bool
	down    bool
	tracked bool // saw a press/release code, so wait for the lift
	quiet   bool // position arrived with no press code; a pause is the click
}

func (s *touchState) waiting() bool { return s.quiet && !s.tracked }

// Space is a device's panel and the interface's design size, carried together
// because a tap has to be translated between them. On the Paperwhite they are
// the same pair and scale is the identity.
type Space struct {
	PanelW, PanelH   int
	DesignW, DesignH int
}

// DesignSpace is the Paperwhite 11 pair, where no translation happens.
func DesignSpace() Space {
	return Space{PanelW: render.W, PanelH: render.H, DesignW: render.W, DesignH: render.H}
}

func (s *touchState) push(typ, code uint16, value int32, sp Space) (int, int, bool) {
	switch typ {
	case evAbs:
		switch code {
		case absX, absMTX:
			s.x = scale(int(value), sp.PanelW, sp.DesignW)
			s.have = true
			s.quiet = true
		case absY, absMTY:
			s.y = scale(int(value), sp.PanelH, sp.DesignH)
			s.have = true
			s.quiet = true
		case absMTTracking:
			s.tracked = true
			s.quiet = false
			if value < 0 {
				return s.lift(sp)
			}
			s.down = true
		}
	case evKey:
		if code == btnTouch {
			s.tracked = true
			s.quiet = false
			if value == 0 {
				return s.lift(sp)
			}
			s.down = true
		}
	}
	return 0, 0, false
}

func (s *touchState) lift(sp Space) (int, int, bool) {
	if !s.down || !s.have {
		s.down = false
		return 0, 0, false
	}
	s.down = false
	s.quiet = false
	x, y, _ := clampTap(s.x, s.y, sp.DesignW, sp.DesignH)
	return x, y, true
}

func (s *touchState) expire(sp Space) (int, int, bool) {
	if !s.quiet || s.tracked || !s.have {
		return 0, 0, false
	}
	s.quiet = false
	return clampTap(s.x, s.y, sp.DesignW, sp.DesignH)
}

func clampTap(x, y, pw, ph int) (int, int, bool) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if pw > 0 && x >= pw {
		x = pw - 1
	}
	if ph > 0 && y >= ph {
		y = ph - 1
	}
	return x, y, true
}

func decode(b []byte) (rawEvent, error) {
	var ev rawEvent
	err := binary.Read(bytes.NewReader(b), binary.LittleEndian, &ev)
	return ev, err
}

// scale maps one raw touch report into the interface's coordinates. panel is
// that axis of the device's own screen, design the axis the interface is drawn
// at. A device that reports its own pixel size is scaled by the ratio between
// them; the 4096 capacitive range common on this generation is scaled the way
// it always was, which reaches the same place either way.
func scale(v, panel, design int) int {
	if v < 0 {
		v = 0
	}
	if panel <= 0 {
		return v
	}
	if v <= panel+8 {
		return v * design / panel
	}
	// Common capacitive range on this generation.
	return v * design / 4096
}

func findTouch() string {
	b, err := os.ReadFile("/proc/bus/input/devices")
	if err != nil {
		return "/dev/input/event1"
	}
	blocks := strings.Split(string(b), "\n\n")
	for _, block := range blocks {
		low := strings.ToLower(block)
		if !strings.Contains(low, "pt_mt") && !strings.Contains(low, "touch") && !strings.Contains(low, "goodix") {
			continue
		}
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(line, "H: Handlers=") {
				for _, f := range strings.Fields(line) {
					if strings.HasPrefix(f, "event") {
						return "/dev/input/" + f
					}
				}
			}
		}
	}
	return "/dev/input/event1"
}
