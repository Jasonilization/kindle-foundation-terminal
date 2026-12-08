package device

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"foundation-terminal/internal/render"
)

// The ioctl request carries the struct's size. If the struct and the request
// drift apart, the driver reads the wrong number of bytes or refuses the call.
func TestFrameBufferInfoStructIsTheSizeTheRequestClaims(t *testing.T) {
	if got := unsafe.Sizeof(fbVarScreenInfo{}); got != 156 {
		t.Fatalf("fbVarScreenInfo is %d bytes, the request encodes 156", got)
	}
}

func TestParseSizeReadsBothSeparators(t *testing.T) {
	for _, s := range []string{"758x1024", "758,1024"} {
		p, ok := ParseSize(s)
		if !ok || p.W != 758 || p.H != 1024 {
			t.Fatalf("%s parsed to %v ok=%v", s, p, ok)
		}
		if !p.Known {
			t.Fatalf("%s should name a published Kindle panel", s)
		}
	}
	for _, s := range []string{"", "758", "x1024", "758x", "abcxdef"} {
		if p, ok := ParseSize(s); ok {
			t.Fatalf("%s parsed to %v", s, p)
		}
	}
}

func TestKindleNamesCoverPublishedPanels(t *testing.T) {
	for _, k := range kindlePanels {
		name, ok := kindleName(k.W, k.H)
		if !ok || name != k.Name {
			t.Fatalf("%dx%d is %q ok=%v", k.W, k.H, name, ok)
		}
	}
	if KindleName(800, 600) != "Kindle" {
		t.Fatal("an unpublished resolution should not be named")
	}
}

// The interface is drawn at one size, so the panel it fits must be the same
// pair render draws with.
func TestActiveIsTheDesignPanelByDefault(t *testing.T) {
	p := Active()
	if p.W != render.W || p.H != render.H {
		t.Fatalf("default panel is %v", p)
	}
	if !p.Fitted() {
		t.Fatal("the design panel should need no fit")
	}
}

// A smaller panel averages its source; a larger one interpolates; both keep
// the page's bones.
func TestResampleFitsAGrayFrame(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, render.W, render.H))
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			src.SetGray(x, y, gray8((x*7+y*13)%256))
		}
	}
	down := resample(src, 758, 1024)
	if down.Bounds().Dx() != 758 || down.Bounds().Dy() != 1024 {
		t.Fatalf("down resampled to %v", down.Bounds())
	}
	up := resample(src, 1264, 1680)
	if up.Bounds().Dx() != 1264 || up.Bounds().Dy() != 1680 {
		t.Fatalf("up resampled to %v", up.Bounds())
	}
	// The average of a diagonal ramp stays on the ramp, not in the margins.
	if y := down.GrayAt(379, 512).Y; y == 0 || y == 255 {
		t.Fatalf("averaged pixel collapsed to %d", y)
	}
}

// fit is the seam the panel path goes through: a fitted panel writes a new
// frame, and a design panel leaves the frame alone.
func TestFitWritesOnlyForAnotherPanel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "frame.pgm")
	g := image.NewGray(image.Rect(0, 0, render.W, render.H))
	for i := range g.Pix {
		g.Pix[i] = uint8(i % 251)
	}
	if err := writeGrayPGM(path, g); err != nil {
		t.Fatal(err)
	}
	out, err := fit(path)
	if err != nil || out != path {
		t.Fatalf("design panel rewrote the frame: %s, %v", out, err)
	}

	SetPanel(Panel{W: 758, H: 1024, Name: "Paperwhite 1", Known: true})
	defer SetPanel(Panel{W: render.W, H: render.H})
	out, err = fit(path)
	if err != nil {
		t.Fatal(err)
	}
	if out == path {
		t.Fatal("a 758x1024 panel should get its own frame")
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := "P5\n758 1024\n255\n"; string(got[:len(want)]) != want {
		t.Fatalf("fitted frame header is %q", string(got[:16]))
	}
	if len(got) != len("P5\n758 1024\n255\n")+758*1024 {
		t.Fatalf("fitted frame is %d bytes", len(got))
	}
	if _, ok := ParseSize("1860x2480"); !ok {
		t.Fatal("the Scribe panel should parse")
	}
}
