package ui

import (
	"fmt"
	"image/color"
	"strings"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
)

func (u *UI) browse() {
	t := u.C.Theme
	kind := u.A.View.Kind
	if kind == "" {
		kind = "scp"
	}
	title := model.TypeName(kind)
	y := u.y0() + 12
	u.C.Rect(u.x0(), y, u.innerW(), 88, t.Plate)
	fg, _ := u.inkOnPlate()
	u.C.Tracked("sansSemi", 18, "DIRECTORY", u.x0()+16, y+12, 1.8, fg)
	u.C.Label("sansBold", 36, title, u.x0()+16, y+38, fg)
	if kind == "scp" {
		u.C.Stroke(u.x1()-238, y+14, 222, 60, 2, fg)
		u.C.Label("sansBold", 25, "SCP #  GO", u.x1()-218, y+30, fg)
		u.C.Hit(int(u.x1()-238), int(y+14), 222, 60, "go:scp-lookup||")
	}
	y += 100

	if kind == "scp" {
		y = u.classFilters(y)
	}
	ids := u.browseIDs(kind)
	rowH := 92
	avail := int(u.y1()-y) - 8
	nRows := avail / rowH
	if nRows < 3 {
		nRows = 3
	}
	page, pages, from, to := u.A.pageClamp(len(ids), nRows)
	y = u.section(y, filterTitle(kind, u.A.View.Filter), pageLabel(page, pages, from, to, len(ids)))
	if len(ids) == 0 {
		u.C.Label("sans", 28, "NO RECORDS IN THIS FILTER.", u.x0()+8, y+24, t.Bone)
	}
	for _, id := range ids[from:to] {
		e := u.A.DB.Get(id)
		u.rowEntity(y, float64(rowH), e)
		y += float64(rowH)
	}
	u.bottom(browseButtons(kind))
}

// browseButtons skips about a hundred records. On the SCP list the skip is
// a chevron mark. Other directories keep a numbered skip.
func browseButtons(kind string) []Btn {
	back, fwd := "−100", "+100"
	if kind == "scp" {
		back, fwd = "<<", ">>"
	}
	return []Btn{
		{"nav:back", "BACK"},
		{"page:-100", back},
		{"page:prev", "PREV"},
		{"page:next", "NEXT"},
		{"page:+100", fwd},
	}
}

func (u *UI) classFilters(y float64) float64 {
	t := u.C.Theme
	filters := []struct{ id, label string }{
		{"", "ALL"},
		{"Safe", "SAFE"},
		{"Euclid", "EUCLID"},
		{"Keter", "KETER"},
		{"Thaumiel", "THAUMIEL"},
		{"Apollyon", "APOLLYON"},
		{"Esoteric", "ESOTERIC"},
		{"Neutralized", "NEUTRAL"},
	}
	h := 52.0
	w := u.innerW() / float64(len(filters))
	for i, f := range filters {
		x := u.x0() + float64(i)*w
		on := u.A.View.Filter == f.id
		bg := t.BgAlt
		fg := t.Bone
		if on {
			bg = t.Plate
			fg = t.PlateFg
		}
		u.C.Rect(x, y, w-4, h, bg)
		u.C.Label("sansSemi", 16, f.label, x+8, y+16, fg)
		u.C.Hit(int(x), int(y), int(w), int(h), "filter:"+f.id)
	}
	return y + h + 10
}

func filterTitle(kind, filter string) string {
	if kind == "scp" && filter != "" {
		return strings.ToUpper(filter)
	}
	switch kind {
	case "scp":
		return "NUMERIC ORDER"
	case "site":
		return "FACILITIES"
	case "mtf":
		return "TASK FORCES"
	case "org":
		return "GROUPS OF INTEREST"
	case "person":
		return "PERSONNEL"
	case "tale":
		return "TALES"
	case "incident":
		return "INCIDENTS"
	case "hub":
		return "HUBS"
	case "department":
		return "DEPARTMENTS"
	case "proposal":
		return "SCP-001 PROPOSALS"
	case "document":
		return "DOCUMENTS"
	default:
		return strings.ToUpper(kind)
	}
}

func (u *UI) browseIDs(kind string) []string {
	if u.A.View.Filter == "marked" {
		var out []string
		for _, id := range u.A.State.Favorites {
			if e := u.A.DB.Get(id); e != nil && (kind == "" || e.Type == kind) {
				out = append(out, id)
			}
		}
		return out
	}
	if u.A.View.Filter == "history" {
		var out []string
		for _, h := range u.A.State.History {
			if e := u.A.DB.Get(h.ID); e != nil && (kind == "" || e.Type == kind) {
				out = append(out, h.ID)
			}
		}
		return out
	}
	if kind == "scp" {
		return u.A.DB.SCPs(u.A.View.Filter, "")
	}
	return u.A.DB.OfType(kind)
}

func (u *UI) rowEntity(y, h float64, e *model.Entity) {
	if e == nil {
		return
	}
	t := u.C.Theme
	u.C.Rect(u.x0(), y, 12, h, railColor(t, e))
	textX := u.x0() + h + 8
	if e.Type == "scp" {
		u.classLead(classWord(e.Class), u.x0()+16, y, 108, h, t.Bone)
		textX = u.x0() + 132
	} else if e.Type == "proposal" {
		if !u.C.Mark("emblem", u.x0()+18, y+12, h-24) {
			u.C.Icon("seal", u.x0()+18, y+12, h-24, t.Bone, t.Bg)
		}
		textX = u.x0() + 132
	} else {
		u.C.Icon(iconFor(e), u.x0()+22, y+14, h-28, t.Bone, t.Bg)
	}
	des := e.Designation
	if des == "" {
		des = model.TypeName(e.Type)
	}
	sub := e.Title
	if e.Type == "proposal" {
		if e.Title != "" {
			des = e.Title
		}
		sub = "SCP-001"
		if author := proposalAuthorLabel(e); author != "" {
			sub = "SCP-001  —  " + author
		}
	} else if strings.Contains(strings.ToLower(e.Canon), "contested") {
		sub = "Contested slot — proposals are separate records"
	} else if sub == e.Designation {
		sub = blurb(e)
	}
	u.C.Label("sansBold", 30, u.C.Fit("sansBold", 30, des, u.x1()-textX-160), textX, y+10, t.Bone)
	u.C.Label("serif", 24, u.C.Fit("serif", 24, sub, u.x1()-textX-160), textX, y+48, t.Bone2)
	outN := meaningful(u.A.DB.Out(e.ID))
	inN := meaningful(u.A.DB.In(e.ID))
	u.C.LabelRight("mono", 20, fmt.Sprintf("%d OUT", outN), u.x1()-12, y+16, t.Dim)
	u.C.LabelRight("mono", 20, fmt.Sprintf("%d IN", inN), u.x1()-12, y+44, t.Dim)
	conf := model.ConfShort(e.Confidence)
	if conf != "" {
		u.C.LabelRight("sansSemi", 16, conf, u.x1()-120, y+30, t.Oxide)
	}
	u.C.Rect(u.x0(), y+h-2, u.innerW(), 2, t.Line2)
	u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(h), "open:"+e.ID)
}

func railColor(t render.Theme, e *model.Entity) color.Color {
	if e.Type != "scp" {
		return t.Oxide
	}
	switch render.ClassIcon(e.Class) {
	case "keter", "apollyon":
		return t.Bone
	case "euclid":
		return t.Bone2
	default:
		return t.Oxide
	}
}

func iconFor(e *model.Entity) string {
	switch e.Type {
	case "scp":
		return render.ClassIcon(e.Class)
	case "site", "mtf", "org":
		return e.ID
	case "person":
		return "personnel"
	case "department":
		return "dept"
	case "tale", "document":
		return "archives"
	case "incident":
		return "incidents"
	case "hub", "proposal":
		return "research"
	case "author":
		return "personnel"
	default:
		return "database"
	}
}
