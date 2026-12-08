package render

import "testing"

func TestChartClassMarks(t *testing.T) {
	c := NewPlain(Terminal())
	if !c.Mark("class:safe", 10, 10, 140) {
		t.Fatal("safe mark missing")
	}
	if !c.Mark("class:euclid", 180, 10, 140) {
		t.Fatal("euclid mark missing")
	}
	if !c.Mark("class:esoteric", 10, 180, 140) {
		t.Fatal("esoteric mark missing")
	}
	if !c.Mark("class:apollyon", 180, 180, 140) {
		t.Fatal("apollyon mark missing")
	}
	if !c.Mark("class:maksur", 350, 10, 140) {
		t.Fatal("maksur mark missing")
	}
	if !c.Mark("emerg:keter-escaped", 350, 180, 120) {
		t.Fatal("emergency mark missing")
	}
	dark := func(x, y int) bool {
		r, _, _, _ := c.Image().At(x, y).RGBA()
		return r>>8 < 80
	}
	if !dark(80, 80) {
		t.Fatal("the safe bar is not in the middle")
	}
	if dark(250, 80) {
		t.Fatal("the euclid gap was filled")
	}
	if !dark(80, 250) {
		t.Fatal("esoteric was not the solid mark")
	}
	if dark(250, 250) {
		t.Fatal("apollyon was not an open ring")
	}
	r, g, b, _ := c.Image().At(410, 240).RGBA()
	if r>>8 < 120 || g>>8 > 90 || b>>8 > 90 {
		t.Fatal("the emergency mark was not red")
	}
}
