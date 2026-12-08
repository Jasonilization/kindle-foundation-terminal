package ui

import (
	"bytes"
	"image/png"
	"testing"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/device"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
)

func TestPowerKeySleepsOnTheSentPlatesThenWakes(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "entity", Arg: "scp:SCP-173", Page: 2, Tab: 0}
	code, value, err := device.KeyEvent(116, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !app.HardwareKey(code, value) || app.View.Name != "sleep" || app.View.Arg != "banner" {
		t.Fatalf("sleep view %+v", app.View)
	}
	if app.Busy || app.Side {
		t.Fatal("sleep used a loader")
	}
	if app.HardwareKey(code, 0) {
		t.Fatal("key release left sleep")
	}
	if app.View.Name != "sleep" {
		t.Fatal("release woke the terminal")
	}
	im := app.Render()
	raw, err := bundle.Walls.ReadFile("walls/banner.png")
	if err != nil {
		t.Fatal(err)
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	same := 0
	n := 0
	for y := 40; y < 1200; y += 20 {
		for x := 40; x < 1100; x += 20 {
			sr, _, _, _ := src.At(x, y).RGBA()
			dr, _, _, _ := im.At(x, y).RGBA()
			n++
			if sr == dr {
				same++
			}
		}
	}
	if same*10 < n*8 {
		t.Fatalf("sleep plate is not the banner (%d/%d)", same, n)
	}
	if !app.HardwareKey(116, 1) {
		t.Fatal("second press did nothing")
	}
	if app.View.Name != "entity" || app.View.Arg != "scp:SCP-173" || app.View.Page != 2 {
		t.Fatalf("wake reloaded: %+v", app.View)
	}

	app.State.Wallpaper = "redact"
	app.HardwareKey(142, 1)
	if app.View.Name != "sleep" || app.View.Arg != "redact" {
		t.Fatalf("selected plate %+v", app.View)
	}
	red := app.Render()
	raw, err = bundle.Walls.ReadFile("walls/redact.png")
	if err != nil {
		t.Fatal(err)
	}
	src, err = png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	sr, _, _, _ := src.At(80, 80).RGBA()
	dr, _, _, _ := red.At(80, 80).RGBA()
	if sr != dr {
		t.Fatalf("redact plate %d vs %d", dr>>8, sr>>8)
	}

	app.HardwareKey(142, 1) // wake before selecting a generated wallpaper
	app.State.Wallpaper = "scp173"
	app.HardwareKey(142, 1)
	if app.View.Name != "sleep" || app.View.Arg != "redact-b" {
		t.Fatalf("power sleep did not use the supplied art: %+v", app.View)
	}
}

func TestSelectedEbookCoverIsUsedForSleep(t *testing.T) {
	app := New(nil, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "home"}
	app.State.Wallpaper = "ebook-complete"
	app.SleepN = 1
	app.toggleSleep()
	if app.View.Name != "sleep" || app.View.Arg != "ebook-complete" {
		t.Fatalf("selected ebook sleep plate = %+v", app.View)
	}
	app.Fast = true
	im := app.Render()
	r, _, _, _ := im.At(80, 80).RGBA()
	if r>>8 > 32 {
		t.Fatalf("ebook cover did not retain its black field: %d", r>>8)
	}
}

func TestProposalsOpenAsTheirOwnFiles(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	if len(db.OfType("proposal")) != 60 {
		t.Fatalf("proposal list %d; expected the complete supplied set of 60", len(db.OfType("proposal")))
	}
	app.View = View{Name: "browse", Kind: "scp"}
	scp := db.SCPs("", "")
	found := false
	for _, id := range scp {
		if id == "proposal:dr-clef-s-proposal" {
			found = true
		}
		if id == "scp:SCP-001" {
			t.Fatal("contested slot is in the SCP list")
		}
	}
	if !found {
		t.Fatal("clef proposal is not in the SCP list")
	}
	app.Do("open:proposal:dr-clef-s-proposal")
	if app.View.Arg != "proposal:dr-clef-s-proposal" {
		t.Fatalf("opened %s", app.View.Arg)
	}
	im := app.Render()
	if !darkNear(im, 180, 280) {
		t.Fatal("the proposal file has no class stamp")
	}
	for _, h := range app.Hits {
		if h.ID == "go:fields||" {
			t.Fatal("field codes are a sidebar button")
		}
	}
}
