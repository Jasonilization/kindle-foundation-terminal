package main

import (
	"testing"

	"foundation-terminal/internal/state"
	"foundation-terminal/internal/ui"
)

func TestEPUBWorkStaysOutOfAuthenticationAndCouncilNavigation(t *testing.T) {
	app := ui.New(nil, state.Demo())
	app.Unlocked = false
	app.View = ui.View{Name: "auth"}
	if canServiceEPUB(app) {
		t.Fatal("EPUB work was allowed behind the access-code screen")
	}
	app.Unlocked = true
	app.View = ui.View{Name: "council-member", Arg: "1"}
	if canServiceEPUB(app) {
		t.Fatal("EPUB work was allowed to interrupt a council member view")
	}
	app.View = ui.View{Name: "home"}
	if !canServiceEPUB(app) {
		t.Fatal("the unlocked home screen could not service EPUB updates")
	}
	app.State.SetupDone = false
	if canServiceEPUB(app) {
		t.Fatal("EPUB work was allowed before setup finished")
	}
}
