package ui

import (
	"testing"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
)

func TestBackRestoresReferencePosition(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "entity", Arg: "scp:SCP-173", Tab: 1, Page: 0}
	var next string
	for _, ed := range db.Out("scp:SCP-173") {
		if ed.Type == "references" && ed.To != "scp:SCP-173" {
			next = ed.To
			break
		}
	}
	if next == "" {
		t.Fatal("no outgoing reference")
	}
	app.Do("open:" + next)
	if app.View.Arg != next {
		t.Fatalf("opened %s", app.View.Arg)
	}
	app.Do("nav:back")
	if app.View.Arg != "scp:SCP-173" || app.View.Tab != 1 {
		t.Fatalf("position lost: %+v", app.View)
	}
}

func TestStepSCPByOneAndByHundred(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "entity", Arg: "scp:SCP-173"}
	app.Do("scp:+100")
	if app.View.Arg == "scp:SCP-173" || app.View.Arg == "" {
		t.Fatalf("skip did not move: %s", app.View.Arg)
	}
	moved := app.View.Arg
	app.Do("scp:-100")
	if app.View.Arg != "scp:SCP-173" {
		t.Fatalf("skip back landed on %s, left %s", app.View.Arg, moved)
	}
	app.Do("page:+100")
	if app.View.Page < 8 {
		t.Fatalf("list skip moved %d pages", app.View.Page)
	}
}

func TestRenderDoesNotPanic(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	views := []View{
		{Name: "boot"},
		{Name: "home"},
		{Name: "browse", Kind: "scp"},
		{Name: "entity", Arg: "scp:SCP-173", Tab: 1},
		{Name: "entity", Arg: "site:site-19"},
		{Name: "search", Query: "site 19"},
		{Name: "notices"},
		{Name: "classes"},
	}
	app.Query = "site 19"
	app.Keys = false
	for _, v := range views {
		app.View = v
		im := app.Render()
		if im.Bounds().Dx() != 1236 || im.Bounds().Dy() != 1648 {
			t.Fatalf("%s bounds %v", v.Name, im.Bounds())
		}
	}
}
