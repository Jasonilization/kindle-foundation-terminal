package ui

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"foundation-terminal/internal/render"
)

var councilSource = image.Rect(0, 0, 1024, 569)

type councilSeat struct {
	Number      int
	Roman       string
	Epithet     string
	Description string
	Target      image.Rectangle
	Portrait    image.Rectangle
	NotPictured bool
}

// The epithets and descriptions are static paraphrases of reports in the O5
// Command Dossier. The dossier deliberately contradicts itself; these are not
// statements of a single, universal canon. No network access is used at run time.
var councilMembers = []councilSeat{
	{1, "I", "The Founder", "One dossier report associates this seat with the Foundation's origins and, in some accounts, unusual longevity.", image.Rect(374, 40, 510, 350), image.Rect(365, 35, 550, 569), false},
	{2, "II", "The Gardener", "One dossier report associates this seat with anomalous research, cross-testing standards, and pragmatic containment policy.", image.Rect(573, 0, 765, 175), image.Rect(565, 0, 775, 180), false},
	{3, "III", "The Ghost in the Machine", "One dossier report associates this seat with digital records, information security, and computer-mediated contact.", image.Rect(200, 344, 380, 569), image.Rect(190, 335, 395, 569), false},
	{4, "IV", "The Ambassador", "One dossier report describes a former field agent who conducts diplomatic contact with governments and anomalous groups.", image.Rect(205, 55, 365, 340), image.Rect(195, 55, 380, 340), false},
	{5, "V", "Blackbird", "One dossier report describes a long-serving, publicly visible overseer. Other accounts tie this seat to front organizations and funding.", image.Rect(525, 385, 655, 569), image.Rect(515, 375, 660, 569), false},
	{6, "VI", "Cowboy", "One dossier report associates this seat with Foundation security and, in some accounts, external military liaison work.", image.Rect(600, 180, 760, 445), image.Rect(595, 175, 765, 445), false},
	{7, "VII", "Green", "One dossier report describes work in personnel training, recruitment, and experimental programs, often through intermediaries.", image.Rect(342, 0, 405, 100), image.Rect(335, 0, 405, 190), true},
	{8, "VIII", "The Newbie", "One dossier report describes a former Site Director elevated to the council, later relying heavily on support staff.", image.Rect(105, 105, 235, 340), image.Rect(95, 105, 240, 340), false},
	{9, "IX", "The Outsider", "One dossier report describes recruitment from the public sector and advocacy for research into anomalous phenomena.", image.Rect(0, 200, 115, 420), image.Rect(0, 195, 120, 425), false},
	{10, "X", "The Archivist", "One dossier report assigns this seat custody of records concerning prior timelines and K-class events.", image.Rect(505, 120, 573, 390), image.Rect(495, 115, 645, 390), false},
	{11, "XI", "The Mailman", "One dossier report associates this seat with final decisions on certain Class D termination or transfer orders.", image.Rect(910, 210, 1024, 455), image.Rect(900, 205, 1024, 455), false},
	{12, "XII", "Cyrus", "One dossier report describes this seat as a preserved brain kept available as an advisor.", image.Rect(725, 355, 905, 569), image.Rect(720, 345, 910, 569), false},
	{13, "XIII", "The Tiebreaker", "Some dossier reports treat this seat as a rotating tiebreaking vote rather than a separate person.", image.Rect(770, 100, 910, 355), image.Rect(765, 95, 915, 355), false},
}

func councilMember(number int) (councilSeat, bool) {
	if number < 1 || number > len(councilMembers) {
		return councilSeat{}, false
	}
	return councilMembers[number-1], true
}

func councilMemberNumber(arg string) int {
	n, err := strconv.Atoi(arg)
	if err != nil {
		return 0
	}
	if _, ok := councilMember(n); !ok {
		return 0
	}
	return n
}

func fittedCouncilRect(source, fitted image.Rectangle) image.Rectangle {
	if source.Empty() || fitted.Empty() || councilSource.Empty() {
		return image.Rectangle{}
	}
	sx := float64(fitted.Dx()) / float64(councilSource.Dx())
	sy := float64(fitted.Dy()) / float64(councilSource.Dy())
	return image.Rect(
		fitted.Min.X+int(float64(source.Min.X-councilSource.Min.X)*sx),
		fitted.Min.Y+int(float64(source.Min.Y-councilSource.Min.Y)*sy),
		fitted.Min.X+int(float64(source.Max.X-councilSource.Min.X)*sx),
		fitted.Min.Y+int(float64(source.Max.Y-councilSource.Min.Y)*sy),
	)
}

func (u *UI) council() {
	t := u.C.Theme
	y := u.y0() + 8
	if !u.A.State.O5 {
		y = u.section(y, "COUNCIL", "CLOSED")
		u.C.Paragraph("serif", 28, 38, "The council plate is drawn only while the O5 interface is on. Turn it on from System. Names of the seats are not stored here.", u.x0()+8, y+20, u.innerW()-16, t.Bone, 5)
		u.bottom([]Btn{{"nav:back", "BACK"}, {"go:settings||", "SYSTEM"}, {"nav:home", "INDEX"}})
		return
	}

	y = u.section(y, "O5 COUNCIL", "13 SEATS · DOSSIER INDEX")
	u.C.Paragraph("sans", 20, 26, "Select a seat on the complete council plate or in the index below. Reports are contradictory and canon-dependent.", u.x0()+8, y+12, u.innerW()-16, t.Bone2, 2)
	y += 62
	plateBox := image.Rect(int(u.x0()), int(y), int(u.x1()), int(y+650))
	fitted := render.FitRect(councilSource, plateBox)
	u.C.Rect(u.x0(), y, u.innerW(), 650, t.Plate)
	u.C.MarkFit("o5:banner", u.x0(), y, u.innerW(), 650)
	u.C.Stroke(u.x0(), y, u.innerW(), 650, 2, t.Line)
	for _, member := range councilMembers {
		if member.NotPictured {
			continue
		}
		target := fittedCouncilRect(member.Target, fitted)
		u.C.Hit(target.Min.X, target.Min.Y, target.Dx(), target.Dy(), fmt.Sprintf("council:%d", member.Number))
	}
	y += 664
	u.C.Tracked("sansSemi", 17, "O5-7 IS INTENTIONALLY ABSENT FROM THE SOURCE PLATE; ITS DOSSIER REMAINS INDEXED", u.x0()+8, y, 0.5, t.Dim)
	y += 32
	y = u.section(y, "SEAT INDEX", "SELECT A DESIGNATION")

	cols := 7
	cw := u.innerW() / float64(cols)
	rh := 82.0
	for i, member := range councilMembers {
		row, col := i/cols, i%cols
		offset := 0.0
		if row == 1 {
			offset = cw / 2
		}
		x := u.x0() + offset + float64(col)*cw
		yy := y + float64(row)*(rh+8)
		u.C.Rect(x+3, yy, cw-6, rh, t.BgAlt)
		u.C.Stroke(x+3, yy, cw-6, rh, 1, t.Line2)
		u.C.Label("monoBold", 23, fmt.Sprintf("O5-%d", member.Number), x+14, yy+10, t.Bone)
		u.C.Label("sansSemi", 14, u.C.Fit("sansSemi", 14, strings.ToUpper(member.Epithet), cw-28), x+14, yy+45, t.Dim)
		u.C.Hit(int(x+3), int(yy), int(cw-6), int(rh), fmt.Sprintf("council:%d", member.Number))
	}
	u.C.Paragraph("sans", 18, 24, "Source: O5 Command Dossier. Epithets are common report labels, not universal identities. The original SunnyClockwork plate omits O5-7.", u.x0()+8, y+184, u.innerW()-16, t.Dim, 2)
	u.bottom([]Btn{{"nav:back", "BACK"}, {"go:fields||", "FIELD CODES"}, {"nav:home", "INDEX"}})
}

func (u *UI) councilMemberView() {
	t := u.C.Theme
	n := councilMemberNumber(u.A.View.Arg)
	member, ok := councilMember(n)
	if !ok || !u.A.State.O5 {
		u.council()
		return
	}
	y := u.y0() + 8
	y = u.section(y, "COUNCIL MEMBER", fmt.Sprintf("SEAT %02d / 13", n))
	y += 16
	portraitH := 920.0
	portraitW := 590.0
	u.C.Rect(u.x0(), y, portraitW, portraitH, t.Plate)
	if !member.NotPictured {
		u.C.MarkCropFit("o5:banner", member.Portrait, u.x0(), y, portraitW, portraitH)
	}
	u.C.Stroke(u.x0(), y, portraitW, portraitH, 2, t.Line)
	if member.NotPictured {
		u.C.Label("display", 170, member.Roman, u.x0()+205, y+270, t.Bone2)
		u.C.Tracked("sansSemi", 20, "SEAT NOT PICTURED", u.x0()+151, y+480, 1.2, t.Dim)
	}

	textX := u.x0() + portraitW + 38
	textW := u.x1() - textX
	u.C.Tracked("sansSemi", 18, "DESIGNATION", textX, y+8, 1.5, t.Dim)
	u.C.Label("sansBold", 58, fmt.Sprintf("O5-%d", n), textX, y+42, t.Bone)
	u.C.Label("sansBold", 36, u.C.Fit("sansBold", 36, strings.ToUpper(member.Epithet), textW), textX, y+126, t.Bone)
	u.C.DoubleRule(textX, y+190, textW, t.Line)
	u.C.Tracked("sansSemi", 17, "RESPONSIBLE REPORT SUMMARY", textX, y+214, 1.1, t.Dim)
	u.C.Paragraph("serif", 26, 36, member.Description, textX, y+252, textW, t.Bone2, 6)

	warningY := y + 520
	u.C.Rect(textX, warningY, textW, 250, t.BgAlt)
	u.C.Stroke(textX, warningY, textW, 250, 2, t.Line)
	u.C.Tracked("sansSemi", 18, "CANON-DEPENDENT WARNING", textX+18, warningY+18, 1.0, t.Bone)
	u.C.Paragraph("sans", 21, 29, "The O5 Command Dossier presents contradictory reports. This epithet and role are one account, not universal canon; identities and even the Council's existence are disputed.", textX+18, warningY+58, textW-36, t.Bone2, 6)
	if member.NotPictured {
		u.C.Paragraph("sans", 18, 24, "Art note: the source council plate intentionally omits O5-7. The numeral above is a seat marker, not a pictured portrait.", textX+18, warningY+196, textW-36, t.Dim, 2)
	}

	y += portraitH + 30
	y = u.section(y, "DOSSIER CONTEXT", "STATIC REFERENCE")
	u.C.Paragraph("serif", 23, 32, "The dossier collects mutually incompatible accounts and warns that disinformation may be part of the record. This terminal keeps a short offline paraphrase so the artwork is never treated as identification.", u.x0()+8, y+16, u.innerW()-16, t.Bone2, 4)
	u.C.Label("mono", 17, "scp-wiki.wikidot.com/o5-command-dossier", u.x0()+8, y+154, t.Dim)
	u.bottom([]Btn{
		{"nav:back", "BACK"},
		{"council:prev", "PREV"},
		{"go:council||", "COUNCIL"},
		{"council:next", "NEXT"},
		{"nav:home", "INDEX"},
	})
}
