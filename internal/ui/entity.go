package ui

import (
	"fmt"
	"strings"

	"foundation-terminal/internal/model"
)

func (u *UI) entity() {
	e := u.A.DB.Get(u.A.View.Arg)
	t := u.C.Theme
	if e == nil {
		u.C.Label("sansBold", 40, "NO LOCAL RECORD", u.x0(), u.y0()+40, t.Bone)
		u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}, {"go:search||", "SEARCH"}, {"nav:home", "HOME"}})
		return
	}
	u.lightBands()
	if u.redact(e) {
		u.redacted(e)
		u.lightGauges()
		return
	}
	if (e.Type == "scp" || e.Type == "proposal") && u.A.View.Tab == 0 {
		u.caseFile(e)
		u.lightGauges()
		return
	}
	y := u.dossier(e)
	outTab, inTab := "REFERENCES", "CITED BY"
	if e.Type == "site" {
		outTab, inTab = "LINKED", "CONTAINS"
	} else if e.Type == "mtf" || e.Type == "org" {
		outTab, inTab = "LINKED", "CITED BY"
	}
	tabs := []struct{ id, label string }{
		{"0", "RECORD"},
		{"1", outTab},
		{"2", inTab},
		{"3", "GRAPH"},
	}
	th := 50.0
	tw := u.innerW() / float64(len(tabs))
	for i, tab := range tabs {
		x := u.x0() + float64(i)*tw
		bg, fg := t.BgAlt, t.Bone
		if u.A.View.Tab == i {
			bg, fg = t.Plate, t.PlateFg
		}
		u.C.Rect(x, y, tw-4, th, bg)
		u.C.Label("sansSemi", 20, tab.label, x+12, y+14, fg)
		u.C.Hit(int(x), int(y), int(tw), int(th), "tab:"+tab.id)
	}
	y += th + 8
	switch u.A.View.Tab {
	case 1:
		u.edgePage(e, y, true)
	case 2:
		u.edgePage(e, y, false)
	case 3:
		u.graph(e, y)
	default:
		u.record(e, y)
	}
	u.bottom([]Btn{
		{"nav:back", "BACK"},
		{"page:prev", "PREV"},
		{"page:next", "NEXT"},
		{"mark", markLabel(u.A, e.ID)},
	})
	u.lightGauges()
}

func markLabel(a *App, id string) string {
	if a.State.Marked(id) {
		return "MARKED"
	}
	return "MARK"
}

func (u *UI) redact(e *model.Entity) bool {
	if !u.A.State.Filter || e.Type != "person" || e.Confidence != "fictional-interface" {
		return false
	}
	need := 0
	fmt.Sscanf(e.Class, "L%d", &need)
	if u.A.State.O5 {
		return false
	}
	return need > u.A.State.Clearance
}

func (u *UI) redacted(e *model.Entity) {
	t := u.C.Theme
	y := u.y0() + 20
	u.C.Rect(u.x0(), y, u.innerW(), 220, t.Plate)
	u.C.Tracked("sansSemi", 22, "RESTRICTED", u.x0()+20, y+24, 2, t.PlateFg)
	u.C.Label("sansBold", 40, e.Designation, u.x0()+20, y+70, t.PlateFg)
	u.C.Paragraph("sans", 26, 36, "This interface sample is above the display clearance you chose. It is not a device security control. SCP source records are never redacted by this filter.", u.x0()+20, y+130, u.innerW()-40, t.PlateFg, 3)
	u.C.Hatch(u.x0(), y+230, u.innerW(), 80, 10, t.Line2)
	u.bottom([]Btn{{"nav:back", "BACK"}, {"go:profile||", "CLEARANCE"}, {"opt:filter", "FILTER OFF"}, {"nav:home", "INDEX"}})
}

func (u *UI) dossier(e *model.Entity) float64 {
	t := u.C.Theme
	y := u.y0() + 12
	h := 250.0
	u.C.Rect(u.x0(), y, u.innerW(), h, t.Plate)
	fg := t.PlateFg
	icon := renderIcon(e)
	u.C.Icon(icon, u.x0()+16, y+20, 120, fg, t.Plate)
	u.C.Tracked("sansSemi", 18, model.TypeName(e.Type), u.x0()+152, y+18, 1.6, fg)
	des := e.Designation
	if des == "" {
		des = "RECORD"
	}
	u.C.Label("sansBold", 48, u.C.Fit("sansBold", 48, des, u.innerW()-340), u.x0()+152, y+48, fg)
	title := e.Title
	if title == des {
		title = ""
	}
	if isRedactionTitle(e) {
		u.C.Rect(u.x0()+152, y+112, 360, 28, fg)
	} else if title != "" {
		u.C.Label("serif", 30, u.C.Fit("serif", 30, title, u.innerW()-340), u.x0()+152, y+108, fg)
	}
	line := relationLine(u, e)
	if e.Class != "" && e.Type == "scp" {
		line = e.Class + "    " + line
	}
	u.C.Label("sansSemi", 24, u.C.Fit("sansSemi", 24, line, u.innerW()-180), u.x0()+152, y+156, fg)
	u.C.Label("sans", 20, strings.ToUpper(e.Confidence), u.x0()+152, y+196, t.Ink2)
	sw, sh := 188.0, 78.0
	sx := u.x1() - sw - 16
	sy := y + 24
	u.C.Rect(sx, sy, sw, sh, fg)
	stamp := e.Class
	if stamp == "" {
		stamp = model.TypeName(e.Type)
	}
	u.C.Label("sansBold", 22, u.C.Fit("sansBold", 22, strings.ToUpper(stamp), sw-20), sx+12, sy+26, t.Plate)
	u.C.Hit(int(u.x0()+152), int(y+150), 280, 40, "tab:1")
	u.C.Hit(int(u.x0()+430), int(y+150), 200, 40, "tab:2")
	return y + h + 12
}

func isRedactionTitle(e *model.Entity) bool {
	if e.ID == "scp:SCP-2521" {
		return true
	}
	n := 0
	for _, r := range e.Title {
		if r > 127 {
			n++
		}
	}
	return n > 3 && n*2 > len([]rune(e.Title))
}

func renderIcon(e *model.Entity) string {
	return iconFor(e)
}

func (u *UI) record(e *model.Entity, y float64) {
	t := u.C.Theme
	if e.Canon != "" {
		u.C.Rect(u.x0(), y, u.innerW(), 64, t.BgAlt)
		u.C.Paragraph("sans", 20, 26, e.Canon, u.x0()+12, y+8, u.innerW()-24, t.Bone2, 2)
		y += 72
	}
	fields := e.Fields
	row := 58.0
	_, _, from, to := u.A.pageClamp(len(fields), int((u.y1()-y-80)/row))
	if from > len(fields) {
		from = len(fields)
	}
	for _, f := range fields[from:to] {
		u.C.Rect(u.x0(), y, u.innerW(), row-4, t.BgAlt)
		u.C.Tracked("sansSemi", 16, strings.ToUpper(f.Label), u.x0()+12, y+6, 1.2, t.Dim)
		val := f.Value
		u.C.Label("sans", 24, u.C.Fit("sans", 24, val, u.innerW()-120), u.x0()+12, y+26, t.Bone)
		u.C.LabelRight("sansSemi", 16, model.ConfShort(f.Confidence), u.x1()-10, y+18, t.Oxide)
		y += row
	}
	if e.Excerpt != "" && u.A.View.Page == 0 {
		if y < u.y1()-120 {
			y = u.section(y+6, "EXCERPT  ·  CC BY-SA  ·  NOT THE FULL FILE", "")
			u.C.Paragraph("serif", 24, 32, e.Excerpt, u.x0()+8, y+8, u.innerW()-16, t.Bone, 4)
		}
	}
	if u.A.View.Page == 0 && y < u.y1()-90 {
		y = u.section(y+8, "FIRST LINKS", "THE FULL LIST IS THE NEXT TAB")
		n := 0
		for _, ed := range u.A.DB.Out(e.ID) {
			if ed.Type == "authored-by" {
				continue
			}
			other := u.A.DB.Get(ed.To)
			if other == nil {
				continue
			}
			h := 64.0
			if y+h > u.y1()-8 {
				break
			}
			u.C.Rect(u.x0(), y, u.innerW(), h-4, t.BgAlt)
			u.C.Label("sansSemi", 16, model.ConfShort(ed.Confidence)+"  "+strings.ToUpper(strings.ReplaceAll(ed.Type, "-", " ")), u.x0()+12, y+6, t.Oxide)
			u.C.Label("sans", 24, u.C.Fit("sans", 24, other.Designation+"   "+other.Title, u.innerW()-24), u.x0()+12, y+28, t.Bone)
			u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(h), "open:"+other.ID)
			y += h
			n++
			if n >= 4 {
				break
			}
		}
	}
	if u.A.View.Page == 0 && y < u.y1()-80 {
		y = u.section(y+6, "CITED BY", "")
		n := 0
		for _, ed := range u.A.DB.In(e.ID) {
			other := u.A.DB.Get(ed.From)
			if other == nil || other.Type == "author" {
				continue
			}
			h := 56.0
			if y+h > u.y1()-8 {
				break
			}
			u.C.Rect(u.x0(), y, u.innerW(), h-4, t.BgAlt)
			u.C.Label("sans", 22, u.C.Fit("sans", 22, other.Designation+"   "+other.Title, u.innerW()-24), u.x0()+12, y+14, t.Bone)
			u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(h), "open:"+other.ID)
			y += h
			n++
			if n >= 3 {
				break
			}
		}
	}
	if e.URL != "" && y < u.y1()-28 {
		u.C.Label("mono", 16, u.C.Fit("mono", 16, e.URL, u.innerW()), u.x0(), u.y1()-24, t.Dim)
	}
}

func relationLine(u *UI, e *model.Entity) string {
	in := u.A.DB.In(e.ID)
	out := u.A.DB.Out(e.ID)
	switch e.Type {
	case "site":
		return fmt.Sprintf("CONTAINS %d", countType(in, "contained-at"))
	case "mtf":
		return fmt.Sprintf("LINKED %d", countType(out, "associated")+countType(out, "mentioned"))
	case "org":
		return fmt.Sprintf("AFFILIATED %d", countType(in, "affiliated-with"))
	default:
		return fmt.Sprintf("%d OUT    %d IN", meaningful(out), meaningful(in))
	}
}

func countType(edges []model.Edge, typ string) int {
	n := 0
	for _, e := range edges {
		if e.Type == typ {
			n++
		}
	}
	return n
}

type edgeRow struct {
	header string
	edge   *model.Edge
	in     bool
}

func (u *UI) edgeRows(e *model.Entity, incoming bool) []edgeRow {
	var src []model.Edge
	if incoming {
		src = u.A.DB.In(e.ID)
	} else {
		src = u.A.DB.Out(e.ID)
	}
	var rows []edgeRow
	last := ""
	for i := range src {
		ed := src[i]
		label, _ := model.RelLabel(ed.Type)
		if incoming {
			_, label = model.RelLabel(ed.Type)
		}
		if label != last {
			rows = append(rows, edgeRow{header: label + "  ·  " + model.ConfShort(ed.Confidence)})
			last = label
		}
		edCopy := ed
		rows = append(rows, edgeRow{edge: &edCopy, in: incoming})
	}
	return rows
}

func (u *UI) edgePage(e *model.Entity, y float64, outgoing bool) {
	t := u.C.Theme
	rows := u.edgeRows(e, !outgoing)
	if len(rows) == 0 {
		u.C.Label("sans", 28, "NO RELATIONSHIPS OF THIS DIRECTION WERE EXTRACTED.", u.x0(), y+20, t.Bone)
		u.C.Paragraph("sans", 22, 30, "Links are taken from wikilinks and the metadata reference lists. Plain-text mentions are marked INF. Containment comes from the facility dossier. Nothing was added to fill a gap.", u.x0(), y+70, u.innerW(), t.Dim, 4)
		return
	}
	rowH := 78.0
	headH := 40.0
	var slots []sizedRow
	for _, r := range rows {
		if r.header != "" {
			slots = append(slots, sizedRow{r, headH})
		} else {
			slots = append(slots, sizedRow{r, rowH})
		}
	}
	avail := u.y1() - y - 8
	pages := paginateSlots(slots, avail)
	if u.A.View.Page >= len(pages) {
		u.A.View.Page = len(pages) - 1
	}
	if u.A.View.Page < 0 {
		u.A.View.Page = 0
	}
	page := pages[u.A.View.Page]
	u.C.LabelRight("mono", 18, fmt.Sprintf("PAGE %d / %d", u.A.View.Page+1, len(pages)), u.x1(), y-4, t.Dim)
	for _, s := range page {
		if s.row.header != "" {
			u.C.Tracked("sansSemi", 16, s.row.header, u.x0()+4, y+8, 1.3, t.Oxide)
			y += s.h
			continue
		}
		ed := s.row.edge
		otherID := ed.To
		if s.row.in {
			otherID = ed.From
		}
		other := u.A.DB.Get(otherID)
		u.C.Rect(u.x0(), y, u.innerW(), s.h-4, t.BgAlt)
		if other != nil {
			textX := u.x0() + 76
			if other.Type == "scp" {
				u.classLead(classWord(other.Class), u.x0()+8, y, 100, s.h-4, t.Bone)
				textX = u.x0() + 116
			} else {
				u.C.Icon(iconFor(other), u.x0()+8, y+8, 56, t.Bone, t.BgAlt)
			}
			u.C.Label("sansBold", 26, u.C.Fit("sansBold", 26, other.Designation, u.x1()-textX-140), textX, y+8, t.Bone)
			sub := other.Title
			if sub == other.Designation {
				sub = model.TypeName(other.Type)
			}
			u.C.Label("serif", 22, u.C.Fit("serif", 22, sub, u.x1()-textX-140), textX, y+40, t.Bone2)
			u.C.LabelRight("sansSemi", 16, model.ConfShort(ed.Confidence), u.x1()-12, y+26, t.Oxide)
			u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(s.h), "open:"+other.ID)
		}
		y += s.h
	}
}

type sizedRow struct {
	row edgeRow
	h   float64
}

func paginateSlots(slots []sizedRow, avail float64) [][]sizedRow {
	var pages [][]sizedRow
	var cur []sizedRow
	used := 0.0
	for _, s := range slots {
		if used+s.h > avail && len(cur) > 0 {
			pages = append(pages, cur)
			cur = nil
			used = 0
		}
		cur = append(cur, s)
		used += s.h
	}
	if len(cur) > 0 {
		pages = append(pages, cur)
	}
	if len(pages) == 0 {
		pages = [][]sizedRow{{}}
	}
	return pages
}

func (u *UI) graph(e *model.Entity, y float64) {
	t := u.C.Theme
	u.C.Label("sansBold", 28, u.C.Fit("sansBold", 28, e.Designation, u.innerW()), u.x0(), y, t.Bone)
	y += 40
	// Depth-2 outline, paged, of the strongest outgoing groups.
	rows := u.edgeRows(e, false)
	limit := 18
	shown := 0
	start := u.A.View.Page * limit
	for _, r := range rows {
		if r.header != "" {
			if shown >= start && shown < start+limit && y < u.y1()-20 {
				u.C.Tracked("sansSemi", 16, r.header, u.x0()+8, y, 1.2, t.Oxide)
				y += 28
			}
			shown++
			continue
		}
		if shown < start {
			shown++
			continue
		}
		if shown >= start+limit || y > u.y1()-30 {
			break
		}
		otherID := r.edge.To
		other := u.A.DB.Get(otherID)
		if other == nil {
			shown++
			continue
		}
		u.C.Label("sans", 24, u.C.Fit("sans", 24, "—  "+other.Designation+"   "+other.Title, u.innerW()-16), u.x0()+12, y, t.Bone)
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), 32, "open:"+other.ID)
		y += 34
		// one child, so the graph actually branches
		child := firstInteresting(u.A.DB.Out(other.ID), e.ID)
		if child != "" {
			c := u.A.DB.Get(child)
			if c != nil && y < u.y1()-20 {
				u.C.Label("sans", 20, u.C.Fit("sans", 20, "      —  "+c.Designation+"   "+c.Title, u.innerW()-16), u.x0()+12, y, t.Dim)
				u.C.Hit(int(u.x0()), int(y), int(u.innerW()), 28, "open:"+c.ID)
				y += 30
			}
		}
		shown++
	}
}

func firstInteresting(edges []model.Edge, skip string) string {
	for _, e := range edges {
		if e.To == skip || e.Type == "authored-by" {
			continue
		}
		if strings.HasPrefix(e.To, "scp:") || strings.HasPrefix(e.To, "site:") || strings.HasPrefix(e.To, "mtf:") {
			return e.To
		}
	}
	return ""
}
