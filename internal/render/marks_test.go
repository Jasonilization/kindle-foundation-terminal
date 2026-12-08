package render

import (
	"image"
	"testing"
)

func TestFitRectContainsWholeSourceWithoutStretching(t *testing.T) {
	source := image.Rect(0, 0, 1024, 569)
	destination := image.Rect(32, 100, 1212, 760)
	fitted := FitRect(source, destination)
	if fitted.Empty() || !fitted.In(destination) {
		t.Fatalf("fitted rectangle %v is outside destination %v", fitted, destination)
	}
	if fitted.Dx() != 1180 || fitted.Dy() != 655 {
		t.Fatalf("fitted rectangle = %v, want 1180x655", fitted)
	}
	if fitted.Min.X != destination.Min.X {
		t.Fatalf("wide source should use the full destination width: %v", fitted)
	}
	if FitRect(image.Rectangle{}, destination) != (image.Rectangle{}) {
		t.Fatal("empty source produced a drawable rectangle")
	}
}
