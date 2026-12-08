package device

import "testing"

func TestTapIsWhereTheFingerLifts(t *testing.T) {
	sp := DesignSpace()
	var s touchState
	if _, _, ok := s.push(evAbs, absMTTracking, 4, sp); ok {
		t.Fatal("finger down was taken as a click")
	}
	s.push(evAbs, absMTX, 20, sp)
	s.push(evAbs, absMTY, 30, sp)
	if _, _, ok := s.push(evSyn, synReport, 0, sp); ok {
		t.Fatal("the touch report was taken as a click")
	}
	s.push(evAbs, absMTX, 500, sp)
	s.push(evAbs, absMTY, 900, sp)
	x, y, ok := s.push(evAbs, absMTTracking, -1, sp)
	if !ok || x != 500 || y != 900 {
		t.Fatalf("lift got %d,%d ok=%v", x, y, ok)
	}
	if _, _, ok := s.push(evKey, btnTouch, 0, sp); ok {
		t.Fatal("the same lift was delivered twice")
	}
}

func TestButtonReleaseIsTheClick(t *testing.T) {
	sp := Space{PanelW: 800, PanelH: 600, DesignW: 1236, DesignH: 1648}
	var s touchState
	s.push(evKey, btnTouch, 1, sp)
	s.push(evAbs, absX, 120, sp)
	s.push(evAbs, absY, 240, sp)
	x, y, ok := s.push(evKey, btnTouch, 0, sp)
	// 120 of 800 across is 185 of 1236; 240 of 600 down is 659 of 1648.
	if !ok || x != 185 || y != 659 {
		t.Fatalf("release got %d,%d ok=%v, want 185,659", x, y, ok)
	}
}

// A device that reports its own pixel size still lands where the finger was,
// and a design panel is untouched, because that is the Paperwhite.
func TestScaleMapsBothRangesIntoTheInterface(t *testing.T) {
	pw := Space{PanelW: 758, PanelH: 1024, DesignW: 1236, DesignH: 1648}
	if got := scale(758, pw.PanelW, pw.DesignW); got != 1236 {
		t.Fatalf("panel 758 of 758 mapped to %d", got)
	}
	if got := scale(0, pw.PanelW, pw.DesignW); got != 0 {
		t.Fatalf("panel 0 mapped to %d", got)
	}
	cap := Space{PanelW: 1236, PanelH: 1648, DesignW: 1236, DesignH: 1648}
	if got := scale(4096, cap.PanelW, cap.DesignW); got != 1236 {
		t.Fatalf("capacitive 4096 mapped to %d", got)
	}
	if got := scale(2048, cap.PanelW, cap.DesignW); got != 618 {
		t.Fatalf("capacitive 2048 mapped to %d", got)
	}
}
