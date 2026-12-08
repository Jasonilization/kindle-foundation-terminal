package ui

import (
	"testing"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/state"
)

func TestKeyboardTapUsesTheDrawnKey(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Load(t.TempDir()))
	app.Enter()
	app.Fast = true
	app.Render()
	var x, y int
	found := false
	for _, h := range app.Hits {
		if h.ID == "pin:1" {
			x = (h.R.Min.X + h.R.Max.X) / 2
			y = (h.R.Min.Y + h.R.Max.Y) / 2
			found = true
			break
		}
	}
	if !found {
		t.Fatal("the code pad was not drawn")
	}
	if !app.Tap(x, y) || app.Pin != "1" {
		t.Fatalf("the digit did not register, code %q", app.Pin)
	}
	if app.Tap(1, 1) {
		t.Fatal("a tap between the keys redrew the page")
	}
}

func TestSearchKeyboardOpensExactSCPNumber(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "search"}
	app.Keys = true
	app.Fast = true
	app.Render()
	foundDigit := false
	for _, hit := range app.Hits {
		if hit.ID == "key:7" {
			foundDigit = true
			break
		}
	}
	if !foundDigit {
		t.Fatal("search keyboard has no numeric keys")
	}
	for _, key := range []string{"7", "1", "7", "9"} {
		app.Do("key:" + key)
	}
	app.Do("key:ok")
	if app.View.Name != "entity" || app.View.Arg != "scp:SCP-7179" || app.Keys {
		t.Fatalf("exact SCP lookup = %+v, keys=%v", app.View, app.Keys)
	}
	app.Do("nav:back")
	if app.View.Name != "search" || app.View.Query != "7179" {
		t.Fatalf("back did not restore the numeric search: %+v", app.View)
	}

	app.View = View{Name: "search", Query: "not a designation"}
	app.Query = "not a designation"
	app.Keys = true
	app.Do("key:ok")
	if app.View.Name != "search" || app.View.Query != "not a designation" || app.Keys {
		t.Fatalf("ordinary search was not retained: %+v, keys=%v", app.View, app.Keys)
	}
}

func TestDirectSCPNumberPadOpens7179(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "home"}
	app.Fast = true
	app.Render()
	found := false
	for _, hit := range app.Hits {
		found = found || hit.ID == "go:scp-lookup||"
	}
	if !found {
		t.Fatal("home has no direct SCP number lookup")
	}
	app.Do("go:scp-lookup||")
	app.Render()
	found = false
	for _, hit := range app.Hits {
		found = found || hit.ID == "scpnum:7"
	}
	if !found {
		t.Fatal("direct designation screen has no numeric keypad")
	}
	for _, key := range []string{"7", "1", "7", "9"} {
		app.Do("scpnum:" + key)
	}
	app.Do("scpnum:ok")
	if app.View.Name != "entity" || app.View.Arg != "scp:SCP-7179" || app.View.Tab != 0 {
		t.Fatalf("7179 did not open directly: %+v", app.View)
	}
	app.Do("nav:back")
	if app.View.Name != "scp-lookup" || app.View.Query != "7179" {
		t.Fatalf("back did not restore the number pad: %+v", app.View)
	}
}

func TestTypingDoesNotFlash(t *testing.T) {
	app := New(nil, state.Demo())
	app.View = View{Name: "setup"}
	if app.FullRefresh(false, "setup") {
		t.Fatal("a letter asked for a full flash")
	}
	app.View = View{Name: "home"}
	app.Keys = false
	if !app.FullRefresh(false, "setup") {
		t.Fatal("leaving the keyboard did not refresh")
	}
}
