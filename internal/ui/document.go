package ui

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	xdraw "golang.org/x/image/draw"
)

// Case file. The layout follows the printed Foundation file:
// seal, designation, title, report line, class stamp on the left;
// procedures and description on the right. Ink only.

var (
	docOnce sync.Once
	docBody map[string]struct {
		C string `json:"c"`
		D string `json:"d"`
	}
)

func documents() map[string]struct {
	C string `json:"c"`
	D string `json:"d"`
} {
	docOnce.Do(func() {
		zr, err := gzip.NewReader(bytes.NewReader(bundle.Documents))
		if err != nil {
			return
		}
		defer zr.Close()
		_ = json.NewDecoder(zr).Decode(&docBody)
	})
	return docBody
}

func (u *UI) caseFile(e *model.Entity) {
	ink := color.NRGBA{16, 16, 16, 255}
	paper := color.NRGBA{244, 239, 228, 255}
	u.C.Rect(0, 0, render.W, render.H, paper)

	left := 24.0
	colW := 400.0
	y := 20.0
	if !u.C.Mark("seal", left+152, y, 88) {
		u.C.Icon("seal", left+152, y, 88, ink, paper)
	}
	y = 118
	u.C.Label("display", 40, u.C.Fit("display", 40, e.Designation, colW), left, y, ink)
	y += 48
	title := displayTitle(e)
	y = u.C.Paragraph("sans", 18, 22, title, left, y, colW, ink, 3)
	// The sheet's own text decides what the file may claim about its source.
	// A chapter the book actually supplied is EPUB source; anything else is a
	// local record, including a mapped chapter whose book is gone.
	body, fromEPUB := u.articleBody(e)
	u.C.Label("sansSemi", 14, sourceLabel(u.A.DB, e.ID, fromEPUB), left, y+4, ink)
	y += 30
	if e.Type == "proposal" {
		if author := proposalAuthorLabel(e); author != "" {
			u.C.Label("sans", 16, author, left, y, ink)
			y += 24
		}
	}
	u.classStamp(classWord(e.Class), left+70, y, 220)
	y += 230
	y = u.sideBtn(left, y, colW, "scp:prev", "PREVIOUS SCP")
	y = u.sideBtn(left, y, colW, "scp:next", "NEXT SCP")
	if hasPhoto(e.Designation) {
		y = u.sideBtn(left, y, colW, "photo:"+e.Designation, "PHOTOGRAPH")
	}
	u.referenceLinks(e, left, y, colW, ink)

	u.C.Rect(448, 16, 2, render.H-16-bottomH-8, ink)
	u.fileBody(e, 472, 28, ink, body)

	u.bottom([]Btn{
		{"nav:back", "BACK"},
		{"page:prev", "PREV"},
		{"page:next", "NEXT"},
		{"tab:1", "LINKS"},
	})
}

// articleBody is the text this case file will actually show, and where it
// came from. A book's chapter wins whenever the chapter can be read back;
// the bundled extract is the fallback and never borrows the book's credit.
func (u *UI) articleBody(e *model.Entity) (body string, fromEPUB bool) {
	if u.A != nil && u.A.DB != nil {
		if raw := u.A.DB.EPUBText(e.ID); raw != "" {
			return raw, true
		}
	}
	if e.Type != "proposal" {
		return articleText(e.Designation), false
	}
	return "", false
}

// sourceLabel names the provenance of the text on screen, and nothing else.
func sourceLabel(db *model.Archive, id string, fromEPUB bool) string {
	if fromEPUB {
		return "EPUB SOURCE  ·  ARTICLE + LOGS"
	}
	if db != nil && db.HasEPUB(id) {
		// Indexed from a book that is no longer where the index says it is.
		return "LOCAL RECORD  ·  BOOK NOT ON DEVICE"
	}
	return "LOCAL RECORD  ·  NOT IN THIS EPUB"
}

// endMark closes the sheet after its last line. The insignia is the published
// mark for a record that is no longer what it was, used here as the terminal's
// own end-of-file mark: the reader has reached the bottom of the file.
func (u *UI) endMark(x, y, w float64, ink color.NRGBA) {
	const s = 88.0
	if u.C.Mark("class:decommissioned", x+(w-s)/2, y, s) {
		return
	}
	u.C.Rect(x+(w-96)/2, y+40, 96, 4, ink)
}

func (u *UI) sideBtn(x, y, w float64, id, label string) float64 {
	return u.sidePress(x, y, w, 56, 22, id, label)
}

func (u *UI) sidePress(x, y, w, h, size float64, id, label string) float64 {
	ink := color.NRGBA{16, 16, 16, 255}
	fg := color.NRGBA{244, 239, 228, 255}
	u.C.Rect(x, y, w, h, ink)
	u.C.Label("sansSemi", size, u.C.Fit("sansSemi", size, label, w-28), x+14, y+(h-size)/2-1, fg)
	u.C.Hit(int(x), int(y), int(w), int(h), id)
	return y + h + 8
}

// referenceLinks lists this file's real outgoing references. Each one opens
// the other record. Field codes are not part of this column.
func (u *UI) referenceLinks(e *model.Entity, x, y, w float64, ink color.NRGBA) {
	refs := outgoingReferences(u.A.DB, e.ID)
	if len(refs) == 0 || y > 1440 {
		return
	}
	u.C.Tracked("sansSemi", 15, "REFERENCES", x, y+2, 1.5, ink)
	y += 26
	const limit = 1472.0
	const h = 46.0
	const step = h + 8
	slots := int((limit - y + 8) / step)
	if slots < 1 {
		return
	}
	shown := len(refs)
	if shown > slots {
		shown = slots - 1 // Keep a reachable MORE LINKS control.
	}
	for _, other := range refs[:shown] {
		y = u.sidePress(x, y, w, h, 18, "open:"+other.ID, refNavLabel(other))
	}
	if shown < len(refs) {
		u.sidePress(x, y, w, h, 18, "tab:1", "MORE LINKS")
	}
}

func outgoingReferences(db *model.Archive, id string) []*model.Entity {
	if db == nil || id == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []*model.Entity
	for _, ed := range db.Out(id) {
		if ed.Type != "references" || ed.To == "" || ed.To == id || seen[ed.To] {
			continue
		}
		other := db.Get(ed.To)
		if other == nil {
			continue
		}
		seen[ed.To] = true
		out = append(out, other)
	}
	return out
}

func refNavLabel(e *model.Entity) string {
	des := strings.TrimSpace(e.Designation)
	title := strings.TrimSpace(e.Title)
	generic := des == "" || strings.EqualFold(des, title) ||
		strings.EqualFold(des, "TALE") || strings.EqualFold(des, "DOC") ||
		strings.EqualFold(des, "HUB") || strings.EqualFold(des, "LITERATURE")
	if generic {
		if title != "" {
			return strings.ToUpper(title)
		}
		return strings.ToUpper(e.ID)
	}
	if title != "" && !strings.EqualFold(title, des) {
		return strings.ToUpper(des + "  " + title)
	}
	return strings.ToUpper(des)
}

func displayTitle(e *model.Entity) string {
	if isRedactionTitle(e) {
		return "[DESIGNATION WITHHELD]"
	}
	t := strings.TrimSpace(e.Title)
	if t == "" || strings.EqualFold(t, e.Designation) {
		return "UNTITLED"
	}
	return strings.ToUpper(t)
}

// classLead draws the class mark fitted to the row. The word used to sit
// under a shrunken glyph and the two collided.
func (u *UI) classLead(word string, x, y, w, h float64, ink color.Color) {
	word = strings.ToUpper(strings.TrimSpace(word))
	key := classKey(word)
	s := h - 16
	if s > w-8 {
		s = w - 8
	}
	if s < 28 {
		s = 28
	}
	if !u.C.Mark(key, x+(w-s)/2, y+(h-s)/2, s) {
		size := 16.0
		if u.C.TextWidth("display", size, word) > w-4 {
			size = 12
		}
		tw := u.C.TextWidth("display", size, word)
		u.C.Label("display", size, word, x+(w-tw)/2, y+h/2-10, ink)
	}
}

func classWord(class string) string {
	class = strings.TrimSpace(class)
	if class == "" || strings.EqualFold(class, "Unclassified") {
		return "UNCLASSIFIED"
	}
	if i := strings.Index(class, "/"); i > 0 {
		class = strings.TrimSpace(class[:i])
	}
	return strings.ToUpper(class)
}

func classKey(class string) string {
	c := strings.ToLower(strings.TrimSpace(class))
	order := []struct{ needle, key string }{
		{"apollyon", "class:apollyon"},
		{"archon", "class:archon"},
		{"thaumiel", "class:thaumiel"},
		{"keter", "class:keter"},
		{"euclid", "class:euclid"},
		{"safe", "class:safe"},
		{"neutral", "class:neutralized"},
		{"explained", "class:explained"},
		{"decommission", "class:decommissioned"},
		{"pending", "class:pending"},
		{"maksur", "class:maksur"},
		{"esoteric", "class:esoteric"},
		{"uncontained", "class:uncontained"},
		{"unclassified", "class:uncontained"},
	}
	for _, o := range order {
		if strings.Contains(c, o.needle) {
			return o.key
		}
	}
	return ""
}

func (u *UI) classStamp(word string, x, y, s float64) {
	ink := color.NRGBA{16, 16, 16, 255}
	low := strings.ToLower(strings.TrimSpace(word))
	if low == "" {
		low = "unclassified"
	}
	key := classKey(low)
	if key == "" && u.C.Mark("stamp:"+low, x, y, s) {
		return
	}
	glyph := s * 0.62
	u.C.Mark(key, x+(s-glyph)/2, y, glyph)
	size := 34.0
	if u.C.TextWidth("display", size, word) > s-8 {
		size = 26
	}
	tw := u.C.TextWidth("display", size, word)
	u.C.Label("display", size, word, x+(s-tw)/2, y+glyph+8, ink)
}

func proposalAuthorLabel(e *model.Entity) string {
	if e == nil {
		return ""
	}
	if e.Author != "" {
		return e.Author
	}
	for _, f := range e.Fields {
		if strings.EqualFold(f.Label, "Proposal author") || strings.EqualFold(f.Label, "Author") {
			return f.Value
		}
	}
	return ""
}

type fileLine struct {
	header bool
	photo  bool
	end    bool
	text   string
	h      float64
}

type pageKey struct {
	id string
	w  int
	a  int
}

var (
	pageMu        sync.Mutex
	pageCache     = map[pageKey][][]fileLine{}
	pageOrder     []pageKey
	articleBuilds int
)

// ArticleBuilds counts how many times a case file was wrapped.
// A page turn of a file that is already wrapped must not increase it.
func ArticleBuilds() int {
	pageMu.Lock()
	defer pageMu.Unlock()
	return articleBuilds
}

// InvalidateArticleCache lets a newly merged EPUB replace excerpt-only pages.
func InvalidateArticleCache() {
	pageMu.Lock()
	pageCache = map[pageKey][][]fileLine{}
	pageOrder = nil
	pageMu.Unlock()
}

func articleCached(id string) bool {
	pageMu.Lock()
	defer pageMu.Unlock()
	for k := range pageCache {
		if k.id == id {
			return true
		}
	}
	return false
}

func (u *UI) fileBody(e *model.Entity, x, y0 float64, ink color.NRGBA, body string) {
	width := render.W - x - 28
	avail := u.y1() - y0 - 8
	pages := u.articlePages(e, width, avail, body)
	if len(pages) == 0 {
		return
	}
	if u.A.View.Page >= len(pages) {
		u.A.View.Page = len(pages) - 1
	}
	if u.A.View.Page < 0 {
		u.A.View.Page = 0
	}
	u.C.Label("sansBold", 22, fmt.Sprintf("PAGE  %d / %d", u.A.View.Page+1, len(pages)), 24, 1488, ink)
	y := y0
	for _, ln := range pages[u.A.View.Page] {
		switch {
		case ln.photo:
			u.photoBlock(e, x, y, width, ln.h-16, ink)
		case ln.end:
			u.endMark(x, y, width, ink)
		case ln.header:
			u.C.Triangle(x, y+8, 16, ink)
			u.C.Label("display", 26, ln.text, x+24, y+4, ink)
		case ln.text != "":
			face := "serif"
			if strings.HasPrefix(ln.text, "SCP Wiki contributors") {
				face = "sans"
			}
			u.C.Label(face, 26, ln.text, x, y, ink)
		}
		y += ln.h
	}
}

func (u *UI) articlePages(e *model.Entity, width, avail float64, body string) [][]fileLine {
	key := pageKey{e.ID, int(width * 10), int(avail * 10)}
	pageMu.Lock()
	if p, ok := pageCache[key]; ok {
		pageMu.Unlock()
		return p
	}
	pageMu.Unlock()
	pages := paginate(u.buildFileLines(e, width, body), avail)
	pageMu.Lock()
	defer pageMu.Unlock()
	if p, ok := pageCache[key]; ok {
		return p
	}
	pageCache[key] = pages
	pageOrder = append(pageOrder, key)
	articleBuilds++
	if len(pageOrder) > 6 {
		delete(pageCache, pageOrder[0])
		pageOrder = pageOrder[1:]
	}
	return pages
}

func paginate(lines []fileLine, avail float64) [][]fileLine {
	var pages [][]fileLine
	var cur []fileLine
	used := 0.0
	for _, ln := range lines {
		if used+ln.h > avail && len(cur) > 0 {
			pages = append(pages, cur)
			cur = nil
			used = 0
		}
		cur = append(cur, ln)
		used += ln.h
	}
	if len(cur) > 0 {
		pages = append(pages, cur)
	}
	return pages
}

func (u *UI) buildFileLines(e *model.Entity, width float64, body string) []fileLine {
	var lines []fileLine
	pushText := func(header bool, text string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		if header {
			lines = append(lines, fileLine{header: true, text: text, h: 46})
			return
		}
		for _, ln := range u.C.Wrap("serif", 26, text, width) {
			lines = append(lines, fileLine{text: ln, h: 34})
		}
		lines = append(lines, fileLine{text: "", h: 12})
	}
	if hasPhoto(e.Designation) {
		lines = append(lines, fileLine{photo: true, h: 340})
	}
	raw := body
	if raw == "" {
		cText, dText := sectionText(e)
		pushText(true, "SPECIAL CONTAINMENT PROCEDURES")
		pushText(false, cText)
		pushText(true, "DESCRIPTION")
		pushText(false, dText)
	} else {
		// Keep the source's order. In particular, an EPUB's nested interview,
		// incident and exploration logs must remain where the book placed them;
		// sorting sections or moving the preface changes the article.
		for _, line := range strings.Split(raw, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if strings.HasPrefix(line, "# ") {
				pushText(true, strings.TrimPrefix(line, "# "))
				continue
			}
			pushText(false, line)
		}
	}
	lines = append(lines, fileLine{text: "SCP Wiki contributors  ·  CC BY-SA 3.0", h: 28})
	lines = append(lines, fileLine{end: true, h: 128})
	return lines
}

func sectionText(e *model.Entity) (containment, description string) {
	if d, ok := documents()[e.ID]; ok {
		containment, description = strings.TrimSpace(d.C), strings.TrimSpace(d.D)
	}
	if containment == "" {
		containment = fieldValue(e, "Containment excerpt")
	}
	if description == "" {
		description = fieldValue(e, "Description excerpt")
	}
	if containment == "" {
		containment = "This section was not in the local extract of the file."
	}
	if description == "" {
		description = "This section was not in the local extract of the file."
	}
	return containment, description
}

var (
	artOnce  sync.Once
	artFiles map[string]*zip.File
)

func (u *UI) photoBlock(e *model.Entity, x, y, w, h float64, ink color.Color) {
	paper := color.NRGBA{244, 239, 228, 255}
	im := photoImage(e.Designation)
	u.C.Rect(x, y, w, h, paper)
	u.C.Stroke(x, y, w, h, 3, ink)
	if im == nil {
		u.C.Label("sans", 22, "NO PHOTOGRAPH IN THE LOCAL SET", x+16, y+h/2-10, ink)
		return
	}
	u.C.FitImage(im, x+8, y+8, w-16, h-16)
	u.C.Hit(int(x), int(y), int(w), int(h), "photo:"+e.Designation)
}

var (
	imgOnce    sync.Once
	imgReaders []*zip.ReadCloser
	imgFiles   map[string]*zip.File
	imgCache   []struct {
		des string
		im  image.Image
	}
	imgCacheMu sync.Mutex
)

func imageDirs() []string {
	dirs := []string{
		"/mnt/us/extensions/foundation_terminal/bin",
		"/mnt/us/extensions/foundation_terminal",
	}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe), filepath.Join(filepath.Dir(exe), "bin"))
	}
	dirs = append(dirs,
		"kindle/extensions/foundation_terminal/bin",
		"internal/bundle",
		".",
	)
	return dirs
}

func loadImages() {
	imgOnce.Do(func() {
		var paths []string
		for _, dir := range imageDirs() {
			ms, _ := filepath.Glob(filepath.Join(dir, "images-*.zip"))
			if len(ms) == 0 {
				continue
			}
			paths = ms
			break
		}
		sort.Slice(paths, func(i, j int) bool {
			bi := strings.Contains(filepath.Base(paths[i]), "images-")
			bj := strings.Contains(filepath.Base(paths[j]), "images-")
			if bi != bj {
				return !bi
			}
			return paths[i] < paths[j]
		})
		imgFiles = map[string]*zip.File{}
		for _, p := range paths {
			r, err := zip.OpenReader(p)
			if err != nil {
				continue
			}
			imgReaders = append(imgReaders, r)
			for _, f := range r.File {
				name := filepath.Base(f.Name)
				if strings.HasSuffix(strings.ToLower(name), ".jpg") {
					imgFiles[name] = f
				}
			}
		}
	})
}

func photoFile(designation string) *zip.File {
	loadImages()
	if imgFiles == nil || designation == "" {
		return nil
	}
	for _, name := range []string{
		designation + ".jpg",
		strings.ToUpper(designation) + ".jpg",
		strings.ToLower(designation) + ".jpg",
	} {
		if f := imgFiles[name]; f != nil {
			return f
		}
	}
	return nil
}

func hasPhoto(designation string) bool {
	return photoFile(designation) != nil
}

func photoCount() int {
	loadImages()
	return len(imgFiles)
}

func photoReady(des string) bool {
	imgCacheMu.Lock()
	defer imgCacheMu.Unlock()
	for _, c := range imgCache {
		if strings.EqualFold(c.des, des) {
			return true
		}
	}
	return false
}

func photoImage(designation string) image.Image {
	imgCacheMu.Lock()
	for _, c := range imgCache {
		if c.des == designation {
			imgCacheMu.Unlock()
			return c.im
		}
	}
	imgCacheMu.Unlock()
	f := photoFile(designation)
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	im, err := jpeg.Decode(rc)
	rc.Close()
	if err != nil {
		return nil
	}
	im = fitDown(im, 720)
	imgCacheMu.Lock()
	imgCache = append([]struct {
		des string
		im  image.Image
	}{{designation, im}}, imgCache...)
	if len(imgCache) > 3 {
		imgCache = imgCache[:3]
	}
	imgCacheMu.Unlock()
	return im
}

func fitDown(im image.Image, max int) image.Image {
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return im
	}
	scale := float64(max) / float64(w)
	if h > w {
		scale = float64(max) / float64(h)
	}
	dw := int(float64(w) * scale)
	dh := int(float64(h) * scale)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, b, draw.Src, nil)
	return dst
}

var (
	artTextMu sync.Mutex
	artText   = map[string]string{}
	artOrder  []string
)

func articleText(designation string) string {
	artTextMu.Lock()
	if s, ok := artText[designation]; ok {
		artTextMu.Unlock()
		return s
	}
	artTextMu.Unlock()
	s := readArticle(designation)
	artTextMu.Lock()
	defer artTextMu.Unlock()
	if prev, ok := artText[designation]; ok {
		return prev
	}
	artText[designation] = s
	artOrder = append(artOrder, designation)
	if len(artOrder) > 8 {
		delete(artText, artOrder[0])
		artOrder = artOrder[1:]
	}
	return s
}

func readArticle(designation string) string {
	artOnce.Do(func() {
		r, err := zip.NewReader(bytes.NewReader(bundle.Articles), int64(len(bundle.Articles)))
		if err != nil {
			return
		}
		artFiles = make(map[string]*zip.File, len(r.File))
		for _, f := range r.File {
			artFiles[f.Name] = f
		}
	})
	if artFiles == nil {
		return ""
	}
	f := artFiles[designation+".txt"]
	if f == nil {
		return ""
	}
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return ""
	}
	return string(b)
}

func fieldValue(e *model.Entity, label string) string {
	for _, f := range e.Fields {
		if f.Label == label {
			return f.Value
		}
	}
	return ""
}
