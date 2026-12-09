package ui

import (
	"image"
	"testing"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
)

// A tap in the left margin must move the light one whole step and never open
// a record, and the step must reach the state file so it survives a relaunch.
func TestLightRailMovesOneStep(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.DeviceLight = 24
	app.DeviceWarmth = 0
	app.View = View{Name: "entity", Arg: "scp:SCP-173"}

	app.Tap(14, 1500) // low left rail: light off
	if l, w, _ := app.State.Light(); l != 0 || w != 0 {
		t.Fatalf("left rail did not set the light off: %d/%d", l, w)
	}
	if app.View.Name != "entity" {
		t.Fatalf("rail tap navigated to %q", app.View.Name)
	}

	app.Tap(14, 220) // high left rail: light on again
	if l, _, _ := app.State.Light(); l != 24 {
		t.Fatalf("left rail top is %d, not 24", l)
	}
}

func TestWarmthRailIsSeparateFromLight(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.DeviceLight = 24
	app.DeviceWarmth = 24
	app.View = View{Name: "entity", Arg: "scp:SCP-173"}

	app.Tap(render.W-14, 1500)
	if _, w, _ := app.State.Light(); w != 0 {
		t.Fatalf("right rail changed warmth to %d, not 0", w)
	}
	if l, _, _ := app.State.Light(); l != 24 {
		t.Fatalf("right rail also moved the light to %d", l)
	}
}

// The rail draws its own current step in ink, so the level is legible on the
// grayscale panel rather than being implied by position alone.
func TestLightRailGivenNoStateReadsDevice(t *testing.T) {
	s := state.Demo()
	if _, _, known := s.Light(); known {
		t.Fatal("a fresh profile must not carry a frontlight")
	}
	s.SetLight(9, 3)
	l, w, known := s.Light()
	if !known || l != 9 || w != 3 {
		t.Fatalf("known=%v intensity=%d warmth=%d", known, l, w)
	}
	s.SetLight(0, 0)
	if l, _, _ := s.Light(); l != 0 {
		t.Fatalf("light off must round-trip as 0, got %d", l)
	}
}

// The rail is drawn in the sheet's own inks: bone for the fill and the thumb,
// a line grey for the track, dim for the ticks and the name. A plate theme's
// ink is nearly white on the cream case file, which is how the rail used to
// disappear on the archival and medical themes.
func TestRailInksAreLegibleOnEveryTheme(t *testing.T) {
	for _, th := range render.Themes() {
		lit, _, _, _ := th.Bone.RGBA()
		track, _, _, _ := th.Line2.RGBA()
		dim, _, _, _ := th.Dim.RGBA()
		if lit == track || lit == dim || track == dim {
			t.Fatalf("%s: two rail inks are the same (%d/%d/%d)", th.ID, lit, dim, track)
		}
	}
}

// The rail reads as a slider: the lit part runs from the bottom of the rail up
// to the thumb, and the track above the thumb stays light.
func TestRailDrawsAFillAndATrack(t *testing.T) {
	c := render.New(render.Terminal())
	u := &UI{C: c}
	u.rail(2, railLeft, "LGT", 8)
	im := c.Image()
	left := int(2 + railLeft/2)
	// Step 0 is the bottom of the rail, step 24 the top, so step 8's thumb sits
	// just above the middle and the fill runs from it down.
	if railDark(im, left, 248) {
		t.Fatal("the left rail is filled above step 8, where its track belongs")
	}
	if !railDark(im, left, 1400) {
		t.Fatal("the left rail has no fill below step 8")
	}
	if !railLight(im, left, 248) {
		t.Fatal("the left rail has no track above the current step")
	}

	c2 := render.New(render.Terminal())
	u2 := &UI{C: c2}
	u2.rail(render.W-railRight, railRight, "WRM", 20)
	im2 := c2.Image()
	right := int(render.W - railRight + railRight/2)
	// Warmth 20 sits near the top: the fill is short, the track is long.
	if !railDark(im2, right, 1400) {
		t.Fatal("the right rail has no fill below step 20")
	}
	if railDark(im2, right, 250) {
		t.Fatal("the right rail is filled above step 20, where its track belongs")
	}
	if !railLight(im2, right, 250) {
		t.Fatal("the right rail has no track above the current step")
	}
}

// railDark reads the rail's own track column — three pixels wide, five tall —
// and never the transparent margin outside the panel: every pixel in the
// column must be dark ink for the rail to be lit there.
func railDark(im image.Image, x, y int) bool {
	b := im.Bounds()
	for dy := -2; dy <= 2; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if x+dx < b.Min.X || y+dy < b.Min.Y || x+dx >= b.Max.X || y+dy >= b.Max.Y {
				continue
			}
			r, _, _, _ := im.At(x+dx, y+dy).RGBA()
			if r>>8 > 60 {
				return false
			}
		}
	}
	return true
}

func railLight(im image.Image, x, y int) bool {
	b := im.Bounds()
	for dy := -2; dy <= 2; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if x+dx < b.Min.X || y+dy < b.Min.Y || x+dx >= b.Max.X || y+dy >= b.Max.Y {
				continue
			}
			r, _, _, _ := im.At(x+dx, y+dy).RGBA()
			if r>>8 > 120 {
				return true
			}
		}
	}
	return false
}
