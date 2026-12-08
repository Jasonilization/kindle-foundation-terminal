package ui

import "testing"

func TestPhotoOrder(t *testing.T) {
	got := []string{"SCP-10", "SCP-2", "SCP-2-EX", "SCP-10-EX"}
	if photoLess(got[0], got[1]) {
		t.Fatal("SCP-10 sorted before SCP-2")
	}
	if !photoLess("SCP-2", "SCP-2-EX") {
		t.Fatal("base file should precede its suffix")
	}
	if !photoLess("SCP-2", "SCP-10") {
		t.Fatal("numeric order")
	}
}
