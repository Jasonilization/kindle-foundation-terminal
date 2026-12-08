package ui

import (
	"fmt"
	"image"

	"foundation-terminal/internal/render"
)

type appLink struct {
	n, name, purpose, goTo, icon string
}

func applications() []appLink {
	return []appLink{
		{"01", "SCP DATABASE", "Designations, classes, and cross-references", "go:browse|scp|", "database"},
		{"02", "ARCHIVES", "Tales, logs, incidents, Kindle library", "go:archives||", "archives"},
		{"03", "SITE DIRECTORY", "Facilities and documented containment", "go:browse|site|", "sites"},
		{"04", "PERSONNEL", "Interface directory and literature names", "go:browse|person|", "personnel"},
		{"05", "CLASSIFICATION", "Object classes, with their real definitions", "go:classes||", "classes"},
		{"06", "INCIDENT REPORTS", "Titles listed on facility dossiers", "go:browse|incident|", "incidents"},
		{"07", "RESEARCH TERMINAL", "Groups, task forces, hubs", "go:research||", "research"},
		{"08", "SYSTEM", "Theme, access, wallpaper, refresh", "go:settings||", "settings"},
	}
}

func (u *UI) home() {
	t := u.C.Theme
	y := u.y0()
	if u.A.State.O5 {
		y += 4
		plateH := 620.0
		u.C.Rect(u.x0(), y, u.innerW(), plateH, t.Plate)
		u.C.MarkFit("o5:banner", u.x0(), y, u.innerW(), plateH)
		plate := render.FitRect(councilSource, image.Rect(int(u.x0()), int(y), int(u.x1()), int(y+plateH)))
		u.C.Hit(plate.Min.X, plate.Min.Y, plate.Dx(), plate.Dy(), "go:council||")
		u.C.Stroke(u.x0(), y, u.innerW(), plateH, 2, t.Line)
		y += plateH + 10
	} else {
		y += 14
		h := 196.0
		u.C.Rect(u.x0(), y, u.innerW(), h, t.Plate)
		fg, bg := t.PlateFg, t.Plate
		if !u.C.Mark("emblem", u.x0()+18, y+22, 120) {
			u.C.Icon("seal", u.x0()+18, y+22, 120, fg, bg)
		}
		u.C.Tracked("sansSemi", 22, "SCP FOUNDATION", u.x0()+164, y+36, 2.2, fg)
		u.C.Label("sansBold", 52, "ARCHIVAL TERMINAL", u.x0()+164, y+72, fg)
		kicker := t.Kicker
		u.C.Label("sans", 26, u.C.Fit("sans", 26, kicker, u.innerW()-190), u.x0()+164, y+138, fg)
		u.C.DoubleRule(u.x0()+164, y+172, u.innerW()-190, fg)
		y += h + 12
	}

	// Session figures use the same strip in the standard and O5 interfaces.
	cellH := 112.0
	u.C.Rect(u.x0(), y, u.innerW(), cellH, t.BgAlt)
	u.C.Stroke(u.x0(), y, u.innerW(), cellH, 2, t.Line)
	cells := []struct{ k, v, id string }{
		{"RECORDS", fmt.Sprintf("%d", u.A.DB.Count("scp")), "go:browse|scp|"},
		{"RELATIONS", fmt.Sprintf("%d", u.A.DB.EdgeCount()), "go:search||"},
		{"CLEARANCE", clearanceLong(u.A.State.Clearance, u.A.State.O5), "go:profile||"},
	}
	cw := u.innerW() / 3
	for i, cell := range cells {
		x := u.x0() + float64(i)*cw
		if i > 0 {
			u.C.Rect(x, y+16, 2, cellH-32, t.Line2)
		}
		u.C.Tracked("sansSemi", 18, cell.k, x+16, y+16, 1.4, t.Dim)
		u.C.Label("sansBold", 28, u.C.Fit("sansBold", 28, cell.v, cw-28), x+16, y+52, t.Bone)
		u.C.Hit(int(x), int(y), int(cw), int(cellH), cell.id)
	}
	y += cellH + 14

	y = u.section(y, "APPLICATIONS", "01—08")
	rowH := 78.0
	for i, ap := range applications() {
		if i%2 == 1 {
			u.C.Rect(u.x0(), y, u.innerW(), rowH, t.BgAlt)
		}
		u.C.Rect(u.x0(), y+rowH-2, u.innerW(), 2, t.Line2)
		u.C.Label("monoBold", 26, ap.n, u.x0()+16, y+24, t.Bone)
		u.C.Label("sansSemi", 30, ap.name, u.x0()+88, y+12, t.Bone)
		if rowH > 70 {
			u.C.Label("sans", 22, u.C.Fit("sans", 22, ap.purpose, u.innerW()-120), u.x0()+88, y+44, t.Dim)
		}
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(rowH), ap.goTo)
		y += rowH
	}
	y += 12
	if !u.A.State.O5 && y < u.y1()-150 {
		y = u.section(y, "OPEN REFERENCES", "")
		// Three real entry points into the graph, not a fake history.
		picks := []string{"scp:SCP-173", "scp:SCP-682", "site:site-19"}
		if len(u.A.State.History) > 0 {
			picks = nil
			for _, h := range u.A.State.History {
				if u.A.DB.Get(h.ID) != nil {
					picks = append(picks, h.ID)
				}
				if len(picks) == 3 {
					break
				}
			}
		}
		rh := 86.0
		for _, id := range picks {
			if y+rh > u.y1()-4 {
				break
			}
			e := u.A.DB.Get(id)
			if e == nil {
				continue
			}
			u.C.Rect(u.x0(), y, u.innerW(), rh, t.BgAlt)
			textX := u.x0() + 84
			if e.Type == "scp" {
				u.classLead(classWord(e.Class), u.x0()+8, y, 108, rh, t.Bone)
				textX = u.x0() + 124
			} else {
				u.C.Icon(e.ID, u.x0()+10, y+12, 60, t.Bone, t.BgAlt)
			}
			u.C.Label("sansBold", 28, u.C.Fit("sansBold", 28, e.Designation, 320), textX, y+12, t.Bone)
			title := e.Title
			if title == e.Designation {
				title = blurb(e)
			}
			u.C.Label("serif", 24, u.C.Fit("serif", 24, title, u.x1()-textX-180), textX, y+46, t.Bone2)
			u.C.LabelRight("mono", 20, relationLine(u, e), u.x1()-12, y+30, t.Dim)
			u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(rh), "open:"+e.ID)
			y += rh + 8
		}
	}
	u.bottom([]Btn{
		{"nav:exit", "EXIT"},
		{"go:scp-lookup||", "SCP #"},
		{"go:search||", "SEARCH"},
		{"go:notices||", "NOTICES"},
		{"go:settings||", "SYSTEM"},
	})
}

func clearanceLong(n int, o5 bool) string {
	if o5 {
		return "O5 COUNCIL"
	}
	names := []string{"LEVEL 0", "LEVEL 1", "LEVEL 2", "LEVEL 3", "LEVEL 4", "LEVEL 5"}
	if n < 0 {
		n = 0
	}
	if n > 5 {
		n = 5
	}
	return names[n]
}
