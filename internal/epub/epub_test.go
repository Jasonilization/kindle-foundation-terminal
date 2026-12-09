package epub

import (
	"archive/zip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildLeavesAReadableIndex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.epub")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	write := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	write("META-INF/container.xml", `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>`)
	write("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf"><manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`)
	write("OEBPS/c1.xhtml", `<html><body><p><strong>Item #:</strong> SCP-173</p><p><strong>Object Class:</strong> Euclid</p><p>Moved to Site-19. See SCP-682.</p></body></html>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) == 0 {
		t.Fatal("no entries")
	}
	found := false
	for _, e := range idx.Entries {
		if e.Designation == "SCP-682" {
			t.Fatalf("a mention was indexed as its own record: %+v", e)
		}
		if e.Designation == "SCP-173" && e.Href == "OEBPS/c1.xhtml" {
			found = true
		}
	}
	if !found || len(idx.Entries) != 1 {
		t.Fatalf("%+v", idx.Entries)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != info.Size() {
		t.Fatal("epub size changed")
	}
}

func TestContentsListsProposalsAndNotSectionHeads(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "toc.epub")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	write := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	write("META-INF/container.xml", `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`)
	write("content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf"><manifest><item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/><item id="c1" href="pages/clef.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`)
	write("toc.ncx", `<?xml version="1.0"?><ncx><navMap>
<navPoint><navLabel><text>001 Proposals</text></navLabel><content src="pages/index.xhtml"/></navPoint>
<navPoint><navLabel><text>Dr Clef's Proposal: The Gate Guardian</text></navLabel><content src="pages/clef.xhtml"/></navPoint>
<navPoint><navLabel><text>SCP-173: The Sculpture</text></navLabel><content src="pages/173.xhtml"/></navPoint>
<navPoint><navLabel><text>Articles 002-099</text></navLabel><content src="pages/series.xhtml"/></navPoint>
</navMap></ncx>`)
	write("pages/clef.xhtml", `<html><body><p>The Gate Guardian stands at the gate. See SCP-682.</p></body></html>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 2 {
		t.Fatalf("entries %+v", idx.Entries)
	}
	var sawProp, saw173 bool
	for _, e := range idx.Entries {
		if e.Designation == "SCP-682" {
			t.Fatal("mention became a record")
		}
		if e.Kind == "proposal" && e.Title == "The Gate Guardian" && e.Author == "Dr Clef" && e.Href == "pages/clef.xhtml" {
			sawProp = true
		}
		if e.Kind == "scp" && e.Designation == "SCP-173" && e.Title == "The Sculpture" {
			saw173 = true
		}
	}
	if !sawProp || !saw173 {
		t.Fatalf("%+v", idx.Entries)
	}
	text, err := ReadText(path, "pages/clef.xhtml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Gate Guardian") {
		t.Fatalf("body %q", text)
	}
}

func TestLocateAllAndStableIndexPaths(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")
	docs := filepath.Join(root, "documents")
	envDir := filepath.Join(root, "configured")
	for _, dir := range []string{stateDir, docs, filepath.Join(docs, "nested"), filepath.Join(docs, "nested", "too-deep"), envDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile := func(path string, size int) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Repeat("x", size)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := filepath.Join(envDir, "first.epub")
	second := filepath.Join(envDir, "second.epub")
	legacy := filepath.Join(root, "legacy.epub")
	rootBook := filepath.Join(docs, "root.EPUB")
	nestedBook := filepath.Join(docs, "nested", "nested.epub")
	writeFile(first, 1)
	writeFile(second, 2)
	writeFile(legacy, 3)
	writeFile(rootBook, 20)
	writeFile(nestedBook, 10)
	writeFile(filepath.Join(docs, "nested", "too-deep", "ignored.epub"), 100)
	writeFile(filepath.Join(docs, "not-an-epub.txt"), 100)
	if err := os.WriteFile(filepath.Join(stateDir, "epub.path"), []byte("\n"+legacy+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SCP_ARCHIVE_EPUB", strings.Join([]string{first, " ", second, first}, string(os.PathListSeparator)))

	got := locateAll(stateDir, docs)
	want := []string{first, second, rootBook, nestedBook, legacy}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LocateAll() = %#v, want %#v", got, want)
	}
	if got := Locate(stateDir); got != first {
		t.Fatalf("Locate() = %q, want first configured book %q", got, first)
	}

	indexPath := IndexPath(stateDir, first)
	if again := IndexPath(stateDir, first); again != indexPath {
		t.Fatalf("IndexPath is unstable: %q != %q", again, indexPath)
	}
	if filepath.Dir(indexPath) != filepath.Join(stateDir, "epub-index") || filepath.Ext(indexPath) != ".json" {
		t.Fatalf("unexpected sidecar path %q", indexPath)
	}
	otherSameName := IndexPath(stateDir, filepath.Join(root, "elsewhere", "first.epub"))
	if otherSameName == indexPath {
		t.Fatalf("same-named books share a sidecar: %q", indexPath)
	}

	// A single-book legacy sidecar remains valid for Stale and existing readers.
	legacyIndex := filepath.Join(stateDir, "epub-index.json")
	info, err := os.Stat(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(&Index{Version: IndexVersion, Path: first, Bytes: info.Size(), Entries: []Entry{}}, legacyIndex); err != nil {
		t.Fatal(err)
	}
	if Stale(first, legacyIndex) {
		t.Fatal("legacy sidecar was not accepted")
	}
}

func TestBuildEPUB3NavPreservesProposalsAndNormalizesHREFs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "epub3.epub")
	writeTestEPUB(t, path, map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>`,
		"OEBPS/content.opf":      `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" xmlns:epub="http://www.idpf.org/2007/epub"><manifest><item id="nav" href="nav.xhtml" properties="nav" media-type="application/xhtml+xml"/><item id="clef" href="proposals/clef.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="clef"/></spine></package>`,
		"OEBPS/nav.xhtml": `<?xml version="1.0"?><html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/epub"><body><nav epub:type="toc"><ol>
<li><a href="proposals/clef.xhtml">Dr Clef's Proposal: <span>The Gate Guardian</span></a></li>
<li><a href="proposals/gears.xhtml">Dr Gears' Proposal: The Factory</a></li>
<li><a href="articles/173.xhtml#item">SCP-173: Shared Title</a></li>
<li><a href="articles/682.xhtml">SCP-682: Shared Title</a></li>
<li><a href="proposals/clef.xhtml">Dr Clef's Proposal: The Gate Guardian</a></li>
</ol></nav><nav epub:type="landmarks"><ol><li><a href="landmark.xhtml">SCP-999: Landmark Only</a></li></ol></nav></body></html>`,
		"OEBPS/proposals/clef.xhtml":  `<html><body><p>The Gate Guardian stands at the gate.</p></body></html>`,
		"OEBPS/proposals/gears.xhtml": `<html><body><p>The Factory.</p></body></html>`,
		"OEBPS/articles/173.xhtml":    `<html><body><p>The sculpture.</p></body></html>`,
		"OEBPS/articles/682.xhtml":    `<html><body><p>The reptile.</p></body></html>`,
	})
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 4 {
		t.Fatalf("got %d entries, want two proposals and two distinct SCPs: %+v", len(idx.Entries), idx.Entries)
	}
	byTitle := map[string]Entry{}
	designations := map[string]bool{}
	for _, entry := range idx.Entries {
		byTitle[entry.Title] = entry
		if entry.Kind == "scp" {
			designations[entry.Designation] = true
		}
	}
	clef := byTitle["The Gate Guardian"]
	if clef.Kind != "proposal" || clef.Designation != "SCP-001" || clef.Href != "OEBPS/proposals/clef.xhtml" {
		t.Fatalf("unexpected Clef proposal: %+v", clef)
	}
	if gears := byTitle["The Factory"]; gears.Kind != "proposal" || gears.Author != "Dr Gears" {
		t.Fatalf("second SCP-001 proposal was lost: %+v", gears)
	}
	if !designations["SCP-173"] || !designations["SCP-682"] {
		t.Fatalf("same-titled designations were incorrectly deduplicated: %+v", idx.Entries)
	}
	if _, ok := byTitle["Landmark Only"]; ok {
		t.Fatal("non-TOC nav was indexed")
	}
	text, err := ReadText(path, clef.Href)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Gate Guardian") {
		t.Fatalf("normalized href is not readable: %q", text)
	}
}

func TestNestedLogsAndPartialSpineStayWithTheirSCP(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested.epub")
	writeTestEPUB(t, path, map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="OEBPS/content.opf"/></rootfiles></container>`,
		"OEBPS/content.opf": `<package><manifest>
			<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
			<item id="main" href="pages/173.xhtml" media-type="application/xhtml+xml"/>
			<item id="new" href="pages/7179.xhtml" media-type="application/xhtml+xml"/>
		</manifest><spine><itemref idref="main"/><itemref idref="new"/></spine></package>`,
		"OEBPS/toc.ncx": `<ncx><navMap><navPoint>
			<navLabel><text>SCP-173: The Sculpture</text></navLabel><content src='pages/173.xhtml'/>
			<navPoint><navLabel><text>Interview Log 173-1</text></navLabel><content src='logs/interview.xhtml'/></navPoint>
			<navPoint><navLabel><text>Exploration Log 173-2</text></navLabel><content src='logs/exploration.xhtml'/></navPoint>
		</navPoint></navMap></ncx>`,
		"OEBPS/pages/173.xhtml":        `<html><body><p>Item #: SCP-173</p><p>Object Class: Euclid</p><p>Description: Main article first.</p></body></html>`,
		"OEBPS/logs/interview.xhtml":   `<html><body><p>Interview Log 173-1</p><p>Interview text second.</p></body></html>`,
		"OEBPS/logs/exploration.xhtml": `<html><body><p>Exploration Log 173-2</p><p>Exploration text third.</p></body></html>`,
		"OEBPS/pages/7179.xhtml":       `<html><body><p>Item #: SCP-7179</p><p>Object Class: Safe</p><p>Description: Present in the spine but absent from the partial contents.</p></body></html>`,
	})
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 2 {
		t.Fatalf("got %d entries, want SCP-173 and spine-only SCP-7179: %+v", len(idx.Entries), idx.Entries)
	}
	var main Entry
	for _, entry := range idx.Entries {
		if entry.Designation == "SCP-173" {
			main = entry
		}
		if entry.Designation == "SCP-7179" && entry.Class != "Safe" {
			t.Fatalf("spine metadata was lost: class=%q entry=%+v", entry.Class, entry)
		}
	}
	wantParts := []string{"OEBPS/pages/173.xhtml", "OEBPS/logs/interview.xhtml", "OEBPS/logs/exploration.xhtml"}
	if main.Class != "Euclid" || !reflect.DeepEqual(main.Parts, wantParts) {
		t.Fatalf("nested entry = %+v, want parts %+v", main, wantParts)
	}
	text, err := ReadTextParts(path, main.Parts)
	if err != nil {
		t.Fatal(err)
	}
	first := strings.Index(text, "Main article first")
	second := strings.Index(text, "Interview text second")
	third := strings.Index(text, "Exploration text third")
	if first < 0 || second <= first || third <= second {
		t.Fatalf("article/log order was not preserved: %q", text)
	}
}

func TestEPUB3NestedNavigationKeepsArticleParts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested-nav.epub")
	writeTestEPUB(t, path, map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf":            `<package><manifest><item id="nav" href="nav.xhtml" properties="nav"/><item id="main" href="173.xhtml"/></manifest><spine><itemref idref="main"/></spine></package>`,
		"nav.xhtml":              `<html xmlns:epub="http://www.idpf.org/2007/epub"><body><nav epub:type="toc"><ol><li><a href="173.xhtml">SCP-173: <span>The Sculpture</span></a><ol><li><a href="log.xhtml">Incident 173-A</a></li></ol></li></ol></nav></body></html>`,
		"173.xhtml":              `<html><body><p>Item #: SCP-173</p><p>Object Class: Euclid</p></body></html>`,
		"log.xhtml":              `<html><body><p>Incident 173-A</p><p>The complete incident.</p></body></html>`,
	})
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 1 || !reflect.DeepEqual(idx.Entries[0].Parts, []string{"173.xhtml", "log.xhtml"}) {
		t.Fatalf("EPUB 3 nested navigation = %+v", idx.Entries)
	}
}

func TestTOCArticleIdentityIgnoresMetadataAndQuotedSCPFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "series.epub")
	writeTestEPUB(t, path, map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf": `<package><manifest>
			<item id="nav" href="nav.xhtml" properties="nav"/>
			<item id="tale" href="tale.xhtml"/><item id="096" href="scp-096.xhtml"/><item id="4000" href="taboo.xhtml"/>
		</manifest><spine><itemref idref="tale"/><itemref idref="096"/><itemref idref="4000"/></spine></package>`,
		"nav.xhtml": `<html xmlns:epub="http://www.idpf.org/2007/epub"><body><nav epub:type="toc"><ol>
			<li><a href="scp-096.xhtml">SCP-096 — <small class="toc-author">Dr Dan</small> <small>(Rating: +4192)</small></a></li>
			<li><a href="taboo.xhtml">REDACTED PER PROTOCOL 4000-ESHU — <small class="toc-author">Author</small> <small>(Rating: +1)</small></a></li>
		</ol></nav></body></html>`,
		"tale.xhtml":    `<html><body><p>` + strings.Repeat("A tale. ", 700) + `</p><p>Item #: SCP-173</p><p>Not the sculpture's article.</p></body></html>`,
		"scp-096.xhtml": `<html><body><p>Item #: SCP-096</p><p>Object Class: Euclid</p><p>Description: The complete Shy Guy article.</p></body></html>`,
		"taboo.xhtml":   `<html><body><p>Item #: Restricted per protocol 4000-Eshu</p><p>Object Class: Keter</p><p>The complete Taboo article has a redacted Item heading.</p></body></html>`,
	})
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 2 {
		t.Fatalf("got %d entries; a quoted file became an article: %+v", len(idx.Entries), idx.Entries)
	}
	byDes := map[string]Entry{}
	for _, entry := range idx.Entries {
		byDes[entry.Designation] = entry
	}
	shy := byDes["SCP-096"]
	if shy.Href != "scp-096.xhtml" || shy.Title != "" || shy.Class != "Euclid" || !strings.Contains(shy.Excerpt, "complete Shy Guy") {
		t.Fatalf("SCP-096 metadata/article = %+v", shy)
	}
	taboo := byDes["SCP-4000"]
	if taboo.Href != "taboo.xhtml" || taboo.Title != "Taboo" || taboo.Class != "Keter" {
		t.Fatalf("SCP-4000 filename/metatitle recovery = %+v", taboo)
	}
	text, err := ReadText(path, taboo.Href)
	if err != nil || !strings.Contains(text, "complete Taboo article") {
		t.Fatalf("SCP-4000 full text = %q, err %v", text, err)
	}
}

func TestRenumberedArticleKeepsItsNumericWikiSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "renumbered.epub")
	writeTestEPUB(t, path, map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf": `<package><manifest>
			<item id="nav" href="nav.xhtml" properties="nav"/><item id="article" href="scp-2769.xhtml"/>
		</manifest><spine><itemref idref="article"/></spine></package>`,
		"nav.xhtml": `<html xmlns:epub="http://www.idpf.org/2007/epub"><body><nav epub:type="toc"><ol>
			<li><a href="scp-2769.xhtml">SCP-61231: An Honest Buck</a></li>
		</ol></nav></body></html>`,
		"scp-2769.xhtml": `<html><body><p>Item #: SCP-61231</p><p>Object Class: Euclid</p><p>Description: The complete article at the wiki's SCP-2769 address.</p></body></html>`,
	})
	idx, err := Build(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 1 {
		t.Fatalf("got %d entries: %+v", len(idx.Entries), idx.Entries)
	}
	entry := idx.Entries[0]
	if entry.Designation != "SCP-2769" || entry.Title != "An Honest Buck" || entry.Class != "Euclid" {
		t.Fatalf("renumbered article lost its numeric slot or metadata: %+v", entry)
	}
	text, err := ReadText(path, entry.Href)
	if err != nil || !strings.Contains(text, "complete article") {
		t.Fatalf("renumbered article full text = %q, err %v", text, err)
	}
}

func TestOpenCachedEvictsAndClosesOldestReader(t *testing.T) {
	resetArchiveCache(t)
	dir := t.TempDir()
	paths := []string{
		filepath.Join(dir, "one.epub"),
		filepath.Join(dir, "two.epub"),
		filepath.Join(dir, "three.epub"),
	}
	for i, path := range paths {
		writeTestEPUB(t, path, map[string]string{"chapter.xhtml": strings.Repeat(string(rune('a'+i)), 32)})
	}
	one, err := openCached(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	two, err := openCached(paths[1])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := openCached(paths[0]); err != nil { // Make two the oldest entry.
		t.Fatal(err)
	}
	if _, err := openCached(paths[2]); err != nil {
		t.Fatal(err)
	}

	cacheMu.Lock()
	count := len(cache)
	_, onePresent := cache[paths[0]]
	_, twoPresent := cache[paths[1]]
	cacheMu.Unlock()
	if count != maxCachedArchives || !onePresent || twoPresent {
		t.Fatalf("cache count=%d one=%v two=%v", count, onePresent, twoPresent)
	}
	if body := readAll(one, "chapter.xhtml"); body == "" {
		t.Fatal("retained reader was closed")
	}
	rc, err := two["chapter.xhtml"].Open()
	if err == nil {
		rc.Close()
		t.Fatal("evicted ZIP reader is still open")
	}
}

func TestBareSCPContentsLabels(t *testing.T) {
	kind, des, title, _, ok := classifyLabel("SCP-173")
	if !ok || kind != "scp" || des != "SCP-173" || title != "" {
		t.Fatalf("bare label: %q %q %q %v", kind, des, title, ok)
	}
	if _, _, _, _, ok := classifyLabel("SCP-001"); ok {
		t.Fatal("the contested SCP-001 slot became an ordinary article")
	}
}

func TestCanonicalSCPDesignationsKeepLeadingZeroes(t *testing.T) {
	for input, want := range map[string]string{
		"SCP-2: The Living Room":    "SCP-002",
		"SCP-002: The Living Room":  "SCP-002",
		"SCP-096: The Shy Guy":      "SCP-096",
		"SCP-96: The Shy Guy":       "SCP-096",
		"SCP-1000: Bigfoot":         "SCP-1000",
		"SCP-00049-J: A Joke Entry": "SCP-049-J",
	} {
		kind, got, _, _, ok := classifyLabel(input)
		if !ok || kind != "scp" || got != want {
			t.Errorf("classifyLabel(%q) = kind %q designation %q ok %v; want %q", input, kind, got, ok, want)
		}
	}
	des, _, ok := itemIdentity("Item #: SCP-096 Object Class: Euclid")
	if !ok || des != "SCP-096" {
		t.Fatalf("itemIdentity designation = %q, ok %v; want SCP-096", des, ok)
	}
	mentions := Mentioned("SCP-002 contains SCP-096; SCP-96 is the same designation.")
	if !reflect.DeepEqual(mentions, []string{"SCP-002", "SCP-096"}) {
		t.Fatalf("Mentioned() = %#v", mentions)
	}
}

func writeTestEPUB(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func resetArchiveCache(t *testing.T) {
	t.Helper()
	reset := func() {
		cacheMu.Lock()
		defer cacheMu.Unlock()
		for _, archived := range cache {
			_ = archived.reader.Close()
		}
		cache = map[string]*cachedArchive{}
		cacheLRU = nil
	}
	reset()
	t.Cleanup(reset)
}
