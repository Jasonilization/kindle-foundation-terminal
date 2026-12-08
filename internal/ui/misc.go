package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	xdraw "golang.org/x/image/draw"
)

func (u *UI) boot() {
	t := u.C.Theme
	if u.A.View.Extra == "exit" {
		u.C.Rect(80, 460, render.W-160, 420, t.Plate)
		fg := t.PlateFg
		u.C.Tracked("sansSemi", 22, "SESSION SUSPENDED", 120, 500, 2, fg)
		u.C.Label("sansBold", 48, "RETURNED TO KINDLE", 120, 560, fg)
		u.C.Paragraph("sans", 26, 36, "The Foundation terminal has released the display. The Kindle library and the system reader were not modified.", 120, 660, render.W-240, fg, 4)
		u.C.Rect(120, 820, 460, 80, fg)
		u.C.Label("sansSemi", 26, "RESUME", 150, 844, t.Plate)
		u.C.Hit(120, 820, 460, 80, "boot:next")
		u.C.Stroke(620, 820, 460, 80, 3, fg)
		u.C.Label("sansSemi", 26, "LEAVE", 650, 844, fg)
		u.C.Hit(620, 820, 460, 80, "nav:leave")
		return
	}
	u.C.Hit(0, 0, render.W, 1500, "boot:next")
	step := u.A.Boot
	if u.A.reduced() && step > 0 {
		step = 4
	}
	if !u.C.Mark("emblem", 468, 160, 300) {
		u.C.Icon("seal", 468, 160, 300, t.Bone, t.Bg)
	}
	u.C.Tracked("sansSemi", 26, "SCP FOUNDATION", 360, 520, 3, t.Bone)
	u.C.Label("sansBold", 42, "ARCHIVAL TERMINAL", 360, 570, t.Bone)
	lines := []string{
		"INITIALISING SUBSYSTEMS",
		"LOADING LOCAL ARCHIVE",
		fmt.Sprintf("RECORDS  %d    RELATIONS  %d", u.A.DB.Count("scp"), u.A.DB.EdgeCount()),
		"VERIFYING LOCAL SESSION",
		"ACCESS GRANTED",
	}
	y := 680.0
	last := step
	if last > len(lines)-1 {
		last = len(lines) - 1
	}
	for i := 0; i <= last; i++ {
		mark := "—"
		if i < last || step >= 4 {
			mark = "■"
		}
		col := t.Dim
		if i == last {
			col = t.Bone
		}
		u.C.Label("mono", 28, mark+"   "+lines[i], 180, y, col)
		y += 52
	}
	u.C.Label("sans", 22, "TAP TO ADVANCE    ·    HOLD IS NOT REQUIRED", 180, 1480, t.Dim)
	u.C.Rect(180, 1520, 420, 72, t.Plate)
	u.C.Label("sansSemi", 26, "PROCEED", 210, 1540, t.PlateFg)
	u.C.Hit(180, 1520, 420, 72, "boot:next")
	u.C.Stroke(640, 1520, 420, 72, 3, t.Bone)
	u.C.Label("sansSemi", 26, "SKIP", 680, 1540, t.Bone)
	u.C.Hit(640, 1520, 420, 72, "boot:skip")
}

func (u *UI) auth() {
	t := u.C.Theme
	setup := u.A.View.Name == "setup" || !u.A.State.SetupDone
	y := 80.0
	if !u.C.Mark("emblem", 80, y, 96) {
		u.C.Icon("seal", 80, y, 96, t.Bone, t.Bg)
	}
	u.C.Tracked("sansSemi", 20, "PERSONNEL TERMINAL", 200, y+20, 1.8, t.Dim)
	u.C.Label("sansBold", 40, "LOCAL ACCESS", 200, y+52, t.Bone)
	y = 220
	u.C.Paragraph("sans", 22, 30, "Interface lock for this device. Not a Foundation network and not military-grade security. The owner can reset it from the KUAL menu without the code.", 80, y, render.W-160, t.Dim, 3)
	y = 340
	if setup && u.A.Stage == 0 {
		u.C.Tracked("sansSemi", 18, "PERSONNEL DESIGNATION", 80, y, 1.4, t.Oxide)
		u.C.Rect(80, y+40, render.W-160, 80, t.Plate)
		name := u.A.NameBuf
		if name == "" {
			name = "LOCAL ARCHIVIST"
		}
		u.C.Label("sansBold", 36, name, 100, y+58, t.PlateFg)
		u.keys(y+150, true)
		u.C.Rect(80, 1500, render.W-160, 80, t.Plate)
		u.C.Label("sansSemi", 28, "CONTINUE", 110, 1522, t.PlateFg)
		u.C.Hit(80, 1500, render.W-160, 80, "auth:submit")
		return
	}
	if setup && u.A.Stage == 3 {
		u.C.Rect(80, y, render.W-160, 360, t.Plate)
		u.C.Tracked("sansSemi", 20, "RECOVERY CODE", 110, y+28, 1.6, t.PlateFg)
		u.C.Label("monoBold", 40, u.A.RecCode, 110, y+90, t.PlateFg)
		u.C.Paragraph("sans", 24, 34, "Write this down. It is not stored in clear text. It resets the access code. Losing both the code and this recovery string still leaves the KUAL owner reset.", 110, y+170, render.W-220, t.PlateFg, 4)
		u.C.Rect(80, 1500, render.W-160, 80, t.Bone)
		u.C.Label("sansSemi", 28, "ENTER TERMINAL", 110, 1522, t.Ink)
		u.C.Hit(80, 1500, render.W-160, 80, "auth:submit")
		return
	}
	label := "ACCESS CODE"
	if setup && u.A.Stage == 2 {
		label = "CONFIRM ACCESS CODE"
	}
	u.C.Tracked("sansSemi", 18, label, 80, y, 1.6, t.Oxide)
	u.C.Rect(80, y+36, render.W-160, 84, t.Plate)
	dots := strings.Repeat("●  ", len(u.A.Pin))
	if dots == "" {
		dots = "—"
	}
	u.C.Label("sansBold", 36, dots, 110, y+56, t.PlateFg)
	if u.A.Msg != "" {
		u.C.Label("sansSemi", 22, u.A.Msg, 80, y+140, t.Oxide)
	}
	u.pinpad(y + 200)
	if setup {
		u.C.Label("sans", 22, fmt.Sprintf("CLEARANCE DISPLAY  %s", clearanceLong(u.A.State.Clearance, false)), 80, 1460, t.Dim)
	}
}

func (u *UI) pinpad(y float64) {
	u.numericPad(y, "pin:")
}

func (u *UI) numericPad(y float64, prefix string) {
	t := u.C.Theme
	keys := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "del", "0", "ok"}
	labels := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "DEL", "0", "ENTER"}
	cw, ch := 300.0, 110.0
	gap := 18.0
	ox := (render.W - (3*cw + 2*gap)) / 2
	for i, k := range keys {
		col := i % 3
		row := i / 3
		x := ox + float64(col)*(cw+gap)
		yy := y + float64(row)*(ch+gap)
		u.C.Rect(x, yy, cw, ch, t.Plate)
		u.C.Stroke(x, yy, cw, ch, 2, t.Line)
		u.C.Label("sansBold", 36, labels[i], x+24, yy+34, t.PlateFg)
		u.C.Hit(int(x), int(yy), int(cw), int(ch), prefix+k)
	}
}

func (u *UI) keys(y float64, forName bool) {
	t := u.C.Theme
	rows := []string{"QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"}
	if !forName {
		rows = append(rows, "1234567890")
	}
	kw, kh := 100.0, 78.0
	for ri, row := range rows {
		rs := []rune(row)
		ox := (render.W - float64(len(rs))*kw) / 2
		for i, r := range rs {
			x := ox + float64(i)*kw
			yy := y + float64(ri)*(kh+8)
			u.C.Rect(x+4, yy, kw-8, kh, t.Plate)
			ch := string(r)
			u.C.Label("sansBold", 28, ch, x+28, yy+22, t.PlateFg)
			low := strings.ToLower(ch)
			id := "key:" + low
			if forName {
				id = "name:" + low
			}
			u.C.Hit(int(x), int(yy), int(kw), int(kh), id)
		}
	}
	y3 := y + float64(len(rows))*(kh+8)
	u.C.Rect(180, y3, 400, kh, t.Plate)
	u.C.Label("sansSemi", 24, "SPACE", 210, y3+24, t.PlateFg)
	u.C.Hit(180, int(y3), 400, int(kh), map[bool]string{true: "name:space", false: "key:space"}[forName])
	u.C.Rect(600, y3, 280, kh, t.BgAlt)
	u.C.Label("sansSemi", 24, "DELETE", 630, y3+24, t.Bone)
	u.C.Hit(600, int(y3), 280, int(kh), map[bool]string{true: "name:del", false: "key:del"}[forName])
}

// scpLookup is a direct designation pad, separate from full-text search.
// ENTER opens the record immediately; EPUB-backed records read their complete
// chapter and nested logs, while records absent from the book keep their local
// fallback instead of disappearing.
func (u *UI) scpLookup() {
	t := u.C.Theme
	y := u.y0() + 42
	u.C.Tracked("sansSemi", 22, "DIRECT DESIGNATION", 80, y, 2, t.Oxide)
	u.C.Label("sansBold", 42, "SCP NUMBER LOOKUP", 80, y+40, t.Bone)
	y += 116
	u.C.Rect(80, y, render.W-160, 124, t.Plate)
	u.C.Stroke(80, y, render.W-160, 124, 2, t.Line)
	q := u.A.View.Query
	if q == "" {
		u.C.Label("monoBold", 48, "SCP-_____", 116, y+36, t.Ink2)
	} else {
		u.C.Label("monoBold", 52, "SCP-"+q, 116, y+32, t.PlateFg)
	}
	u.C.Paragraph("sans", 24, 32, "Enter a number, then ENTER. The complete EPUB article and its logs are used whenever this book contains the designation.", 80, y+154, render.W-160, t.Bone2, 3)
	if u.A.Msg != "" {
		u.C.Label("sansSemi", 24, u.A.Msg, 80, y+246, t.Oxide)
	}
	u.numericPad(y+286, "scpnum:")
	u.bottom([]Btn{{"nav:back", "BACK"}, {"go:browse|scp|", "ALL SCPS"}, {"go:search||", "TEXT SEARCH"}})
}

func (u *UI) search() {
	t := u.C.Theme
	if u.A.Query == "" {
		u.A.Query = u.A.View.Query
	}
	y := u.y0() + 12
	u.C.Rect(u.x0(), y, u.innerW(), 84, t.Plate)
	q := u.A.Query
	if q == "" {
		q = "SCP NUMBER, DESIGNATION, TITLE, SITE"
		u.C.Label("sans", 28, q, u.x0()+16, y+26, t.Ink2)
	} else {
		u.C.Label("sansBold", 32, u.C.Fit("sansBold", 32, u.A.Query, u.innerW()-40), u.x0()+16, y+24, t.PlateFg)
	}
	y += 96
	if u.A.Keys {
		u.keys(y, false)
		u.bottom([]Btn{{"nav:back", "BACK"}, {"key:del", "DELETE"}, {"key:ok", "SEARCH"}, {"keys:toggle", "HIDE KEYS"}})
		return
	}
	hits := u.A.DB.Search(u.A.Query, 200)
	// If the top hit is a facility or task force, lead with it and a handful of its relations.
	if len(hits) > 0 {
		top := u.A.DB.Get(hits[0].ID)
		if top != nil && (top.Type == "site" || top.Type == "mtf" || top.Type == "org") && hits[0].Score >= 500 {
			y = u.lead(top, y)
		}
	}
	rowH := 84
	avail := int(u.y1() - y)
	n := avail / rowH
	if n < 1 {
		n = 1
	}
	page, pages, from, to := u.A.pageClamp(len(hits), n)
	y = u.section(y, fmt.Sprintf("RESULTS  %d", len(hits)), fmt.Sprintf("%d / %d", page+1, pages))
	if len(hits) == 0 {
		u.C.Label("sans", 28, "NO MATCH IN THE LOCAL ARCHIVE.", u.x0(), y+16, t.Bone)
	}
	for _, h := range hits[from:to] {
		u.rowEntity(y, float64(rowH), u.A.DB.Get(h.ID))
		y += float64(rowH)
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"keys:toggle", "REVISE"}, {"page:prev", "PREV"}, {"page:next", "NEXT"}})
}

func (u *UI) lead(e *model.Entity, y float64) float64 {
	t := u.C.Theme
	u.C.Rect(u.x0(), y, u.innerW(), 92, t.Plate)
	u.C.Label("sansBold", 30, u.C.Fit("sansBold", 30, e.Designation+"   "+e.Title, u.innerW()-30), u.x0()+16, y+16, t.PlateFg)
	n := meaningful(u.A.DB.Out(e.ID))
	u.C.Label("sans", 22, fmt.Sprintf("%s    %d RELATIONS", model.TypeName(e.Type), n), u.x0()+16, y+54, t.Ink2)
	u.C.Hit(int(u.x0()), int(y), int(u.innerW()), 92, "open:"+e.ID)
	y += 100
	shown := 0
	for _, ed := range u.A.DB.Out(e.ID) {
		if ed.Type != "contained-at" && ed.Type != "associated" && ed.Type != "affiliated-with" && ed.Type != "indexes" {
			continue
		}
		other := u.A.DB.Get(ed.To)
		if other == nil || other.Type == "author" {
			continue
		}
		u.rowEntity(y, 72, other)
		y += 72
		shown++
		if shown >= 3 || y > u.y1()-200 {
			break
		}
	}
	return y
}

func (u *UI) settings() {
	t := u.C.Theme
	y := u.y0() + 12
	u.C.Rect(u.x0(), y, u.innerW(), 80, t.Plate)
	u.C.Label("sansBold", 36, "SYSTEM", u.x0()+16, y+22, t.PlateFg)
	y += 96
	rows := []struct{ label, value, id string }{
		{"THEME", u.A.theme().Name, "go:themes||"},
		{"PERSONNEL", u.A.State.Profile.Name, "go:profile||"},
		{"CLEARANCE DISPLAY", clearanceLong(u.A.State.Clearance, u.A.State.O5), "go:profile||"},
		{"ACCESS CODE", onOff(u.A.State.HasPIN(), "SET — TAP TO RE-ENTER", "NOT SET"), "go:auth||"},
		{"MOTION", strings.ToUpper(u.A.State.Motion), "opt:motion"},
		{"EXERCISE NOTICES", onOff(u.A.State.Notices, "ON", "OFF"), "opt:notices"},
		{"CLEARANCE FILTER", onOff(u.A.State.Filter, "ON — FICTIONAL FILES ONLY", "OFF"), "opt:filter"},
		{"REFRESH", strings.ToUpper(u.A.State.Refresh) + " FLASH", "opt:refresh"},
		{"WALLPAPER", strings.ToUpper(u.A.State.Wallpaper), "go:walls||"},
		{"O5 INTERFACE", onOff(u.A.State.O5, "ON", "OFF"), "opt:o5"},
	}
	rh := 78.0
	for i, r := range rows {
		if y+rh > u.y1() {
			break
		}
		if i%2 == 0 {
			u.C.Rect(u.x0(), y, u.innerW(), rh-4, t.BgAlt)
		}
		u.C.Label("sansSemi", 26, r.label, u.x0()+12, y+8, t.Bone)
		u.C.Label("sans", 22, u.C.Fit("sans", 22, r.value, u.innerW()-40), u.x0()+12, y+40, t.Dim)
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(rh), r.id)
		y += rh
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}, {"go:notices||", "NOTICES"}, {"go:walls||", "WALLS"}})
}

func onOff(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func (u *UI) themes() {
	y := u.y0() + 12
	y = u.section(y, "THEMES", "ASSETS CHANGE, NOT ONLY THE GROUND")
	for _, th := range render.Themes() {
		h := 150.0
		if y+h > u.y1() {
			break
		}
		u.C.Rect(u.x0(), y, 18, h-8, th.Oxide)
		u.C.Rect(u.x0()+18, y, u.innerW()-18, h-8, th.Bg)
		u.C.Rect(u.x0()+36, y+20, u.innerW()-70, 46, th.Plate)
		u.C.Label("sansBold", 24, th.Name, u.x0()+52, y+30, th.PlateFg)
		u.C.Label("sans", 20, th.Kicker, u.x0()+36, y+80, th.Bone)
		if th.ID == u.A.State.Theme {
			u.C.LabelRight("sansSemi", 18, "ACTIVE", u.x1()-16, y+30, th.Oxide)
		}
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(h), "theme:"+th.ID)
		y += h
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}, {"go:settings||", "SYSTEM"}, {"go:walls||", "WALLS"}})
}

func (u *UI) notices() {
	t := u.C.Theme
	y := u.y0() + 10
	u.C.Label("sansBold", 32, "NOTICE FORMS", u.x0(), y, t.Bone)
	y += 42
	u.C.Label("sans", 20, "SPECIMENS. NOT LIVE ALERTS. NOTHING HERE WAS RECEIVED FROM A NETWORK.", u.x0(), y, t.Dim)
	y += 36
	specs := []struct{ kind, head, body string }{
		{"info", "INFORMATION", "ARCHIVAL DATABASE IS LOCAL. " + fmt.Sprintf("%d RECORDS INDEXED.", u.A.DB.Count(""))},
		{"notice", "NOTICE", "NO EPUB HAS BEEN INDEXED. THE KINDLE COPY REMAINS THE READING SOURCE."},
		{"warning", "WARNING", "CONTAINMENT LINES MARKED DOC COME FROM THE FACILITY DOSSIER, NOT FROM INFERENCE."},
		{"restricted", "RESTRICTED", "DISPLAY CLEARANCE REDACTS FICTIONAL PERSONNEL ONLY."},
		{"emergency", "EMERGENCY", "THIS BAND IS A FORM SPECIMEN. THERE IS NO SITE ALERT."},
	}
	if !u.A.State.Notices {
		u.C.Rect(u.x0(), y, u.innerW(), 70, t.Plate)
		u.C.Label("sansSemi", 24, "EXERCISE NOTICES ARE OFF", u.x0()+16, y+20, t.PlateFg)
		y += 84
	}
	for _, s := range specs {
		if y > u.y1()-100 {
			break
		}
		y = u.notice(y, s.kind, s.head, s.body)
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"opt:notices", "TOGGLE"}, {"nav:home", "INDEX"}, {"go:settings||", "SYSTEM"}})
}

func (u *UI) notice(y float64, kind, head, body string) float64 {
	t := u.C.Theme
	h := 118.0
	switch kind {
	case "warning":
		u.C.Rect(u.x0(), y, u.innerW(), h, t.Plate)
		u.C.Tracked("sansSemi", 18, head, u.x0()+16, y+14, 1.6, t.PlateFg)
		u.C.Paragraph("sans", 22, 28, body, u.x0()+16, y+48, u.innerW()-32, t.PlateFg, 2)
	case "emergency":
		u.C.Rect(u.x0(), y, u.innerW(), h, t.Oxide)
		u.C.Tracked("sansBold", 20, head, u.x0()+16, y+14, 1.8, t.Ink)
		u.C.Paragraph("sans", 22, 28, body, u.x0()+16, y+50, u.innerW()-32, t.Ink, 2)
	case "restricted":
		u.C.Rect(u.x0(), y, u.innerW(), h, t.BgAlt)
		u.C.Hatch(u.x0(), y, 70, h, 8, t.Line)
		u.C.Tracked("sansSemi", 18, head, u.x0()+86, y+14, 1.6, t.Bone)
		u.C.Paragraph("sans", 22, 28, body, u.x0()+86, y+48, u.innerW()-110, t.Bone2, 2)
	default:
		u.C.Rect(u.x0(), y, 14, h, t.Bone)
		u.C.Rect(u.x0()+14, y, u.innerW()-14, h, t.BgAlt)
		u.C.Tracked("sansSemi", 18, head, u.x0()+32, y+14, 1.6, t.Oxide)
		u.C.Paragraph("sans", 22, 28, body, u.x0()+32, y+48, u.innerW()-50, t.Bone, 2)
	}
	return y + h + 12
}

func (u *UI) classes() {
	t := u.C.Theme
	defs := []struct {
		class, text, mark string
		emergency         bool
	}{
		{"Safe", "Understood well enough to contain reliably, without extraordinary resources. Not a measure of how harmless it is.", "", false},
		{"Euclid", "Not understood well enough, or containment is unpredictable or resource-heavy. Not a middle rank of danger.", "", false},
		{"Keter", "Difficult to contain consistently or reliably. The class is about containment, not about lethality.", "", false},
		{"Thaumiel", "Used by the Foundation to contain or counteract other anomalies.", "", false},
		{"Apollyon", "Cannot be contained, and is associated with an inevitable end-of-world scenario. Used rarely.", "", false},
		{"Archon", "Could be contained, but should not be, because containment would be worse.", "", false},
		{"Neutralized", "No longer anomalous, whether or not anyone intended that.", "", false},
		{"Explained", "Accounted for by mainstream science, or so widely understood that it is no longer treated as anomalous.", "", false},
		{"Pending", "Not yet classified.", "", false},
		{"Decommissioned", "Removed from the active database by an administrative process. Not a containment class.", "", false},
		{"Esoteric", "An article-specific class. This terminal does not invent a universal meaning for it.", "", false},
		{"Maksur", "A nonstandard class on the same chart. This terminal does not invent a containment meaning for it.", "", false},
		{"Unclassified", "No standard class tag was present in the local extract.", "", false},
		{"Keter escaped", "An emergency example. It is not an object class and it is not stamped on a file.", "emerg:keter-escaped", true},
		{"Thaumiel failed", "An emergency example. It stays on this sheet.", "emerg:thaumiel-failed", true},
		{"Abandon all hope", "An emergency example. Blood, not a brush.", "emerg:abandon-hope", true},
	}
	y := u.y0() + 8
	y = u.section(y, "OBJECT CLASSES", "PARAPHRASE OF THE WIKI GUIDE")
	row := 118.0
	n := int((u.y1() - y) / row)
	if n < 1 {
		n = 1
	}
	page, pages, from, to := u.A.pageClamp(len(defs), n)
	u.C.LabelRight("mono", 18, fmt.Sprintf("%d / %d", page+1, pages), u.x1(), y-36, t.PlateFg)
	cream := color.NRGBA{244, 239, 228, 255}
	ink := color.NRGBA{16, 16, 16, 255}
	drewEmergency := false
	for _, d := range defs[from:to] {
		if d.emergency {
			drewEmergency = true
			u.C.Rect(u.x0(), y, u.innerW(), row-8, ink)
			u.C.Rect(u.x0()+12, y+10, 86, 86, ink)
			u.C.Mark(d.mark, u.x0()+12, y+10, 86)
			u.C.Label("display", 28, strings.ToUpper(d.class), u.x0()+112, y+14, cream)
			u.C.Paragraph("sans", 20, 26, d.text, u.x0()+112, y+52, u.innerW()-140, cream, 2)
			y += row
			continue
		}
		u.C.Rect(u.x0(), y, u.innerW(), row-8, t.BgAlt)
		u.C.Mark(classKey(d.class), u.x0()+12, y+14, 78)
		u.C.Label("display", 32, strings.ToUpper(d.class), u.x0()+108, y+12, t.Bone)
		count := 0
		if d.class == "Unclassified" {
			count = len(u.A.DB.SCPs("Unclassified", ""))
		} else {
			count = len(u.A.DB.SCPs(d.class, ""))
		}
		u.C.LabelRight("mono", 20, fmt.Sprintf("%d", count), u.x1()-12, y+16, t.Dim)
		u.C.Paragraph("sans", 20, 26, d.text, u.x0()+108, y+48, u.innerW()-130, t.Bone2, 2)
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(row), "go:browse|scp|"+d.class)
		y += row
	}
	if drewEmergency && y+28 < u.y1() {
		u.C.Label("sans", 18, "Thought by /u/BitOfBandito and refined by /u/tengufdi.", u.x0()+8, y+4, t.Dim)
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"page:prev", "PREV"}, {"page:next", "NEXT"}, {"nav:home", "INDEX"}})
}

func (u *UI) archives() {
	t := u.C.Theme
	y := u.y0() + 12
	u.C.Rect(u.x0(), y, u.innerW(), 120, t.Plate)
	u.C.Tracked("sansSemi", 18, "READING SOURCE", u.x0()+16, y+16, 1.6, t.PlateFg)
	u.C.Paragraph("sans", 24, 32, "Open a record to read the full article. NEXT turns the page. An EPUB on the Kindle is optional and is never required to read the file.", u.x0()+16, y+48, u.innerW()-32, t.PlateFg, 2)
	y += 136
	rows := []struct{ label, id string }{
		{fmt.Sprintf("SCP RECORDS    %d", u.A.DB.Count("scp")), "go:browse|scp|"},
		{fmt.Sprintf("TALES    %d", u.A.DB.Count("tale")), "go:browse|tale|"},
		{fmt.Sprintf("INCIDENTS LISTED ON DOSSIERS    %d", u.A.DB.Count("incident")), "go:browse|incident|"},
		{fmt.Sprintf("HUBS    %d", u.A.DB.Count("hub")), "go:browse|hub|"},
		{fmt.Sprintf("SUPPLEMENTS AND LOGS    %d", u.A.DB.Count("document")), "go:browse|document|"},
		{"MARKED RECORDS", "go:browse|scp|marked"},
		{"READING HISTORY", "go:browse|scp|history"},
	}
	if u.A.State.EPUB == "" {
		rows = append(rows, struct{ label, id string }{"EPUB NOT INDEXED — KINDLE LIBRARY UNCHANGED", "go:settings||"})
	} else {
		rows = append(rows, struct{ label, id string }{"EPUB  " + u.A.State.EPUB, "go:settings||"})
	}
	rh := 78.0
	for _, r := range rows {
		if y+rh > u.y1() {
			break
		}
		u.C.Rect(u.x0(), y, u.innerW(), rh-6, t.BgAlt)
		u.C.Label("sansSemi", 26, u.C.Fit("sansSemi", 26, r.label, u.innerW()-30), u.x0()+16, y+22, t.Bone)
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(rh), r.id)
		y += rh
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}, {"go:search||", "SEARCH"}, {"go:browse|tale|", "TALES"}})
}

func (u *UI) research() {
	t := u.C.Theme
	y := u.y0() + 12
	u.C.Rect(u.x0(), y, u.innerW(), 88, t.Plate)
	u.C.Label("sansBold", 36, "RESEARCH TERMINAL", u.x0()+16, y+24, t.PlateFg)
	y += 104
	rows := []struct{ k, v, id string }{
		{"PHOTOGRAPHS", fmt.Sprintf("%d OF %d FILES", photoCount(), u.A.DB.Count("scp")), "go:photo||"},
		{"GROUPS OF INTEREST", fmt.Sprintf("%d", u.A.DB.Count("org")), "go:browse|org|"},
		{"GOI ARTICLES", fmt.Sprintf("%d", u.A.DB.Count("goi-article")), "go:browse|goi-article|"},
		{"MOBILE TASK FORCES", fmt.Sprintf("%d", u.A.DB.Count("mtf")), "go:browse|mtf|"},
		{"FIELD CODES", "FORTY MARKS FROM THE PUBLISHED CHART", "go:fields||"},
		{"HUBS AND CANONS", fmt.Sprintf("%d", u.A.DB.Count("hub")), "go:browse|hub|"},
		{"SCP-001 PROPOSALS", fmt.Sprintf("%d", u.A.DB.Count("proposal")), "go:browse|proposal|"},
		{"DEPARTMENTS", fmt.Sprintf("%d", u.A.DB.Count("department")), "go:browse|department|"},
		{"GLOBAL SEARCH", "DESIGNATION, NAME, SITE, TAG", "go:search||"},
	}
	rh := 96.0
	for i, r := range rows {
		if y+rh > u.y1() {
			break
		}
		bg := t.Bg
		if i%2 == 0 {
			bg = t.BgAlt
		}
		u.C.Rect(u.x0(), y, u.innerW(), rh-8, bg)
		u.C.Label("sansSemi", 28, r.k, u.x0()+16, y+12, t.Bone)
		u.C.Label("sans", 22, r.v, u.x0()+16, y+50, t.Dim)
		if r.id == "go:browse|mtf|" {
			u.C.Mark("mtf:mtf-alpha-1", u.x1()-268, y+10, 68)
			u.C.Mark("mtf:mtf-epsilon-11", u.x1()-184, y+10, 68)
			u.C.Mark("mtf:mtf-nu-7", u.x1()-100, y+10, 68)
		}
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(rh), r.id)
		y += rh
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}, {"go:search||", "SEARCH"}, {"go:browse|mtf|", "MTF"}})
}

func (u *UI) profile() {
	t := u.C.Theme
	y := u.y0() + 16
	u.C.Rect(u.x0(), y, u.innerW(), 200, t.Plate)
	u.C.Tracked("sansSemi", 18, "LOCAL OPERATOR", u.x0()+20, y+20, 1.6, t.PlateFg)
	u.C.Label("sansBold", 40, u.C.Fit("sansBold", 40, u.A.State.Profile.Name, u.innerW()-40), u.x0()+20, y+60, t.PlateFg)
	u.C.Label("sans", 24, "This name is a label on the device. It is not a canonical personnel file.", u.x0()+20, y+120, t.Ink2)
	y += 220
	u.C.Label("sansSemi", 22, "DISPLAY CLEARANCE", u.x0(), y, t.Dim)
	y += 36
	for i := 0; i <= 5; i++ {
		h := 64.0
		bg := t.BgAlt
		fg := t.Bone
		if i == u.A.State.Clearance && !u.A.State.O5 {
			bg = t.Plate
			fg = t.PlateFg
		}
		u.C.Rect(u.x0(), y, u.innerW(), h-6, bg)
		u.C.Label("sansSemi", 24, clearanceLong(i, false), u.x0()+16, y+16, fg)
		u.C.Hit(int(u.x0()), int(y), int(u.innerW()), int(h), fmt.Sprintf("clearance:%d", i))
		y += h
		if y > u.y1()-20 {
			break
		}
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"opt:filter", "FILTER"}, {"opt:o5", "O5"}, {"nav:home", "INDEX"}})
}

func wallpaperNames() []string { return render.WallpaperNames() }

func (a *App) wallImage(name string, w, h int) *image.RGBA {
	if a.Walls == nil {
		a.Walls = map[string]*image.RGBA{}
	}
	key := fmt.Sprintf("%s\x00%s\x00%d\x00%d", name, a.theme().ID, w, h)
	if im, ok := a.Walls[key]; ok {
		return im
	}
	c := render.NewPlain(a.theme())
	render.PaintWallpaper(c, name)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), c.Image(), c.Image().Bounds(), xdraw.Src, nil)
	// Keep flat thumbnail pixels from being mistaken for stock by PressPaper.
	bg, alt := a.theme().Bg, a.theme().BgAlt
	file := color.NRGBA{244, 239, 228, 255}
	for i := 0; i < len(dst.Pix); i += 4 {
		r, g, b := dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2]
		if (r == bg.R && g == bg.G && b == bg.B) ||
			(r == alt.R && g == alt.G && b == alt.B) ||
			(r == file.R && g == file.G && b == file.B) {
			if r > 0 {
				dst.Pix[i] = r - 1
			}
		}
	}
	a.Walls[key] = dst
	a.WallOrder = append(a.WallOrder, key)
	if len(a.WallOrder) > 8 {
		delete(a.Walls, a.WallOrder[0])
		a.WallOrder = a.WallOrder[1:]
	}
	return dst
}

func (u *UI) blitWall(name string, x, y, w, h float64) {
	src := u.A.wallImage(name, int(w), int(h))
	draw.Draw(u.C.Image(), image.Rect(int(x), int(y), int(x+w), int(y+h)), src, image.Point{}, draw.Src)
}

func (u *UI) wallpapers() {
	t := u.C.Theme
	y := u.y0() + 8
	names := wallpaperNames()
	cols := 2
	per := 4
	page, pages, from, to := u.A.pageClamp(len(names), per)
	y = u.section(y, "WALLPAPERS AND SCREENS", pageLabel(page, pages, from, to, len(names)))
	gap := 18.0
	availH := u.y1() - y - 8
	availW := u.innerW()
	cw := (availW - gap) / 2
	ch := cw * float64(render.H) / float64(render.W)
	maxH := (availH - gap) / 2
	if ch > maxH {
		ch = maxH
		cw = ch * float64(render.W) / float64(render.H)
	}
	// Center the grid. A short thumb left a band of empty sheet.
	gridW := cw*2 + gap
	xOff := u.x0() + (availW-gridW)/2
	for i, name := range names[from:to] {
		col := i % cols
		row := i / cols
		x := xOff + float64(col)*(cw+gap)
		yy := y + float64(row)*(ch+gap)
		u.blitWall(name, x, yy, cw, ch)
		u.C.Stroke(x, yy, cw, ch, 2, t.Bone)
		if name == u.A.State.Wallpaper {
			u.C.Rect(x, yy+ch-28, cw, 28, t.Plate)
			u.C.Label("sansSemi", 16, "SELECTED", x+8, yy+ch-24, t.PlateFg)
		}
		u.C.Hit(int(x), int(yy), int(cw), int(ch), "wall:"+name)
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"page:prev", "PREV"}, {"page:next", "NEXT"}, {"nav:home", "INDEX"}})
}

func (u *UI) sleepScreen() {
	name := u.A.View.Arg
	if name == "" {
		name = sleepPlate(u.A.State.Wallpaper, u.A.SleepN)
	}
	render.PaintSleep(u.C, name)
}

func (u *UI) wallpaperFull() {
	render.PaintWallpaper(u.C, u.A.View.Arg)
	u.C.Rect(0, render.H-96, render.W, 96, u.C.Theme.Plate)
	u.C.Label("sansSemi", 26, "SET AS SCREEN", 40, float64(render.H-64), u.C.Theme.PlateFg)
	u.C.Hit(0, render.H-96, render.W/2, 96, "nav:back")
	u.C.LabelRight("sansSemi", 26, "BACK", render.W-40, float64(render.H-64), u.C.Theme.PlateFg)
	u.C.Hit(render.W/2, render.H-96, render.W/2, 96, "nav:back")
}
