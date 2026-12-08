package model

import "testing"

func TestGraph(t *testing.T) {
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if a.Count("scp") < 8000 {
		t.Fatalf("scp count %d", a.Count("scp"))
	}
	if a.EdgeCount() < 100000 {
		t.Fatalf("edges %d", a.EdgeCount())
	}
	e := a.Get("scp:SCP-173")
	if e == nil || e.Title != "The Sculpture" || e.Class != "Euclid" {
		t.Fatalf("173 %+v", e)
	}
	var contained bool
	for _, ed := range a.Out("scp:SCP-173") {
		if ed.Type == "contained-at" && ed.To == "site:site-19" && ed.Confidence == "documented" {
			contained = true
		}
	}
	if !contained {
		t.Fatal("173 not documented at site-19")
	}
	if len(a.In("scp:SCP-173")) < 20 {
		t.Fatalf("173 cited-by %d", len(a.In("scp:SCP-173")))
	}
	logID := "doc:experiment-log-t-98816-oc108-682"
	var saw173 bool
	for _, ed := range a.Out(logID) {
		if ed.To == "scp:SCP-173" {
			saw173 = true
		}
	}
	if !saw173 {
		t.Fatal("682 experiment log does not reference 173")
	}
	hits := a.Search("nine tailed fox", 8)
	if len(hits) == 0 || hits[0].ID != "mtf:mtf-epsilon-11" {
		t.Fatalf("search hits %+v", hits)
	}
	if a.Resolve("173") != "scp:SCP-173" {
		t.Fatal("resolve")
	}
}
