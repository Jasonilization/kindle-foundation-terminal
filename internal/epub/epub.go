// Package epub indexes an SCP compilation without modifying the file.
// A table-of-contents entry is an article. A designation that only appears
// inside another article is not added.
package epub

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"html"
	"io"
	"net/url"
	"os"
	pathpkg "path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type Entry struct {
	Designation string   `json:"designation"`
	Title       string   `json:"title,omitempty"`
	Author      string   `json:"author,omitempty"`
	Class       string   `json:"class,omitempty"`
	Kind        string   `json:"kind,omitempty"`
	Href        string   `json:"href"`
	Parts       []string `json:"parts,omitempty"`
	Excerpt     string   `json:"excerpt,omitempty"`
	Mentions    []string `json:"mentions,omitempty"`
	Sites       []string `json:"sites,omitempty"`
}

// Version 4 preserves canonical three-digit SCP designations (SCP-096, not
// SCP-96), filters TOC metadata, handles SCP-4000's redacted Eshu/Taboo heading,
// and retains SCP-2769 beneath its in-universe SCP-61231 designation. Older
// sidecars must be rebuilt so their records resolve correctly.
const IndexVersion = 4

type Index struct {
	Version int     `json:"version"`
	Path    string  `json:"path"`
	Bytes   int64   `json:"bytes,omitempty"`
	Entries []Entry `json:"entries"`
	Note    string  `json:"note"`
}

var (
	itemRE    = regexp.MustCompile(`(?i)\bSCP-(\d{1,5})(-[A-Za-z0-9]+)?\b`)
	itemHead  = regexp.MustCompile(`(?i)(?:Item\s*#|Item\s*№)\s*:?\s*SCP-(\d{1,5})(-[A-Za-z0-9]+)?`)
	eshuItem  = regexp.MustCompile(`(?i)Item\s*#\s*:\s*Restricted\s+per\s+protocol\s+(\d{1,5})-Eshu\b`)
	eshuLabel = regexp.MustCompile(`(?i)\bprotocol\s+(\d{1,5})-Eshu\b`)
	scpLabel  = regexp.MustCompile(`(?i)^SCP-(\d{1,5})(-[A-Za-z0-9]+)?\s*[:\-–—]\s*(.+)$`)
	scpBare   = regexp.MustCompile(`(?i)^SCP-(\d{1,5})(-[A-Za-z0-9]+)?$`)
	propLabel = regexp.MustCompile(`(?i)^(.+?)\s+proposals?\s*:\s*(.+)$`)
	tocNumber = regexp.MustCompile(`^\d+[.)]\s*`)
	classRE   = regexp.MustCompile(`(?i)Object Class:\s*([A-Za-z][A-Za-z/-]*(?:\s*/\s*[A-Za-z][A-Za-z/-]*)?)`)
	siteRE    = regexp.MustCompile(`(?i)\b(?:Site|Area)-\d{1,4}(?:-\d+)?\b`)
	tagRE     = regexp.MustCompile(`<[^>]+>`)
	blockRE   = regexp.MustCompile(`(?i)</(p|div|h1|h2|h3|h4|li|tr|blockquote)>|<br\s*/?>`)
	headLine  = regexp.MustCompile(`(?i)^(?:item\s*#.*|object\s*class.*|special\s+containment\s+procedures.*|description\s*:?|addendum\b.*|appendix\b.*|incident\s+report\b.*|test\s+log\b.*|document\s+\d+.*|(?:interview|incident|experiment|exploration)(?:\s+(?:log|report))?\s+\d{1,5}(?:[-–][\w-]+)?\b.*|(?:discovery|recovery)\s*:.*)$`)
)

func Build(path string) (*Index, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	files := map[string]*zip.File{}
	for _, f := range r.File {
		files[f.Name] = f
	}
	info, _ := os.Stat(path)
	idx := &Index{
		Version: IndexVersion,
		Path:    path,
		Note:    "Indexed from the EPUB table of contents, including each article's nested logs and supplements in book order. The file was not modified. A mention inside another article is not a separate record.",
	}
	if info != nil {
		idx.Bytes = info.Size()
	}
	idx.Entries = tocEntries(files)
	// A partial contents page must not hide chapters that only identify their
	// SCP in the body. Fill gaps from the spine without replacing TOC entries:
	// the TOC retains the book's title and its nested article/log chapters.
	idx.Entries = mergeSpineEntries(idx.Entries, spineEntries(files))
	return idx, nil
}

func Write(idx *Index, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil && filepath.Dir(dest) != "." && filepath.Dir(dest) != "" {
		return err
	}
	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dest, b, 0o644)
}

// Stale reports that the sidecar is missing or was built from a different file.
func Stale(epubPath, indexPath string) bool {
	info, err := os.Stat(epubPath)
	if err != nil {
		return false
	}
	b, err := os.ReadFile(indexPath)
	if err != nil {
		return true
	}
	var idx Index
	if json.Unmarshal(b, &idx) != nil {
		return true
	}
	return idx.Version != IndexVersion || idx.Path != epubPath || idx.Bytes != info.Size()
}

// IndexPath returns a stable, collision-resistant sidecar path for one EPUB.
// The short, sanitized basename keeps the path recognizable; the hash keeps
// same-named books in different directories separate.
func IndexPath(stateDir, epubPath string) string {
	clean := filepath.Clean(epubPath)
	identity := clean
	if abs, err := filepath.Abs(clean); err == nil {
		identity = abs
	}
	sum := sha256.Sum256([]byte(identity))
	base := strings.TrimSuffix(filepath.Base(clean), filepath.Ext(clean))
	base = safeFilename(base)
	return filepath.Join(stateDir, "epub-index", base+"-"+hex.EncodeToString(sum[:])+".json")
}

func safeFilename(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		valid := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_'
		if valid {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-_")
	if len(out) > 48 {
		out = strings.TrimRight(out[:48], "-_")
	}
	if out == "" {
		return "book"
	}
	return out
}

// Locate finds the first compilation the terminal is allowed to read.
// SCP_ARCHIVE_EPUB comes first, followed by documents (largest first), then the
// legacy epub.path setting. Nothing is downloaded.
func Locate(stateDir string) string {
	paths := LocateAll(stateDir)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

// LocateAll finds every readable compilation without downloading anything.
// SCP_ARCHIVE_EPUB may contain an os.PathListSeparator-separated list.
func LocateAll(stateDir string) []string {
	return locateAll(stateDir, "/mnt/us/documents")
}

func locateAll(stateDir, documentsRoot string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if !isEPUB(p) {
			return
		}
		key := filepath.Clean(p)
		if abs, err := filepath.Abs(key); err == nil {
			key = abs
		}
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, p)
	}
	for _, p := range filepath.SplitList(os.Getenv("SCP_ARCHIVE_EPUB")) {
		add(p)
	}
	for _, p := range documentEPUBs(documentsRoot) {
		add(p)
	}
	if b, err := os.ReadFile(filepath.Join(stateDir, "epub.path")); err == nil {
		add(string(b))
	}
	return out
}

func isEPUB(path string) bool {
	if path == "" || !strings.HasSuffix(strings.ToLower(path), ".epub") {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func documentEPUBs(root string) []string {
	if root == "" {
		return nil
	}
	var valid []string
	sizes := map[string]int64{}
	add := func(p string) {
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Size() > 0 && strings.EqualFold(filepath.Ext(p), ".epub") {
			valid = append(valid, p)
			sizes[p] = info.Size()
		}
	}
	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		p := filepath.Join(root, entry.Name())
		add(p)
		if !entry.IsDir() {
			continue
		}
		nested, _ := os.ReadDir(p)
		for _, child := range nested {
			add(filepath.Join(p, child.Name()))
		}
	}
	sort.Slice(valid, func(i, j int) bool {
		if sizes[valid[i]] != sizes[valid[j]] {
			return sizes[valid[i]] > sizes[valid[j]]
		}
		return valid[i] < valid[j]
	})
	return valid
}

func largestEPUB(root string) string {
	paths := documentEPUBs(root)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

type manifestItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

func tocEntries(files map[string]*zip.File) []Entry {
	root := containerRoot(files)
	manifest := manifestItems(readAll(files, root))
	var ncxPaths []string
	queued := map[string]bool{}
	queueNCX := func(name string) {
		if name != "" && !queued[name] {
			queued[name] = true
			ncxPaths = append(ncxPaths, name)
		}
	}
	for _, item := range manifest {
		if hasProperty(item.Properties, "nav") {
			navPath := resolveHREF(root, item.Href)
			if entries := xhtmlNavEntries(files, navPath); len(entries) > 0 {
				return entries
			}
		}
		if item.MediaType == "application/x-dtbncx+xml" || strings.HasSuffix(strings.ToLower(item.Href), ".ncx") {
			queueNCX(resolveHREF(root, item.Href))
		}
	}
	var names []string
	for name := range files {
		if strings.HasSuffix(strings.ToLower(name), ".ncx") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		queueNCX(name)
	}
	for _, name := range ncxPaths {
		if entries := ncxEntries(files, name); len(entries) > 0 {
			return entries
		}
	}
	return nil
}

func manifestItems(opf string) []manifestItem {
	var doc struct {
		Manifest []manifestItem `xml:"manifest>item"`
	}
	_ = xml.Unmarshal([]byte(opf), &doc)
	return doc.Manifest
}

func hasProperty(properties, want string) bool {
	for _, property := range strings.Fields(properties) {
		if property == want {
			return true
		}
	}
	return false
}

type tocNode struct {
	label    string
	href     string
	children []*tocNode
}

type xmlNode struct {
	name     string
	attrs    []xml.Attr
	text     strings.Builder
	children []*xmlNode
}

func xhtmlNavEntries(files map[string]*zip.File, navPath string) []Entry {
	raw := readAll(files, navPath)
	if raw == "" {
		return nil
	}
	root := parseXML(raw)
	var toc *xmlNode
	var findTOC func(*xmlNode)
	findTOC = func(node *xmlNode) {
		if toc != nil {
			return
		}
		if node.name == "nav" {
			for _, attr := range node.attrs {
				if attr.Name.Local == "type" && hasProperty(attr.Value, "toc") {
					toc = node
					return
				}
			}
		}
		for _, child := range node.children {
			findTOC(child)
		}
	}
	findTOC(root)
	if toc == nil {
		return nil
	}
	var nodes []*tocNode
	for _, list := range directChildren(toc, "ol") {
		nodes = append(nodes, xhtmlTOCList(list)...)
	}
	return entriesFromTOC(nodes, navPath)
}

func parseXML(raw string) *xmlNode {
	root := &xmlNode{}
	stack := []*xmlNode{root}
	decoder := xml.NewDecoder(strings.NewReader(raw))
	decoder.Strict = false
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch t := token.(type) {
		case xml.StartElement:
			node := &xmlNode{name: t.Name.Local, attrs: t.Attr}
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, node)
			stack = append(stack, node)
		case xml.CharData:
			stack[len(stack)-1].text.Write(t)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return root
}

func directChildren(node *xmlNode, name string) []*xmlNode {
	var out []*xmlNode
	for _, child := range node.children {
		if child.name == name {
			out = append(out, child)
		}
	}
	return out
}

func xhtmlTOCList(list *xmlNode) []*tocNode {
	var out []*tocNode
	for _, item := range directChildren(list, "li") {
		node := &tocNode{}
		for _, child := range item.children {
			switch child.name {
			case "a", "span":
				if node.label == "" {
					// Calibre-style contents often put author and rating in <small>
					// elements. They are metadata, not the article's title.
					node.label = strings.TrimRight(cleanLabel(xmlText(child)), " :-–—")
					for _, attr := range child.attrs {
						if attr.Name.Local == "href" {
							node.href = attr.Value
						}
					}
				}
			case "ol":
				node.children = append(node.children, xhtmlTOCList(child)...)
			}
		}
		out = append(out, node)
	}
	return out
}

func xmlText(node *xmlNode) string {
	var b strings.Builder
	var walk func(*xmlNode)
	walk = func(n *xmlNode) {
		if n.name == "small" {
			return
		}
		b.WriteString(n.text.String())
		for _, child := range n.children {
			walk(child)
		}
	}
	walk(node)
	return b.String()
}

func ncxEntries(files map[string]*zip.File, ncxPath string) []Entry {
	raw := readAll(files, ncxPath)
	if raw == "" {
		return nil
	}
	var doc struct {
		NavMap struct {
			Points []ncxPoint `xml:"navPoint"`
		} `xml:"navMap"`
	}
	if xml.Unmarshal([]byte(raw), &doc) != nil {
		return nil
	}
	nodes := make([]*tocNode, 0, len(doc.NavMap.Points))
	for _, point := range doc.NavMap.Points {
		nodes = append(nodes, point.tocNode())
	}
	return entriesFromTOC(nodes, ncxPath)
}

type ncxPoint struct {
	Label   string `xml:"navLabel>text"`
	Content struct {
		Src string `xml:"src,attr"`
	} `xml:"content"`
	Children []ncxPoint `xml:"navPoint"`
}

func (p ncxPoint) tocNode() *tocNode {
	node := &tocNode{label: cleanLabel(p.Label), href: p.Content.Src}
	for _, child := range p.Children {
		node.children = append(node.children, child.tocNode())
	}
	return node
}

func entriesFromTOC(nodes []*tocNode, base string) []Entry {
	seen := map[string]bool{}
	var out []Entry
	var walk func([]*tocNode)
	walk = func(nodes []*tocNode) {
		for _, node := range nodes {
			kind, des, title, author, ok := classifyLabel(node.label)
			href := resolveHREF(base, node.href)
			if !ok && href != "" && node.label != "" {
				// An exact SCP article filename can supply a number when the
				// contents use only a metatitle instead of "SCP-n: Title".
				if fileDes, exists := designationFromHREF(node.href); exists && fileDes != "SCP-001" {
					kind, des, title, ok = "scp", fileDes, tocNumber.ReplaceAllString(node.label, ""), true
					if strings.EqualFold(strings.TrimSpace(title), des) {
						title = ""
					}
				}
				if !ok {
					// SCP-4000 deliberately redacts its own designation behind the
					// 4000-Eshu protocol. Its local filename is the metatitle Taboo.
					if m := eshuLabel.FindStringSubmatch(node.label); m != nil {
						kind, des, ok = "scp", scpDesignation(m[1], ""), true
						if strings.EqualFold(strings.TrimSuffix(pathpkg.Base(node.href), pathpkg.Ext(node.href)), "taboo") {
							title = "Taboo"
						}
					}
				}
			}
			if kind == "scp" {
				des = numericSlot(des)
			}
			key := kind + "\n" + des + "\n" + title + "\n" + author
			if kind == "scp" {
				key = kind + "\n" + des
			}
			if ok && href != "" && !seen[key] {
				seen[key] = true
				out = append(out, Entry{
					Designation: des,
					Title:       title,
					Author:      author,
					Kind:        kind,
					Href:        href,
					Parts:       tocParts(node, base),
				})
			}
			walk(node.children)
		}
	}
	walk(nodes)
	return out
}

// tocParts keeps every nested chapter attached to its article. In the complete
// collection these are the interview, incident, experiment and exploration
// logs that belong below an SCP in the NCX tree.
func tocParts(node *tocNode, base string) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(*tocNode)
	walk = func(n *tocNode) {
		if href := resolveHREF(base, n.href); href != "" && !seen[href] {
			seen[href] = true
			out = append(out, href)
		}
		for _, child := range n.children {
			walk(child)
		}
	}
	walk(node)
	return out
}

func mergeSpineEntries(toc, extra []Entry) []Entry {
	byDesignation := make(map[string]int, len(toc))
	for i, entry := range toc {
		if entry.Kind == "scp" {
			byDesignation[entry.Designation] = i
		}
	}
	for _, entry := range extra {
		if i, ok := byDesignation[entry.Designation]; ok {
			// Only the article itself can supply metadata for its TOC entry.
			// A different chapter may merely quote an Item # in a tale or log.
			if toc[i].Href == entry.Href {
				if toc[i].Class == "" {
					toc[i].Class = entry.Class
				}
				if toc[i].Excerpt == "" {
					toc[i].Excerpt = entry.Excerpt
				}
				if len(toc[i].Sites) == 0 {
					toc[i].Sites = entry.Sites
				}
			}
			continue
		}
		byDesignation[entry.Designation] = len(toc)
		toc = append(toc, entry)
	}
	return toc
}

func resolveHREF(base, href string) string {
	href = strings.TrimSpace(href)
	if u, err := url.Parse(href); err == nil && (u.IsAbs() || u.Host != "") {
		return ""
	}
	href = strings.Split(href, "#")[0]
	if u, err := url.PathUnescape(href); err == nil {
		href = u
	}
	if href == "" {
		return ""
	}
	rooted := strings.HasPrefix(href, "/")
	href = strings.TrimLeft(href, "/")
	if base != "" && !rooted {
		href = pathpkg.Join(pathpkg.Dir(base), href)
	}
	href = pathpkg.Clean(href)
	if href == "." || href == ".." || strings.HasPrefix(href, "../") {
		return ""
	}
	return href
}

func designationFromHREF(href string) (string, bool) {
	href = strings.Split(href, "#")[0]
	if unescaped, err := url.PathUnescape(href); err == nil {
		href = unescaped
	}
	base := pathpkg.Base(href)
	base = strings.TrimSuffix(base, pathpkg.Ext(base))
	m := scpBare.FindStringSubmatch(base)
	if m == nil {
		return "", false
	}
	return scpDesignation(m[1], m[2]), true
}

func classifyLabel(label string) (kind, des, title, author string, ok bool) {
	label = strings.TrimSpace(label)
	if label == "" {
		return
	}
	if m := scpLabel.FindStringSubmatch(label); m != nil {
		title = strings.TrimSpace(m[3])
		if title == "" || strings.EqualFold(title, "proposals") {
			return
		}
		return "scp", scpDesignation(m[1], m[2]), title, "", true
	}
	if m := scpBare.FindStringSubmatch(label); m != nil {
		des = scpDesignation(m[1], m[2])
		if des != "SCP-001" { // The contested slot is represented by named proposals.
			return "scp", des, "", "", true
		}
	}
	if m := propLabel.FindStringSubmatch(label); m != nil {
		title = strings.TrimSpace(m[2])
		author = trimAuthor(m[1])
		if title == "" || author == "" {
			return
		}
		return "proposal", "SCP-001", title, author, true
	}
	return
}

func trimAuthor(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "'s")
	s = strings.TrimSuffix(s, "’s")
	s = strings.TrimSuffix(s, "'S")
	s = strings.TrimSuffix(s, "'")
	s = strings.TrimSuffix(s, "’")
	return strings.TrimSpace(s)
}

func spineEntries(files map[string]*zip.File) []Entry {
	root := containerRoot(files)
	opf := readAll(files, root)
	hrefs := spine(opf)
	for i, href := range hrefs {
		hrefs[i] = resolveHREF(root, href)
	}
	if len(hrefs) == 0 {
		for name := range files {
			low := strings.ToLower(name)
			if strings.HasSuffix(low, ".xhtml") || strings.HasSuffix(low, ".html") || strings.HasSuffix(low, ".htm") {
				hrefs = append(hrefs, name)
			}
		}
		sort.Strings(hrefs)
	}
	seen := map[string]bool{}
	var out []Entry
	for _, href := range hrefs {
		body := readAll(files, href)
		plain := plainText(body)
		if plain == "" {
			continue
		}
		fileDes, hasFileDes := designationFromHREF(href)
		if !hasFileDes {
			// Without an exact article filename, Item # must introduce the
			// document. This prevents a long tale that quotes an SCP file from
			// becoming that SCP's record.
			at := itemHead.FindStringIndex(plain)
			if eshuAt := eshuItem.FindStringIndex(plain); eshuAt != nil && (at == nil || eshuAt[0] < at[0]) {
				at = eshuAt
			}
			if at == nil || at[0] > 4096 {
				continue
			}
		}
		des, class, ok := itemIdentity(plain)
		des = numericSlot(des)
		if hasFileDes {
			if ok && des != fileDes {
				// The filename and the actual article disagree; never trust the
				// filename enough to relabel a different SCP's full text.
				continue
			}
			// This also recovers unusual articles such as SCP-4000/Taboo,
			// whose contents title and body need not contain a normal Item #.
			des, ok = fileDes, true
		}
		if !ok || des == "SCP-001" || seen[des] {
			continue
		}
		seen[des] = true
		var sites []string
		for _, s := range siteRE.FindAllString(plain, 8) {
			sites = append(sites, s)
		}
		out = append(out, Entry{
			Designation: des,
			Class:       class,
			Kind:        "scp",
			Href:        href,
			Excerpt:     clip(plain, 280),
			Sites:       sites,
		})
	}
	return out
}

// numericSlot retains the wiki's numeric address when an article deliberately
// changes its own in-universe designation. SCP-2769 calls itself SCP-61231;
// indexing only the latter makes the real SCP-2769 chapter impossible to find.
func numericSlot(des string) string {
	if des == "SCP-61231" {
		return "SCP-2769"
	}
	return des
}

func itemIdentity(plain string) (des, class string, ok bool) {
	m := itemHead.FindStringSubmatch(plain)
	if m != nil {
		des = scpDesignation(m[1], m[2])
	} else if restricted := eshuItem.FindStringSubmatch(plain); restricted != nil {
		des = scpDesignation(restricted[1], "")
	} else {
		return "", "", false
	}
	if cm := classRE.FindStringSubmatch(plain); cm != nil {
		class = strings.TrimSpace(cm[1])
	}
	return des, class, true
}

func containerRoot(files map[string]*zip.File) string {
	b := readAll(files, "META-INF/container.xml")
	var doc struct {
		Rootfiles []struct {
			FullPath string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	_ = xml.Unmarshal([]byte(b), &doc)
	if len(doc.Rootfiles) > 0 && doc.Rootfiles[0].FullPath != "" {
		return doc.Rootfiles[0].FullPath
	}
	for name := range files {
		if strings.HasSuffix(strings.ToLower(name), ".opf") {
			return name
		}
	}
	return ""
}

func spine(opf string) []string {
	var doc struct {
		Manifest []struct {
			ID   string `xml:"id,attr"`
			Href string `xml:"href,attr"`
		} `xml:"manifest>item"`
		Spine []struct {
			IDRef string `xml:"idref,attr"`
		} `xml:"spine>itemref"`
	}
	_ = xml.Unmarshal([]byte(opf), &doc)
	byID := map[string]string{}
	for _, it := range doc.Manifest {
		byID[it.ID] = it.Href
	}
	var out []string
	for _, s := range doc.Spine {
		if h := byID[s.IDRef]; h != "" {
			out = append(out, h)
		}
	}
	return out
}

// A ZIP entry may have a huge uncompressed size even when the EPUB is small.
// Keep both the input buffer and the derived chapter text bounded.
const maxDecodedChapterBytes = 8 << 20

func readAll(files map[string]*zip.File, name string) string {
	f := files[name]
	if f == nil {
		return ""
	}
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, maxDecodedChapterBytes))
	if err != nil && len(b) == 0 {
		return ""
	}
	return string(b)
}

func plainText(s string) string {
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := s[:n]
	if i := strings.LastIndex(cut, " "); i > 40 {
		cut = cut[:i]
	}
	return cut + "…"
}

// scpDesignation uses the wiki's canonical numeric form: at least three
// digits, with no artificial leading zeroes on SCP-1000 and later. In
// particular, SCP-096 and SCP-002 must not collapse to SCP-96 and SCP-2.
func scpDesignation(number, suffix string) string {
	number = strings.TrimLeft(number, "0")
	if number == "" {
		number = "0"
	}
	for len(number) < 3 {
		number = "0" + number
	}
	return "SCP-" + number + strings.ToUpper(suffix)
}

func cleanLabel(s string) string {
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// ReadText returns one chapter as case-file lines. Headings the terminal
// already knows are marked so the page can break on them.
func ReadText(path, href string) (string, error) {
	return ReadTextParts(path, []string{href})
}

// ReadTextParts returns an article and its nested EPUB chapters in their
// original table-of-contents order. Nothing is downloaded or synthesized.
func ReadTextParts(path string, hrefs []string) (string, error) {
	files, err := openCached(path)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	seen := map[string]bool{}
	for _, part := range hrefs {
		href := resolveHREF("", part)
		if href == "" || seen[href] {
			continue
		}
		seen[href] = true
		body := readAll(files, href)
		if body == "" {
			for name := range files {
				if name == href || strings.HasSuffix(name, "/"+href) {
					body = readAll(files, name)
					if body != "" {
						break
					}
				}
			}
		}
		if body == "" {
			continue
		}
		text := chapterText(body)
		if text == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(text)
	}
	return out.String(), nil
}

func chapterText(s string) string {
	s = blockRE.ReplaceAllString(s, "\n")
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if len(line) <= 90 && headLine.MatchString(line) {
			lines = append(lines, "# "+strings.ToUpper(strings.TrimRight(line, " :")))
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

const maxCachedArchives = 2

type cachedArchive struct {
	files  map[string]*zip.File
	reader *zip.ReadCloser
}

var (
	cacheMu  sync.Mutex
	cache    = map[string]*cachedArchive{}
	cacheLRU []string
)

func openCached(path string) (map[string]*zip.File, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if archived, ok := cache[path]; ok {
		touchCached(path)
		return archived.files, nil
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	files := map[string]*zip.File{}
	for _, f := range r.File {
		files[f.Name] = f
	}
	if cache == nil {
		cache = map[string]*cachedArchive{}
	}
	for len(cache) >= maxCachedArchives && len(cacheLRU) > 0 {
		oldest := cacheLRU[0]
		cacheLRU = cacheLRU[1:]
		if archived := cache[oldest]; archived != nil {
			_ = archived.reader.Close()
		}
		delete(cache, oldest)
	}
	cache[path] = &cachedArchive{files: files, reader: r}
	cacheLRU = append(cacheLRU, path)
	return files, nil
}

func touchCached(path string) {
	for i, cachedPath := range cacheLRU {
		if cachedPath == path {
			copy(cacheLRU[i:], cacheLRU[i+1:])
			cacheLRU[len(cacheLRU)-1] = path
			return
		}
	}
	cacheLRU = append(cacheLRU, path)
}

// itemRE is retained so a mention can still be recognised by callers and tests.
func Mentioned(plain string) []string {
	var out []string
	got := map[string]bool{}
	for _, m := range itemRE.FindAllStringSubmatch(plain, 40) {
		des := scpDesignation(m[1], m[2])
		if got[des] {
			continue
		}
		got[des] = true
		out = append(out, des)
	}
	return out
}
