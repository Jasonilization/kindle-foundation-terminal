package ui

import (
	"image"
	"testing"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
)

func TestCaseFileSidebarListsReferences(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "entity", Arg: "scp:SCP-173"}
	app.Render()
	hits := map[string]bool{}
	for _, h := range app.Hits {
		hits[h.ID] = true
	}
	if hits["go:fields||"] {
		t.Fatal("field codes are a sidebar button")
	}
	for _, id := range []string{"scp:prev", "scp:next"} {
		if !hits[id] {
			t.Fatalf("sidebar missing %s", id)
		}
	}
	for _, id := range []string{"scp:-100", "scp:+100"} {
		if hits[id] {
			t.Fatalf("sidebar still shows %s", id)
		}
	}
	if !hits["open:scp:SCP-172"] || !hits["open:scp:SCP-174"] {
		t.Fatalf("referenced links missing: %v", hits)
	}
	app.Do("open:scp:SCP-172")
	if app.View.Arg != "scp:SCP-172" {
		t.Fatalf("reference opened %s", app.View.Arg)
	}
	if app.Busy {
		t.Fatal("the reference link started the full loader")
	}
}

func TestSCPBrowseUsesChevronSkips(t *testing.T) {
	scp := browseButtons("scp")
	if scp[1].Label != "<<" || scp[1].ID != "page:-100" {
		t.Fatalf("back skip %+v", scp[1])
	}
	if scp[4].Label != ">>" || scp[4].ID != "page:+100" {
		t.Fatalf("forward skip %+v", scp[4])
	}
	tales := browseButtons("tale")
	if tales[1].Label != "−100" || tales[4].Label != "+100" {
		t.Fatalf("other lists %+v %+v", tales[1], tales[4])
	}
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "browse", Kind: "scp"}
	im := app.Render()
	if im.Bounds().Dx() != 1236 {
		t.Fatalf("browse %v", im.Bounds())
	}
	// The second bottom key is the left chevron, not a word.
	if !darkNear(im, 370, 1600) {
		t.Fatal("the SCP skip mark was not drawn")
	}
}

func TestEmergencyMarksStayOffTheRows(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "browse", Kind: "scp", Filter: "Keter"}
	row := app.Render()
	if redPixel(row) {
		t.Fatal("a keter row carried an emergency mark")
	}
	app.View = View{Name: "classes", Page: 1}
	sheet := app.Render()
	if !redPixel(sheet) {
		t.Fatal("the classification sheet has no emergency mark")
	}
	for _, h := range app.Hits {
		if h.ID == "go:browse|scp|Keter escaped" || h.ID == "emerg:keter-escaped" {
			t.Fatal("an emergency example opens a file list")
		}
	}
}

func darkNear(im image.Image, x, y int) bool {
	for dy := -30; dy <= 30; dy++ {
		for dx := -40; dx <= 40; dx++ {
			r, _, _, _ := im.At(x+dx, y+dy).RGBA()
			if r>>8 < 40 {
				return true
			}
		}
	}
	return false
}

func redPixel(im image.Image) bool {
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 3 {
		for x := b.Min.X; x < b.Max.X; x += 3 {
			r, g, bl, _ := im.At(x, y).RGBA()
			if r>>8 > 140 && g>>8 < 80 && bl>>8 < 80 {
				return true
			}
		}
	}
	return false
}
