package model

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"foundation-terminal/internal/bundle"
	"foundation-terminal/internal/epub"
)

type Field struct {
	Label      string `json:"label"`
	Value      string `json:"value"`
	Confidence string `json:"confidence"`
}

type Entity struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Designation string   `json:"designation"`
	Title       string   `json:"title"`
	Class       string   `json:"class"`
	Summary     string   `json:"summary"`
	Excerpt     string   `json:"excerpt"`
	Author      string   `json:"author"`
	Tags        []string `json:"tags"`
	URL         string   `json:"url"`
	Source      string   `json:"source"`
	Confidence  string   `json:"confidence"`
	Canon       string   `json:"canon"`
	Rating      int      `json:"rating"`
	Series      string   `json:"series"`
	Fields      []Field  `json:"fields"`
	Stub        bool     `json:"stub"`
}

type Edge struct {
	From       string `json:"from"`
	To         string `json:"to"`
	Type       string `json:"type"`
	Confidence string `json:"confidence"`
	Evidence   string `json:"evidence"`
}

type Meta struct {
	Name        string         `json:"name"`
	Retrieved   string         `json:"retrieved"`
	License     string         `json:"license"`
	Attribution string         `json:"attribution"`
	Sources     []string       `json:"sources"`
	Notes       []string       `json:"notes"`
	EntityCount int            `json:"entityCount"`
	EdgeCount   int            `json:"edgeCount"`
	EntityTypes map[string]int `json:"entityTypes"`
	EdgeTypes   map[string]int `json:"edgeTypes"`
}

type Archive struct {
	Meta      Meta
	byID      map[string]*Entity
	order     []string
	out       map[string][]Edge
	in        map[string][]Edge
	byType    map[string][]string
	hay       map[string]string
	hayOnce   sync.Once
	scpOrder  []string
	epubHits  map[string]epubHit
	epubBody  map[string]string
	epubOrder []string
	epubMu    sync.Mutex
}

type epubHit struct {
	Path  string
	Href  string
	Parts []string
}

type Hit struct {
	ID     string
	Score  int
	Reason string
}

func Load() (*Archive, error) {
	zr, err := gzip.NewReader(bytes.NewReader(bundle.Catalog))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var raw struct {
		Meta     Meta     `json:"meta"`
		Entities []Entity `json:"entities"`
		Edges    []Edge   `json:"edges"`
	}
	if err := json.NewDecoder(zr).Decode(&raw); err != nil {
		return nil, err
	}
	a := &Archive{
		Meta:   raw.Meta,
		byID:   make(map[string]*Entity, len(raw.Entities)),
		out:    make(map[string][]Edge),
		in:     make(map[string][]Edge),
		byType: make(map[string][]string),
		hay:    make(map[string]string, len(raw.Entities)),
	}
	for i := range raw.Entities {
		e := &raw.Entities[i]
		a.byID[e.ID] = e
		a.order = append(a.order, e.ID)
		a.byType[e.Type] = append(a.byType[e.Type], e.ID)
	}
	for _, ed := range raw.Edges {
		if _, ok := a.byID[ed.From]; !ok {
			continue
		}
		if _, ok := a.byID[ed.To]; !ok {
			continue
		}
		a.out[ed.From] = append(a.out[ed.From], ed)
		a.in[ed.To] = append(a.in[ed.To], ed)
	}
	for id := range a.out {
		sort.SliceStable(a.out[id], func(i, j int) bool { return lessEdge(a.out[id][i], a.out[id][j]) })
	}
	for id := range a.in {
		sort.SliceStable(a.in[id], func(i, j int) bool { return lessEdge(a.in[id][i], a.in[id][j]) })
	}
	for typ, ids := range a.byType {
		sort.SliceStable(ids, func(i, j int) bool {
			return a.less(a.byID[ids[i]], a.byID[ids[j]])
		})
		a.byType[typ] = ids
	}
	a.scpOrder = mergeProposals(a.byType["scp"], a.order, a.byID)
	return a, nil
}

// mergeProposals puts every SCP-001 proposal in the numeric list and leaves
// the single contested slot out of that list. Records the book does not
// know about stay where the local archive put them.
func mergeProposals(scpOrder, catalogOrder []string, byID map[string]*Entity) []string {
	var props []string
	for _, id := range catalogOrder {
		if e := byID[id]; e != nil && e.Type == "proposal" {
			props = append(props, id)
		}
	}
	var out []string
	inserted := false
	place := func() {
		if inserted {
			return
		}
		out = append(out, props...)
		inserted = true
	}
	for _, id := range scpOrder {
		e := byID[id]
		if contestedSlot(e) {
			place()
			continue
		}
		if !inserted && e != nil {
			n, _ := scpKey(e.Designation)
			if n > 1 {
				place()
			}
		}
		out = append(out, id)
	}
	place()
	return out
}

func contestedSlot(e *Entity) bool {
	if e == nil || e.Type != "scp" {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(e.Designation), "SCP-001") {
		return false
	}
	blob := strings.ToLower(e.Canon + " " + e.Summary)
	return strings.Contains(blob, "contested") || strings.Contains(blob, "multiple proposals")
}

func haystack(e *Entity) string {
	b := strings.Builder{}
	b.WriteString(strings.ToLower(e.Designation))
	b.WriteByte(' ')
	b.WriteString(strings.ToLower(e.Title))
	b.WriteByte(' ')
	b.WriteString(strings.ToLower(e.Author))
	b.WriteByte(' ')
	b.WriteString(strings.ToLower(e.Class))
	for _, t := range e.Tags {
		b.WriteByte(' ')
		b.WriteString(strings.ToLower(t))
	}
	s := strings.NewReplacer("-", " ", "—", " ", "–", " ", "_", " ").Replace(b.String())
	return s
}

func lessEdge(a, b Edge) bool {
	if edgeRank(a.Type) != edgeRank(b.Type) {
		return edgeRank(a.Type) < edgeRank(b.Type)
	}
	if confRank(a.Confidence) != confRank(b.Confidence) {
		return confRank(a.Confidence) > confRank(b.Confidence)
	}
	return a.To < b.To
}

func edgeRank(t string) int {
	switch t {
	case "contained-at":
		return 0
	case "formerly-contained-at":
		return 1
	case "references":
		return 2
	case "associated":
		return 3
	case "mentioned":
		return 4
	case "affiliated-with":
		return 5
	case "indexes":
		return 6
	case "occurred-at":
		return 7
	case "assigned-to":
		return 8
	case "member-of":
		return 9
	case "authored-by":
		return 10
	default:
		return 11
	}
}

func confRank(c string) int {
	switch c {
	case "documented":
		return 4
	case "extracted":
		return 3
	case "literature":
		return 3
	case "excerpt":
		return 2
	case "inferred":
		return 1
	default:
		return 0
	}
}

func (a *Archive) less(x, y *Entity) bool {
	if x.Type == "scp" && y.Type == "scp" {
		return lessSCP(x, y)
	}
	dx, dy := x.Designation+" "+x.Title, y.Designation+" "+y.Title
	return dx < dy
}

func lessSCP(x, y *Entity) bool {
	nx, sx := scpKey(x.Designation)
	ny, sy := scpKey(y.Designation)
	if (sx == "") != (sy == "") {
		return sx == ""
	}
	if x.Stub != y.Stub {
		return !x.Stub
	}
	if nx != ny {
		return nx < ny
	}
	return sx < sy
}

func scpKey(des string) (int, string) {
	s := strings.TrimSpace(des)
	s = strings.TrimPrefix(strings.ToUpper(s), "SCP-")
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n, _ := strconv.Atoi(s[:i])
	return n, s[i:]
}

func (a *Archive) Get(id string) *Entity { return a.byID[id] }

func (a *Archive) Out(id string) []Edge { return a.out[id] }
func (a *Archive) In(id string) []Edge  { return a.in[id] }

func (a *Archive) OfType(t string) []string { return a.byType[t] }

func (a *Archive) Count(t string) int {
	if t == "" {
		return len(a.byID)
	}
	return len(a.byType[t])
}

func (a *Archive) EdgeCount() int { return a.Meta.EdgeCount }

// Resolve accepts SCP-173, SCP-096, scp:SCP-173, 173, 96, or a raw id.
// Numeric lookup uses the canonical three-digit form, so 96 resolves to the
// existing SCP-096 record instead of creating an unrelated SCP-96 record.
func (a *Archive) Resolve(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	if _, ok := a.byID[q]; ok {
		return q
	}
	low := strings.ToLower(q)
	if _, ok := a.byID[low]; ok {
		return low
	}
	compact := strings.ToUpper(strings.ReplaceAll(q, " ", "-"))
	if !strings.HasPrefix(compact, "SCP-") && isDigits(compact) {
		compact = "SCP-" + compact
	}
	if strings.HasPrefix(compact, "SCP-") {
		for _, id := range scpResolveIDs(compact) {
			if _, ok := a.byID[id]; ok {
				return id
			}
		}
	}
	return ""
}

func scpResolveIDs(compact string) []string {
	body := strings.TrimPrefix(compact, "SCP-")
	i := 0
	for i < len(body) && body[i] >= '0' && body[i] <= '9' {
		i++
	}
	if i == 0 {
		return []string{"scp:" + compact}
	}
	n, err := strconv.Atoi(body[:i])
	if err != nil {
		return []string{"scp:" + compact}
	}
	number := strconv.Itoa(n)
	for len(number) < 3 {
		number = "0" + number
	}
	canonical := "SCP-" + number + body[i:]
	ids := []string{"scp:" + canonical}
	if compact != canonical {
		// Retain compatibility with any legacy unpadded local record.
		ids = append(ids, "scp:"+compact)
	}
	return ids
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// StepSCP moves along the numeric archive. The ends stay put.
func (a *Archive) StepSCP(id string, delta int) string {
	if a == nil || delta == 0 || len(a.scpOrder) == 0 {
		return id
	}
	idx := -1
	for i, s := range a.scpOrder {
		if s == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ""
	}
	j := idx + delta
	if j < 0 {
		j = 0
	}
	if j >= len(a.scpOrder) {
		j = len(a.scpOrder) - 1
	}
	return a.scpOrder[j]
}

func (a *Archive) SCPs(class, series string) []string {
	src := a.scpOrder
	out := make([]string, 0, 256)
	for _, id := range src {
		e := a.byID[id]
		if e.Stub {
			continue
		}
		if class != "" && !classMatch(e.Class, class) {
			continue
		}
		if series != "" && !strings.EqualFold(e.Series, series) {
			continue
		}
		out = append(out, id)
	}
	return out
}

func classMatch(have, want string) bool {
	if want == "Esoteric" {
		return strings.Contains(have, "Esoteric")
	}
	if want == "Unclassified" {
		return have == "" || have == "Unclassified"
	}
	return strings.Contains(have, want)
}

func (a *Archive) ensureHay() {
	a.hayOnce.Do(func() {
		if a.hay == nil {
			a.hay = make(map[string]string, len(a.byID))
		}
		for id, e := range a.byID {
			a.hay[id] = haystack(e)
		}
	})
}

// SearchReady reports that the haystack has already been built.
// The first search is the slow one; a later query is not.
func (a *Archive) SearchReady() bool {
	return a != nil && len(a.hay) > 0
}

func (a *Archive) Search(q string, limit int) []Hit {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	a.ensureHay()
	norm := strings.ToLower(strings.NewReplacer("-", " ", "—", " ", "_", " ").Replace(q))
	tokens := strings.Fields(norm)
	if len(tokens) == 0 {
		return nil
	}
	var hits []Hit
	for id, hay := range a.hay {
		if !containsAll(hay, tokens) {
			continue
		}
		e := a.byID[id]
		hits = append(hits, Hit{ID: id, Score: score(e, tokens, norm), Reason: "record"})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		ri, rj := typeRank(a.byID[hits[i].ID].Type), typeRank(a.byID[hits[j].ID].Type)
		if ri != rj {
			return ri < rj
		}
		// Map iteration is random. Without this final key, equally ranked hits
		// jump between pages each time the archive is opened.
		return hits[i].ID < hits[j].ID
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func containsAll(hay string, tokens []string) bool {
	for _, t := range tokens {
		if !strings.Contains(hay, t) {
			return false
		}
	}
	return true
}

func score(e *Entity, tokens []string, norm string) int {
	des := strings.ToLower(strings.ReplaceAll(e.Designation, "-", " "))
	title := strings.ToLower(strings.ReplaceAll(e.Title, "-", " "))
	s := 0
	if des == norm || strings.ReplaceAll(des, " ", "") == strings.ReplaceAll(norm, " ", "") {
		s += 1000
	}
	joined := strings.Join(tokens, " ")
	if strings.HasPrefix(des, joined) {
		s += 400
	}
	if title == norm {
		s += 800
	} else if strings.Contains(title, joined) {
		s += 500
	}
	if strings.Contains(des, joined) {
		s += 350
	}
	s += 40 * len(tokens)
	switch e.Type {
	case "scp":
		s += 80
	case "mtf", "site", "org":
		s += 60
	case "person", "proposal", "incident":
		s += 40
	case "author":
		s -= 80
	case "document":
		if e.Stub {
			s -= 120
		} else {
			s -= 20
		}
	}
	if e.Stub {
		s -= 30
	}
	return s
}

func typeRank(t string) int {
	switch t {
	case "scp":
		return 0
	case "proposal":
		return 1
	case "mtf":
		return 2
	case "site":
		return 3
	case "org":
		return 4
	case "person":
		return 5
	case "department":
		return 6
	case "incident":
		return 7
	case "tale":
		return 8
	case "hub":
		return 9
	case "goi-article":
		return 10
	case "document":
		return 11
	case "author":
		return 12
	default:
		return 13
	}
}

// RelLabel returns the outward and inward names of a relationship.
func RelLabel(t string) (out, in string) {
	switch t {
	case "references":
		return "REFERENCES", "REFERENCED BY"
	case "mentioned":
		return "MENTIONS", "MENTIONED BY"
	case "contained-at":
		return "CONTAINED AT", "CONTAINS"
	case "formerly-contained-at":
		return "FORMERLY AT", "FORMERLY HELD"
	case "associated":
		return "ASSOCIATED", "ASSOCIATED WITH"
	case "authored-by":
		return "PAGE CREATOR", "PAGES CREATED"
	case "indexes":
		return "INDEXES", "INDEXED IN"
	case "affiliated-with":
		return "AFFILIATED", "AFFILIATED RECORDS"
	case "occurred-at":
		return "OCCURRED AT", "INCIDENTS"
	case "member-of":
		return "DEPARTMENT", "PERSONNEL"
	case "assigned-to":
		return "ASSIGNED SITE", "ASSIGNED PERSONNEL"
	default:
		return strings.ToUpper(t), strings.ToUpper(t)
	}
}

func ConfShort(c string) string {
	switch c {
	case "documented":
		return "DOC"
	case "extracted":
		return "EXT"
	case "inferred":
		return "INF"
	case "fictional-interface":
		return "FIC"
	case "literature":
		return "LIT"
	case "excerpt":
		return "EXC"
	case "orientation":
		return "ORI"
	case "unknown":
		return "UNK"
	default:
		if c == "" {
			return ""
		}
		return strings.ToUpper(c)
	}
}

// ApplyEPUB prefers the book's own title and complete chapter for every
// article the index contains. Book-only SCPs and SCP-001 proposals become
// records too; a catalog stub becomes visible when the EPUB supplies its file.
// Nested logs stay in Entry.Parts order. The EPUB is never modified or fetched.
func (a *Archive) ApplyEPUB(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var idx epub.Index
	if err := json.Unmarshal(b, &idx); err != nil {
		return 0, err
	}
	if a.epubHits == nil {
		a.epubHits = map[string]epubHit{}
	}
	n := 0
	orderChanged := false
	for _, en := range idx.Entries {
		id := ""
		if en.Kind == "proposal" || (strings.EqualFold(en.Designation, "SCP-001") && en.Title != "" && en.Kind != "scp") {
			id = a.matchProposal(en.Title, en.Author)
		}
		if id == "" && en.Kind != "proposal" && !strings.EqualFold(en.Designation, "SCP-001") {
			id = a.Resolve(en.Designation)
		}
		if id == "" && en.Kind == "proposal" {
			id = a.addEPUBProposal(en, idx.Path)
			orderChanged = true
		}
		if id == "" && en.Kind == "scp" {
			id = a.addEPUBSCP(en, idx.Path)
			orderChanged = orderChanged || id != ""
		}
		if id == "" {
			continue
		}
		e := a.Get(id)
		if e == nil {
			continue
		}
		_, sourceExists := a.epubHits[id]
		if !sourceExists {
			// Metadata and article text come from the same preferred book. A
			// later volume can fill a gap, but cannot pair the Complete
			// Collection's article with another EPUB's title or excerpt.
			if strings.TrimSpace(en.Title) != "" && !strings.EqualFold(en.Title, e.Designation) {
				e.Title = en.Title
			}
			if en.Class != "" {
				e.Class = en.Class
			}
			if en.Excerpt != "" {
				e.Excerpt = en.Excerpt
			}
		}
		if en.Href != "" && idx.Path != "" {
			if !sourceExists {
				// LocateAll puts the largest book first. Later list volumes fill
				// gaps without replacing the primary book's chapter.
				a.epubHits[id] = epubHit{Path: idx.Path, Href: en.Href, Parts: en.Parts}
				delete(a.epubBody, id)
			}
			// A designation-only catalog row is no longer a stub once its full
			// EPUB chapter is available. Keep records absent from this book intact.
			e.Stub = false
		}
		if !hasField(e, "EPUB location") {
			e.Fields = append(e.Fields, Field{
				Label: "EPUB location", Value: en.Href + "  in  " + idx.Path, Confidence: "extracted",
			})
		}
		if len(a.hay) > 0 {
			a.hay[id] = haystack(e)
		}
		n++
	}
	if orderChanged {
		sort.SliceStable(a.byType["scp"], func(i, j int) bool {
			return a.less(a.byID[a.byType["scp"][i]], a.byID[a.byType["scp"][j]])
		})
		sort.SliceStable(a.byType["proposal"], func(i, j int) bool {
			return a.less(a.byID[a.byType["proposal"][i]], a.byID[a.byType["proposal"][j]])
		})
		a.scpOrder = mergeProposals(a.byType["scp"], a.order, a.byID)
		a.Meta.EntityCount = len(a.byID)
	}
	return n, nil
}

// addEPUBSCP creates a designation-only record for a real chapter that the
// bundled catalog does not contain. Its text is still read from the EPUB on
// demand; no summary or replacement article is synthesized.
func (a *Archive) addEPUBSCP(en epub.Entry, source string) string {
	des := strings.ToUpper(strings.TrimSpace(en.Designation))
	if strings.HasPrefix(des, "SCP-") {
		if ids := scpResolveIDs(des); len(ids) > 0 {
			des = strings.TrimPrefix(ids[0], "scp:")
		}
	}
	// SCP-001 is represented by its separately named proposals. Some book
	// spines normalize the contested slot to SCP-1; do not invent another file.
	if des == "" || des == "SCP-001" || des == "SCP-1" || en.Href == "" {
		return ""
	}
	id := "scp:" + des
	if a.byID[id] != nil {
		return id
	}
	a.byID[id] = &Entity{
		ID: id, Type: "scp", Designation: des, Title: en.Title, Class: en.Class,
		Excerpt: en.Excerpt, Source: source, Confidence: "extracted",
	}
	a.order = append(a.order, id)
	a.byType["scp"] = append(a.byType["scp"], id)
	if len(a.hay) > 0 {
		a.hay[id] = haystack(a.byID[id])
	}
	return id
}

// addEPUBProposal keeps proposals that predate or are absent from the bundled
// catalog.
func (a *Archive) addEPUBProposal(en epub.Entry, source string) string {
	sum := sha256.Sum256([]byte(foldKey(en.Author) + "\n" + foldKey(en.Title)))
	key := foldKey(en.Author)
	if key == "" {
		key = "proposal"
	}
	id := "proposal:epub-" + key + "-" + hex.EncodeToString(sum[:4])
	if a.byID[id] != nil {
		return id
	}
	a.byID[id] = &Entity{
		ID: id, Type: "proposal", Designation: "SCP-001", Title: en.Title,
		Author: en.Author, Excerpt: en.Excerpt, Source: source,
		Series: "001", Confidence: "extracted",
	}
	a.order = append(a.order, id)
	a.byType["proposal"] = append(a.byType["proposal"], id)
	if len(a.hay) > 0 {
		a.hay[id] = haystack(a.byID[id])
	}
	return id
}

// HasEPUB reports that this record has a complete source chapter mapped to a
// local EPUB. The chapter itself is decoded only when the reader opens it.
func (a *Archive) HasEPUB(id string) bool {
	if a == nil || id == "" {
		return false
	}
	a.epubMu.Lock()
	defer a.epubMu.Unlock()
	hit, ok := a.epubHits[id]
	return ok && hit.Path != "" && hit.Href != ""
}

// EPUBText is the chapter and all of its nested logs for a record the book
// contains. An empty string means the local extract is the fallback.
func (a *Archive) EPUBText(id string) string {
	if a == nil || id == "" {
		return ""
	}
	a.epubMu.Lock()
	defer a.epubMu.Unlock()
	if a.epubBody != nil {
		if t, ok := a.epubBody[id]; ok {
			return t
		}
	}
	hit, ok := a.epubHits[id]
	if !ok || hit.Path == "" || hit.Href == "" {
		return ""
	}
	parts := hit.Parts
	if len(parts) == 0 {
		parts = []string{hit.Href}
	}
	text, err := epub.ReadTextParts(hit.Path, parts)
	if err != nil {
		text = ""
	}
	if a.epubBody == nil {
		a.epubBody = map[string]string{}
	}
	a.epubBody[id] = text
	a.epubOrder = append(a.epubOrder, id)
	if len(a.epubOrder) > 4 {
		delete(a.epubBody, a.epubOrder[0])
		a.epubOrder = a.epubOrder[1:]
	}
	return text
}

func (a *Archive) matchProposal(title, author string) string {
	nt := foldKey(title)
	if nt == "" {
		return ""
	}
	var hits []string
	for _, id := range a.byType["proposal"] {
		e := a.byID[id]
		if e != nil && foldKey(e.Title) == nt {
			hits = append(hits, id)
		}
	}
	if len(hits) == 1 {
		return hits[0]
	}
	na := foldKey(author)
	if na != "" && len(hits) > 1 {
		for _, id := range hits {
			if authorsClose(foldKey(proposalAuthor(a.byID[id])), na) {
				return id
			}
		}
	}
	if len(hits) == 0 && na != "" {
		var byAuthor []string
		for _, id := range a.byType["proposal"] {
			if authorsClose(foldKey(proposalAuthor(a.byID[id])), na) {
				byAuthor = append(byAuthor, id)
			}
		}
		if len(byAuthor) == 1 {
			return byAuthor[0]
		}
	}
	if len(hits) > 0 {
		return hits[0]
	}
	return ""
}

func proposalAuthor(e *Entity) string {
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

func foldKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func authorsClose(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return a == b || strings.Contains(a, b) || strings.Contains(b, a)
}

func hasField(e *Entity, label string) bool {
	for _, f := range e.Fields {
		if f.Label == label {
			return true
		}
	}
	return false
}

func TypeName(t string) string {
	switch t {
	case "scp":
		return "SCP OBJECT"
	case "site":
		return "FACILITY"
	case "mtf":
		return "MOBILE TASK FORCE"
	case "org":
		return "GROUP OF INTEREST"
	case "person":
		return "PERSONNEL"
	case "department":
		return "DEPARTMENT"
	case "tale":
		return "TALE"
	case "hub":
		return "HUB"
	case "incident":
		return "INCIDENT"
	case "proposal":
		return "SCP-001 PROPOSAL"
	case "goi-article":
		return "GOI ARTICLE"
	case "document":
		return "DOCUMENT"
	case "author":
		return "PAGE CREATOR"
	default:
		return strings.ToUpper(t)
	}
}
