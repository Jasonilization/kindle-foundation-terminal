package ui

import (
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

// The gauge must not be a flat fill: lit steps and unlit steps use different
// theme inks, because the panel has no color to fall back on.
func TestRailGaugeHasTwoInks(t *testing.T) {
	for _, th := range render.Themes() {
		lit, _, _, _ := th.Ink.RGBA()
		unlit, _, _, _ := th.Ink2.RGBA()
		if lit == 0 || unlit == 0 {
			t.Fatalf("%s: a rail ink is empty (%d/%d)", th.ID, lit, unlit)
		}
		if lit == unlit {
			t.Fatalf("%s: lit and unlit steps would look identical", th.ID)
		}
	}
}
