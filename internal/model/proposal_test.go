package model

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"foundation-terminal/internal/epub"
)

func TestEveryProposalIsInTheSCPList(t *testing.T) {
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	props := a.OfType("proposal")
	if len(props) != 60 {
		t.Fatalf("proposals %d; expected the complete supplied set of 60", len(props))
	}
	seen := map[string]bool{}
	for _, id := range a.SCPs("", "") {
		seen[id] = true
	}
	if seen["scp:SCP-001"] {
		t.Fatal("the contested slot is still the only SCP-001 row")
	}
	for _, id := range props {
		if !seen[id] {
			t.Fatalf("missing from the SCP list: %s", id)
		}
		e := a.Get(id)
		if e.Title == "" || e.Designation != "SCP-001" {
			t.Fatalf("proposal record %+v", e)
		}
	}
	if a.Get("proposal:dr-clef-s-proposal").Title != "The Gate Guardian" {
		t.Fatal("clef title")
	}
	if !seen["scp:SCP-173"] || !seen["scp:SCP-001-EX"] {
		t.Fatal("ordinary records left the list")
	}
}

func TestResolveUsesCanonicalSCPNumbers(t *testing.T) {
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]string{
		"2":      "scp:SCP-002",
		"002":    "scp:SCP-002",
		"SCP-2":  "scp:SCP-002",
		"96":     "scp:SCP-096",
		"096":    "scp:SCP-096",
		"SCP-96": "scp:SCP-096",
		"173":    "scp:SCP-173",
		"5000":   "scp:SCP-5000",
	} {
		if got := a.Resolve(query); got != want {
			t.Errorf("Resolve(%q) = %q; want %q", query, got, want)
		}
	}
}

func TestEPUBPreferredBookSuppliesBothMetadataAndArticle(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "complete.json")
	second := filepath.Join(dir, "series.json")
	if err := epub.Write(&epub.Index{Path: "complete.epub", Entries: []epub.Entry{{
		Kind: "scp", Designation: "SCP-173", Title: "The Sculpture - The Original",
		Class: "Euclid", Excerpt: "Complete Collection excerpt", Href: "pages/173.xhtml",
	}}}, first); err != nil {
		t.Fatal(err)
	}
	if err := epub.Write(&epub.Index{Path: "series.epub", Entries: []epub.Entry{{
		Kind: "scp", Designation: "SCP-173", Title: "Wrong duplicate title",
		Class: "Keter", Excerpt: "Wrong duplicate excerpt", Href: "EPUB/scp-173.xhtml",
	}}}, second); err != nil {
		t.Fatal(err)
	}
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ApplyEPUB(first); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ApplyEPUB(second); err != nil {
		t.Fatal(err)
	}
	id := a.Resolve("173")
	e := a.Get(id)
	if e.Title != "The Sculpture - The Original" || e.Class != "Euclid" || e.Excerpt != "Complete Collection excerpt" {
		t.Fatalf("later duplicate replaced preferred metadata: %+v", e)
	}
	hit := a.epubHits[id]
	if hit.Path != "complete.epub" || hit.Href != "pages/173.xhtml" {
		t.Fatalf("later duplicate replaced preferred article: %+v", hit)
	}
}

func TestEPUBAddsMissingProposalsAndOrdinarySCPs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.json")
	idx := &epub.Index{Path: "book.epub", Entries: []epub.Entry{
		{Kind: "proposal", Designation: "SCP-001", Title: "Keter Duty", Author: "Roget", Href: "pages/roget.xhtml"},
		{Kind: "scp", Designation: "SCP-99999", Title: "Not in the catalog", Href: "pages/99999.xhtml"},
	}}
	if err := epub.Write(idx, path); err != nil {
		t.Fatal(err)
	}
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	beforeSCP, beforeProposals := a.Count("scp"), a.Count("proposal")
	if _, err := a.ApplyEPUB(path); err != nil {
		t.Fatal(err)
	}
	if a.Count("scp") != beforeSCP+1 {
		t.Fatalf("book-only SCP was not added: before=%d after=%d", beforeSCP, a.Count("scp"))
	}
	id := a.Resolve("99999")
	e := a.Get(id)
	if id != "scp:SCP-99999" || e == nil || e.Title != "Not in the catalog" || e.Stub || !a.HasEPUB(id) {
		t.Fatalf("book-only SCP is not a readable EPUB record: id=%q entity=%+v", id, e)
	}
	found := false
	for _, scpID := range a.SCPs("", "") {
		found = found || scpID == id
	}
	if !found {
		t.Fatal("book-only SCP is still hidden from numeric browsing")
	}
	if a.Count("proposal") != beforeProposals+1 {
		t.Fatalf("book-only proposal was not added: %d", a.Count("proposal"))
	}
	if id := a.matchProposal("Keter Duty", "Roget"); id == "" || !strings.HasPrefix(id, "proposal:epub-") {
		t.Fatalf("proposal id %q", id)
	}
}

func TestEPUBChapterMakesCatalogStubVisible(t *testing.T) {
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	stubID := ""
	for _, id := range a.byType["scp"] {
		if e := a.Get(id); e != nil && e.Stub {
			stubID = id
			break
		}
	}
	if stubID == "" {
		t.Skip("bundled catalog has no SCP stubs")
	}
	e := a.Get(stubID)
	path := filepath.Join(t.TempDir(), "index.json")
	if err := epub.Write(&epub.Index{Path: "book.epub", Entries: []epub.Entry{{
		Kind: "scp", Designation: e.Designation, Href: "pages/full.xhtml",
	}}}, path); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ApplyEPUB(path); err != nil {
		t.Fatal(err)
	}
	if e.Stub || !a.HasEPUB(stubID) {
		t.Fatalf("EPUB-backed stub was not completed: %+v", e)
	}
	for _, id := range a.SCPs("", "") {
		if id == stubID {
			return
		}
	}
	t.Fatalf("EPUB-backed stub is still hidden: %s", stubID)
}

func TestEPUBPrefersBookTextAndCompletesProposals(t *testing.T) {
	path := os.Getenv("FOUNDATION_TEST_EPUB")
	if path == "" {
		path = "/tmp/scp-epub/complete.epub"
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("no local epub")
	}
	idx, err := epub.Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) < 500 {
		t.Fatalf("entries %d", len(idx.Entries))
	}
	var proposals, scp173 int
	for _, e := range idx.Entries {
		if e.Kind == "proposal" {
			proposals++
		}
		if e.Designation == "SCP-173" && e.Kind == "scp" && e.Title != "" {
			scp173++
		}
	}
	if proposals < 5 || scp173 != 1 {
		t.Fatalf("proposals %d scp-173 %d", proposals, scp173)
	}
	dir := t.TempDir()
	dest := filepath.Join(dir, "epub-index.json")
	if err := epub.Write(idx, dest); err != nil {
		t.Fatal(err)
	}
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	before := a.Count("")
	n, err := a.ApplyEPUB(dest)
	if err != nil {
		t.Fatal(err)
	}
	if a.Count("") < before {
		t.Fatalf("archive shrank from %d to %d", before, a.Count(""))
	}
	for _, id := range a.order {
		if strings.HasPrefix(id, "proposal:epub-") {
			if a.Get(id).Type != "proposal" || a.Get(id).Designation != "SCP-001" {
				t.Fatalf("EPUB added a non-proposal record: %+v", a.Get(id))
			}
		}
	}
	if n < 100 {
		t.Fatalf("applied %d", n)
	}
	for _, entry := range idx.Entries {
		if entry.Kind != "scp" || entry.Designation == "SCP-001" || entry.Designation == "SCP-1" {
			continue
		}
		id := a.Resolve(entry.Designation)
		if id == "" || !a.HasEPUB(id) {
			t.Fatalf("EPUB chapter was not merged as a readable record: %+v", entry)
		}
		body := a.EPUBText(id)
		if strings.TrimSpace(body) == "" {
			t.Fatalf("EPUB chapter has no readable text: %+v", entry)
		}
		if len(entry.Parts) > 1 {
			for _, part := range entry.Parts[1:] {
				nested, err := epub.ReadText(path, part)
				if err != nil || nested == "" || !strings.Contains(body, nested) {
					t.Fatalf("nested log is missing from %s: part=%q err=%v", id, part, err)
				}
			}
		}
	}
	body := a.EPUBText("scp:SCP-173")
	if len(body) < 400 || !strings.Contains(body, "The Sculpture") {
		t.Fatalf("173 is not the complete EPUB article: body bytes %d", len(body))
	}
	if id := a.Resolve("96"); id != "scp:SCP-096" || !a.HasEPUB(id) {
		t.Fatalf("SCP-096 did not resolve to its EPUB-backed catalog record: %q", id)
	}
	if body := a.EPUBText("scp:SCP-096"); len(body) < 400 || !strings.Contains(body, "Shy Guy") {
		t.Fatalf("096 is not the complete EPUB article: body bytes %d", len(body))
	}
	clef := a.EPUBText("proposal:dr-clef-s-proposal")
	if len(clef) < 80 {
		t.Fatalf("clef body %d %q", len(clef), a.Get("proposal:dr-clef-s-proposal").Title)
	}
	database := a.matchProposal("The Database", "S Andrew Swann")
	if database == "" || len(a.EPUBText(database)) < 80 {
		t.Fatalf("book-only proposal was not added and read: %q", database)
	}
}

// TestLocalEPUBLibraryHasFullArticlesThroughSeriesSix is an opt-in integration
// test for the supplied Complete Collection plus the local Series I-VI books.
// It validates the merged reader, rather than merely counting sidecar entries.
func TestLocalEPUBLibraryHasFullArticlesThroughSeriesSix(t *testing.T) {
	primary := os.Getenv("FOUNDATION_TEST_EPUB")
	library := os.Getenv("FOUNDATION_TEST_EPUB_LIBRARY")
	if primary == "" || library == "" {
		t.Skip("no local Complete Collection and Series I-VI library")
	}
	series, err := filepath.Glob(filepath.Join(library, "*.epub"))
	if err != nil || len(series) < 12 {
		t.Fatalf("Series I-VI library: %d books, err %v", len(series), err)
	}
	sort.Strings(series)
	paths := append([]string{primary}, series...)
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]epub.Entry{}
	for i, path := range paths {
		idx, err := epub.Build(path)
		if err != nil {
			t.Fatalf("Build(%s): %v", path, err)
		}
		dest := filepath.Join(t.TempDir(), fmt.Sprintf("index-%02d.json", i))
		if err := epub.Write(idx, dest); err != nil {
			t.Fatal(err)
		}
		if _, err := a.ApplyEPUB(dest); err != nil {
			t.Fatalf("ApplyEPUB(%s): %v", path, err)
		}
		for _, entry := range idx.Entries {
			if entry.Kind == "scp" && entry.Designation != "SCP-001" && entry.Designation != "SCP-1" {
				all[entry.Designation] = entry
			}
		}
	}
	for des, entry := range all {
		id := a.Resolve(des)
		if id == "" || !a.HasEPUB(id) {
			t.Fatalf("%s was not merged as an EPUB-backed record", des)
		}
		body := a.EPUBText(id)
		if strings.TrimSpace(body) == "" {
			t.Fatalf("%s has no readable full article at %s", des, entry.Href)
		}
		hit := a.epubHits[id]
		for _, part := range hit.Parts {
			nested, err := epub.ReadText(hit.Path, part)
			if err != nil || strings.TrimSpace(nested) == "" || !strings.Contains(body, nested) {
				t.Fatalf("%s is missing nested part %q from %s", des, part, hit.Path)
			}
		}
	}
	for des, wantTitle := range map[string]string{
		"SCP-173":  "The Sculpture - The Original",
		"SCP-096":  `The "Shy Guy"`,
		"SCP-2769": "An Honest Buck",
		"SCP-4000": "Taboo",
	} {
		id := a.Resolve(des)
		if got := a.Get(id).Title; got != wantTitle {
			t.Errorf("%s title = %q; want %q", des, got, wantTitle)
		}
		if len(a.EPUBText(id)) < 400 {
			t.Errorf("%s full article is unexpectedly short", des)
		}
	}
	if hit := a.epubHits["scp:SCP-173"]; hit.Path != primary || hit.Href != "pages/0210.xhtml" {
		t.Errorf("SCP-173 did not retain the Complete Collection source: %+v", hit)
	}
	if hit := a.epubHits["scp:SCP-2769"]; hit.Path != primary || hit.Href != "pages/2975.xhtml" {
		t.Errorf("SCP-2769 did not retain the Complete Collection source: %+v", hit)
	}
	// These slots have no article file in the supplied books. Every other
	// numeric SCP from 002 through 5999 must resolve to a full local article.
	absent := map[int]bool{3529: true, 4053: true}
	for n := 2; n <= 5999; n++ {
		if absent[n] {
			continue
		}
		des := fmt.Sprintf("SCP-%03d", n)
		id := a.Resolve(des)
		if id == "" || !a.HasEPUB(id) {
			t.Fatalf("numeric coverage gap at %s", des)
		}
	}
	t.Logf("validated %d EPUB-backed SCP designations across %d books", len(all), len(paths))
}
