package ui

import (
	"bytes"
	"image/png"
	"testing"
	"time"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
)

func TestBootHomeAndExitArePaper(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Now = time.Date(2026, 11, 28, 20, 40, 0, 0, time.Local)
	app.Unlocked = true
	if app.State.Wallpaper == "" || app.State.Wallpaper == "banner" {
		t.Fatalf("default wallpaper %q", app.State.Wallpaper)
	}
	raw, err := bundle.Walls.ReadFile("walls/banner.png")
	if err != nil {
		t.Fatal(err)
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []View{
		{Name: "boot"},
		{Name: "boot", Extra: "exit"},
		{Name: "home"},
	} {
		app.View = view
		im := app.Render()
		same := 0
		n := 0
		for y := 80; y < 400; y += 8 {
			for x := 40; x < 400; x += 8 {
				sr, sg, sb, _ := src.At(x, y).RGBA()
				dr, dg, db, _ := im.At(x, y).RGBA()
				n++
				if sr == dr && sg == dg && sb == db {
					same++
				}
			}
		}
		if same*2 > n {
			t.Fatalf("%s still shows the architectural banner (%d/%d)", view.Name+" "+view.Extra, same, n)
		}
		r, g, b, _ := im.At(24, 800).RGBA()
		if r>>8 < 160 || g>>8 < 150 || b>>8 < 140 {
			t.Fatalf("%s/%s is not warm paper (%d %d %d)", view.Name, view.Extra, r>>8, g>>8, b>>8)
		}
	}
}
