package ui

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"foundation-terminal/internal/epub"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
)

// The case file's provenance line may only name the text that is actually on
// the sheet. A chapter the book supplies is EPUB source; anything else is a
// local record, and a mapped chapter whose book is gone must not keep the
// book's credit.
func TestCaseFileSourceFollowsTheTextOnScreen(t *testing.T) {
	dir := t.TempDir()
	book := filepath.Join(dir, "collection.epub")
	chapter := `<html><body><div id="page-content">
<p>Item #: SCP-173</p>
<p>Object Class: Euclid</p>
<p>Special Containment Procedures: Item SCP-173 is to be kept in a locked container at all times. FIELD MARKER FROM THE BOOK.</p>
</div></body></html>`
	if err := writeZip(book, map[string]string{"pages/173.xhtml": chapter}); err != nil {
		t.Fatal(err)
	}
	sidecar := filepath.Join(dir, "index.json")
	if err := epub.Write(&epub.Index{Version: epub.IndexVersion, Path: book,
		Entries: []epub.Entry{{Kind: "scp", Designation: "SCP-173", Title: "The Sculpture",
			Class: "Euclid", Href: "pages/173.xhtml"}}}, sidecar); err != nil {
		t.Fatal(err)
	}
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ApplyEPUB(sidecar); err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	u := &UI{A: app}

	body, fromEPUB := u.articleBody(db.Get("scp:SCP-173"))
	if !fromEPUB || !strings.Contains(body, "FIELD MARKER FROM THE BOOK") {
		t.Fatalf("the book's chapter was not used: fromEPUB=%v", fromEPUB)
	}
	if got := sourceLabel(db, "scp:SCP-173", fromEPUB); got != "EPUB SOURCE  ·  ARTICLE + LOGS" {
		t.Fatalf("label for a book chapter: %q", got)
	}

	// A book that was indexed and then taken off the device: the terminal has
	// never read that chapter, so the record keeps only its local extract and
	// the line must name that instead of a book that is not there.
	gone := filepath.Join(dir, "gone.epub")
	if err := writeZip(gone, map[string]string{"pages/173.xhtml": chapter}); err != nil {
		t.Fatal(err)
	}
	goneSidecar := filepath.Join(dir, "gone.json")
	if err := epub.Write(&epub.Index{Version: epub.IndexVersion, Path: gone,
		Entries: []epub.Entry{{Kind: "scp", Designation: "SCP-173", Title: "The Sculpture",
			Class: "Euclid", Href: "pages/173.xhtml"}}}, goneSidecar); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	db2, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db2.ApplyEPUB(goneSidecar); err != nil {
		t.Fatal(err)
	}
	app2 := New(db2, state.Demo())
	app2.Unlocked = true
	u2 := &UI{A: app2}
	body, fromEPUB = u2.articleBody(db2.Get("scp:SCP-173"))
	if fromEPUB || strings.Contains(body, "FIELD MARKER FROM THE BOOK") {
		t.Fatalf("a missing book still claimed its chapter: fromEPUB=%v", fromEPUB)
	}
	if strings.TrimSpace(body) == "" {
		t.Fatal("the local extract disappeared with the book")
	}
	if got := sourceLabel(db2, "scp:SCP-173", fromEPUB); got != "LOCAL RECORD  ·  BOOK NOT ON DEVICE" {
		t.Fatalf("label for a mapped but absent book: %q", got)
	}
	// A record no book ever carried stays a local record.
	if got := sourceLabel(db2, "scp:SCP-999", false); got != "LOCAL RECORD  ·  NOT IN THIS EPUB" {
		t.Fatalf("label for a bookless record: %q", got)
	}
}

// The sheet closes with an end-of-file mark drawn from the bundle, after the
// last line and never in the middle of the article.
func TestCaseFileClosesWithAnEndMark(t *testing.T) {
	db, err := model.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := New(db, state.Demo())
	app.Unlocked = true
	u := &UI{A: app, C: render.New(render.Terminal())}
	lines := u.buildFileLines(db.Get("scp:SCP-173"), 700, "")
	if len(lines) < 3 {
		t.Fatalf("file lines %d", len(lines))
	}
	ends := 0
	for _, ln := range lines {
		if ln.end {
			ends++
		}
	}
	if ends != 1 || !lines[len(lines)-1].end {
		t.Fatalf("the article carries %d end marks, last line end=%v", ends, lines[len(lines)-1].end)
	}
	if lines[len(lines)-2].text != "SCP Wiki contributors  ·  CC BY-SA 3.0" {
		t.Fatalf("unexpected line before the end mark: %q", lines[len(lines)-2].text)
	}
	pages := paginate(lines, 1200)
	last := pages[len(pages)-1]
	if !last[len(last)-1].end {
		t.Fatal("the end mark was paginated away from the last page")
	}

	// The mark itself is real artwork from the bundle, not a drawn placeholder.
	c := render.New(render.Terminal())
	mark := &UI{A: app, C: c}
	mark.endMark(472, 1200, 700, render.Terminal().Bone)
	if !darkNear(c.Image(), 822, 1244) {
		t.Fatal("the end-of-file mark was not drawn")
	}
}

func writeZip(path string, files map[string]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return err
		}
	}
	return zw.Close()
}
