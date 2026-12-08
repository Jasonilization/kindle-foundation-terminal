package ui

import (
	"fmt"
	"image"
	"testing"

	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
)

func TestCouncilShowsWholePlateAndIndividualMemberTargets(t *testing.T) {
	app := New(nil, state.Demo())
	app.State.O5 = true
	app.Unlocked = true
	app.View = View{Name: "council"}
	app.Fast = true
	app.Render()

	counts := map[string]int{}
	for _, hit := range app.Hits {
		counts[hit.ID]++
	}
	for number := 1; number <= 13; number++ {
		id := fmt.Sprintf("council:%d", number)
		want := 2 // one target on the portrait and one in the seat index
		if number == 7 {
			want = 1 // the source plate intentionally has no O5-7 portrait
		}
		if counts[id] != want {
			t.Errorf("%s has %d targets, want %d", id, counts[id], want)
		}
	}

	// Verify that every pictured target comes from the same aspect-preserving
	// fit as the drawn plate, rather than the old cropped full-image jump.
	destination := image.Rect(32, 178, 1212, 828)
	fitted := render.FitRect(councilSource, destination)
	for _, member := range councilMembers {
		if member.NotPictured {
			continue
		}
		target := fittedCouncilRect(member.Target, fitted)
		if target.Empty() || !target.In(fitted) {
			t.Errorf("O5-%d target %v is outside the complete plate %v", member.Number, target, fitted)
		}
	}
}

func TestCouncilMemberDetailsAndNavigation(t *testing.T) {
	app := New(nil, state.Demo())
	app.State.O5 = true
	app.Unlocked = true
	app.View = View{Name: "council"}
	for number := 1; number <= 13; number++ {
		app.Do(fmt.Sprintf("council:%d", number))
		if app.View.Name != "council-member" || app.View.Arg != fmt.Sprintf("%d", number) {
			t.Fatalf("open O5-%d: %+v", number, app.View)
		}
		app.Fast = true
		app.Render()
		app.Do("nav:back")
	}
	app.Do("council:1")
	app.Do("council:prev")
	if app.View.Arg != "13" {
		t.Fatalf("previous from O5-1 = %q, want 13", app.View.Arg)
	}
	app.Do("council:next")
	if app.View.Arg != "1" {
		t.Fatalf("next from O5-13 = %q, want 1", app.View.Arg)
	}
}

func TestFittedCouncilRectHonorsNonZeroOrigin(t *testing.T) {
	fitted := image.Rect(100, 200, 1124, 769)
	source := image.Rect(0, 0, 1024, 569)
	if got := fittedCouncilRect(source, fitted); got != fitted {
		t.Fatalf("full source fitted to %v, want %v", got, fitted)
	}
}
