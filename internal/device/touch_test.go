package device

import "testing"

func TestTapIsWhereTheFingerLifts(t *testing.T) {
	var s touchState
	if _, _, ok := s.push(evAbs, absMTTracking, 4, 1236, 1648); ok {
		t.Fatal("finger down was taken as a click")
	}
	s.push(evAbs, absMTX, 20, 1236, 1648)
	s.push(evAbs, absMTY, 30, 1236, 1648)
	if _, _, ok := s.push(evSyn, synReport, 0, 1236, 1648); ok {
		t.Fatal("the touch report was taken as a click")
	}
	s.push(evAbs, absMTX, 500, 1236, 1648)
	s.push(evAbs, absMTY, 900, 1236, 1648)
	x, y, ok := s.push(evAbs, absMTTracking, -1, 1236, 1648)
	if !ok || x != 500 || y != 900 {
		t.Fatalf("lift got %d,%d ok=%v", x, y, ok)
	}
	if _, _, ok := s.push(evKey, btnTouch, 0, 1236, 1648); ok {
		t.Fatal("the same lift was delivered twice")
	}
}

func TestButtonReleaseIsTheClick(t *testing.T) {
	var s touchState
	s.push(evKey, btnTouch, 1, 800, 600)
	s.push(evAbs, absX, 120, 800, 600)
	s.push(evAbs, absY, 240, 800, 600)
	x, y, ok := s.push(evKey, btnTouch, 0, 800, 600)
	if !ok || x != 120 || y != 240 {
		t.Fatalf("release got %d,%d ok=%v", x, y, ok)
	}
}
