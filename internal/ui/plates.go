package ui

// Field codes are the published chart by EJS/toadking07, CC BY-SA 3.0.
// The chart itself says the marks are nonstandard.

var fieldCodes = []struct{ id, label string }{
	{"been-here", "The Foundation has been here"},
	{"unsafe", "Unsafe place"},
	{"distortion", "Space or distance distortion"},
	{"little-girl", "Do not follow the little girl"},
	{"no-contact", "Do not make physical contact"},
	{"other-side", "Danger on the other side"},
	{"rooms-move", "Rooms move, area changes"},
	{"no-eye", "Do not make eye contact"},
	{"hostile", "Hostile being"},
	{"stay-together", "Stay together"},
	{"get-out", "Get out fast"},
	{"safe-rest", "Safe place to rest"},
	{"equipment", "Equipment failure"},
	{"stay-light", "Stay in the light"},
	{"stay-dark", "Stay in the darkness"},
	{"dont-give-up", "Don't give up"},
	{"not-human", "It is not human"},
	{"no-guns", "Guns are no good"},
	{"vanished", "Team member vanished here"},
	{"voices", "Voices heard here"},
	{"no-damage", "Cannot be damaged"},
	{"someone-else", "Someone else is here"},
	{"hostile-env", "Hostile environment"},
	{"no-look-away", "Do not look away"},
	{"killed", "Team member killed"},
	{"contact-lost", "Contact lost with command"},
	{"caution", "Proceed with caution"},
	{"no-trust", "Do not trust them"},
	{"breach", "Breach"},
	{"compromised", "Symbols have been compromised"},
	{"watched", "You are being watched"},
	{"pray", "Pray while shooting"},
	{"alt-reality", "Alternate reality entered"},
	{"left-alone", "Not hostile if left alone"},
	{"no-sleep", "Do not fall asleep here"},
	{"last-seen", "SCP subject last seen here"},
	{"room-clear", "Room clear"},
	{"not-dead", "Does not stay dead"},
	{"stay-quiet", "Stay quiet"},
	{"not-alive", "Do not be taken alive"},
}

func (u *UI) fieldCodes() {
	t := u.C.Theme
	y := u.y0() + 8
	y = u.section(y, "FIELD CODES", "EJS / TOADKING07  ·  CC BY-SA")
	u.C.Paragraph("sans", 18, 24, "Nonstandard marks for when speech fails. Task forces are told to adapt them. This sheet is the published chart, not a Foundation regulation.", u.x0()+8, y+6, u.innerW()-16, t.Bone2, 2)
	y += 62
	cols, rows := 4, 3
	n := cols * rows
	page, pages, from, to := u.A.pageClamp(len(fieldCodes), n)
	u.C.LabelRight("mono", 16, pageLabel(page, pages, from, to, len(fieldCodes)), u.x1(), y-18, t.Dim)
	cw := u.innerW() / float64(cols)
	rh := (u.y1() - y) / float64(rows)
	ink := t.Bone
	for i, f := range fieldCodes[from:to] {
		col := i % cols
		row := i / cols
		x := u.x0() + float64(col)*cw
		yy := y + float64(row)*rh
		u.C.Mark("field:"+f.id, x+(cw-78)/2, yy+4, 78)
		u.C.Paragraph("sans", 16, 20, f.label, x+8, yy+86, cw-16, ink, 3)
	}
	u.bottom([]Btn{{"nav:back", "BACK"}, {"page:-100", "−100"}, {"page:prev", "PREV"}, {"page:next", "NEXT"}, {"page:+100", "+100"}})
}
