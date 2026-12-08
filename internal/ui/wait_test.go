package ui

import (
	"testing"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
)

func TestOrdinaryActionsSkipTheWait(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	if app.State.Refresh != "full" {
		t.Fatal("the demo profile already forces a partial refresh")
	}

	app.View = View{Name: "auth"}
	prev := "auth\n\n0"
	app.Do("pin:4")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a pin digit took the loading path")
	}
	app.Do("key:a")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a keyboard letter took the loading path")
	}

	app.View = View{Name: "entity", Arg: "scp:SCP-173"}
	app.Keys = false
	prev = "entity\nscp:SCP-173\n0"
	app.Do("page:next")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a page turn took the loading path")
	}
	app.Do("page:+100")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a long page turn took the loading path")
	}
	app.Do("page:-100")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a page skip took the loading path")
	}
	app.Do("tab:1")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a tab took the loading path")
	}
	app.Do("filter:Keter")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a filter took the loading path")
	}

	app.View = View{Name: "entity", Arg: "scp:SCP-173", Tab: 0, Page: 0}
	prev = "entity\nscp:SCP-173\n0"
	app.Do("scp:next")
	if app.View.Arg == "scp:SCP-173" {
		t.Fatal("the sidebar did not move")
	}
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a sidebar step took the loading path")
	}
	app.Do("scp:+100")
	if app.Busy || app.FullRefresh(false, prev) {
		t.Fatal("a sidebar skip took the loading path")
	}

	app.Do("page:next")
	if app.Busy || !app.Side {
		t.Fatal("a page turn inside the case file used the full loader")
	}
	app.Do("key:a")
	if app.Busy || app.Side {
		t.Fatal("a letter raised a loader")
	}
	app.Do("key:ok")
	if app.Busy || app.Side {
		t.Fatal("the search key raised a loader")
	}

	app.View = View{Name: "entity", Arg: "scp:SCP-173", Tab: 1}
	app.Do("open:scp:SCP-096")
	if app.View.Arg != "scp:SCP-096" {
		t.Fatalf("case file opened %s", app.View.Arg)
	}
	if app.Busy || !app.Side {
		t.Fatal("a link inside the case file used the full loader")
	}

	app.View = View{Name: "browse", Kind: "scp"}
	fresh := "scp:SCP-055"
	if articleCached(fresh) {
		return
	}
	app.Do("open:" + fresh)
	if !app.Busy || app.Side {
		t.Fatal("opening a file from the directory should use the centered loader")
	}
}

func TestDigitDoesNotRebuildPaper(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "auth"}
	app.Render()
	n := render.SheetBuilds()
	app.Do("pin:1")
	app.Render()
	app.Do("pin:2")
	app.Render()
	if render.SheetBuilds() != n {
		t.Fatalf("digits milled a new sheet: %d to %d", n, render.SheetBuilds())
	}
}

func TestAuthenticationSkipsTheFullPanelPaperPass(t *testing.T) {
	app := New(nil, state.Demo())
	app.View = View{Name: "auth"}
	im := app.Render()
	// This corner is outside every control. Exact stock proves Render did not
	// walk the whole panel applying decorative grain to a PIN interaction.
	r, g, b, _ := im.At(render.W-20, render.H-20).RGBA()
	want := app.theme().Bg
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B {
		t.Fatalf("PIN background = %d,%d,%d; want flat stock %d,%d,%d", r>>8, g>>8, b>>8, want.R, want.G, want.B)
	}
}

func TestPageTurnReusesArticleLines(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	app.View = View{Name: "entity", Arg: "scp:SCP-682"}
	app.Render()
	n := ArticleBuilds()
	if n < 1 {
		t.Fatal("the case file was not wrapped")
	}
	sheets := render.SheetBuilds()
	app.Do("page:next")
	app.Render()
	app.Do("page:next")
	app.Render()
	app.Do("page:prev")
	app.Render()
	if ArticleBuilds() != n {
		t.Fatalf("page turns wrapped the article again: %d to %d", n, ArticleBuilds())
	}
	if app.Busy {
		t.Fatal("a page turn set the loading path")
	}
	if render.SheetBuilds() != sheets {
		t.Fatalf("page turns milled new paper: %d to %d", sheets, render.SheetBuilds())
	}
}

func TestClassAliasesUseObjectIcons(t *testing.T) {
	for _, class := range []string{"Safe", "EUCLID", "Keter/Esoteric", "Unclassified", "Neutralized", "Pending"} {
		if classKey(class) == "" {
			t.Fatalf("no object-class icon for %q", class)
		}
	}
}
