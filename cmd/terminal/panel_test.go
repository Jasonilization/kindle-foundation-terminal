package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"foundation-terminal/internal/device"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
	"foundation-terminal/internal/ui"
)

// The whole point of the panel probe is that the picture on a Kindle that is
// not a Paperwhite 11 is that Kindle's own picture. This walks the real path:
// render a frame, write it the way the device loop does, present it to a
// stand-in FBInk, and read back what would have reached the panel.
func TestAFrameReachesThePanelAtThePanelsOwnSize(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fbink")
	script := "#!/bin/sh\nprev=\nfor arg in \"$@\"; do\n  if [ \"$prev\" = \"-i\" ] || [ \"$prev\" = \"-g\" ]; then cp \"$arg\" \"$FBINK_OUT\" 2>/dev/null || cp \"${arg#file=}\" \"$FBINK_OUT\"; fi\n  prev=$arg\ndone\nexit 0\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FBINK", bin)
	t.Setenv("FBINK_ONLY", "1")
	t.Setenv("EIPS_ONLY", "1")
	out := filepath.Join(dir, "on-panel.pgm")
	t.Setenv("FBINK_OUT", out)

	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, panel := range []string{"758x1024", "1236x1648", "1860x2480"} {
		p, ok := device.ParseSize(panel)
		if !ok {
			t.Fatalf("%s did not parse", panel)
		}
		device.SetPanel(p)
		device.SetPanel(p) // a preview can be restarted with another panel

		app := ui.New(db, state.Demo())
		app.Unlocked = true
		app.View = ui.View{Name: "home"}
		im := app.Render()
		if b := im.Bounds(); b.Dx() != 1236 || b.Dy() != 1648 {
			t.Fatalf("the interface drew %v, not its design panel", b)
		}
		path := filepath.Join(dir, "frame.pgm")
		if err := writePGM(path, im); err != nil {
			t.Fatal(err)
		}
		if err := device.Present(path, true); err != nil {
			t.Fatalf("present on %s: %v", panel, err)
		}
		f, err := os.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		w, h, err := panelFrameSize(f)
		f.Close()
		if err != nil {
			t.Fatalf("the frame on %s was not a picture: %v", panel, err)
		}
		if w != p.W || h != p.H {
			t.Fatalf("panel %s was sent a %dx%d frame", panel, w, h)
		}
	}
	device.SetPanel(device.Panel{W: 1236, H: 1648})
}

// panelFrameSize reads the header of the gray frame the panel path writes.
func panelFrameSize(f *os.File) (int, int, error) {
	head := make([]byte, 64)
	n, err := f.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, 0, err
	}
	var w, h int
	if _, err := fmt.Sscanf(string(head[:n]), "P5\n%d %d\n", &w, &h); err != nil {
		return 0, 0, err
	}
	return w, h, nil
}
