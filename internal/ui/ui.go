package ui

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"foundation-terminal/internal/device"
	"foundation-terminal/internal/model"
	"foundation-terminal/internal/render"
	"foundation-terminal/internal/state"
)

const (
	statusH = 62
	bottomH = 96
	padL    = 32
	padR    = 24
)

type View struct {
	Name   string
	Arg    string
	Kind   string
	Tab    int
	Page   int
	Filter string
	Query  string
	Extra  string
}

type Btn struct {
	ID    string
	Label string
}

type App struct {
	DB       *model.Archive
	State    *state.State
	View     View
	Back     []View
	Fwd      []View
	Boot     int
	Unlocked bool
	Pin      string
	Pin2     string
	NameBuf  string
	RecCode  string
	Stage    int
	Query    string
	Keys     bool
	Now      time.Time
	Battery  int
	// Panel is the screen the interface is fitted to. Zero is the design
	// panel, which is the Paperwhite 11 and needs no fit.
	Panel device.Panel
	// OnDevice is true when powerd and the real panel exist, so frontlight
	// writes go to lipc instead of being dropped on the desktop preview.
	OnDevice bool
	// The frontlight the device already had, before the rail is first used.
	DeviceLight  int
	DeviceWarmth int
	Quit         bool
	Msg          string
	Fast         bool // opening frame: skip the paper mill so the first page appears
	Busy         bool // a case file, a photograph, or a search is opening for the first time
	Partial      bool // a digit, a page turn, or a sidebar step: no flash and no emblem
	Side         bool // a page or a link inside a case file: sidebar mark, never the full emblem
	Hits         []render.Hot
	Shift        bool
	Walls        map[string]*image.RGBA
	WallOrder    []string
	Shown        map[string]bool
	Resume       View // the terminal page under the sleep plate
	SleepN       int
	canvas       *render.Canvas
}

type UI struct {
	A *App
	C *render.Canvas
}

func New(db *model.Archive, st *state.State) *App {
	return &App{
		DB: db, State: st, Now: time.Now(), Battery: device.BatteryUnknown,
		View: View{Name: "boot"}, Keys: true,
	}
}

func (a *App) theme() render.Theme {
	t := render.ByID(a.State.Theme)
	if a.State.O5 {
		t = render.O5()
	}
	if a.State.SiteKicker != "" && t.ID == "terminal" {
		t.Kicker = a.State.SiteKicker + "  ·  ARCHIVAL TERMINAL"
	}
	return t
}

func (a *App) reduced() bool { return a.State.Motion == "reduced" }

func (a *App) Render() *image.RGBA {
	if a.Now.IsZero() {
		a.Now = time.Now()
	}
	c := a.canvas
	if c == nil {
		c = render.New(a.theme())
		a.canvas = c
	} else {
		c.Reset(a.theme())
	}
	u := &UI{A: a, C: c}
	a.paint(u)
	a.Hits = append(a.Hits[:0], c.Hot...)
	// Page turns and tabs reuse the same stock. Milling and pressing a new
	// panel-sized sheet for every page was the main source of reading latency.
	// PIN and keyboard feedback skip the full-panel paper pass altogether: the
	// flat terminal styling remains, but a digit never walks two million pixels.
	if !a.Fast && !a.typing() && a.View.Name != "wall" && a.View.Name != "sleep" {
		wear := 0
		if a.View.Name == "entity" {
			wear = 1
		}
		c.PressPaper(paperSeed(a.View), wear)
	}
	return c.Image()
}

func paperSeed(v View) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(v.Name))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(v.Arg))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(v.Kind))
	if v.Extra != "" {
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(v.Extra))
	}
	return int64(h.Sum64())
}

func (a *App) typing() bool {
	return a.View.Name == "setup" || a.View.Name == "auth" || a.View.Name == "scp-lookup" || a.Keys
}

// FullRefresh is the slow flashing update. Typing, page turns, tabs,
// filters, and sidebar steps stay on GL16. Opening a different record
// from the index flashes once.
func (a *App) FullRefresh(first bool, previous string) bool {
	if a.Partial || a.typing() || a.State.Refresh == "partial" {
		return false
	}
	if first {
		return true
	}
	return previous != a.View.Name+"\n"+a.View.Arg+"\n"+strconv.Itoa(a.View.Tab)
}

// partialAction is a tap that has to come back at once. It is not a load.
func partialAction(id string) bool {
	switch id {
	case "page:next", "page:prev", "page:+100", "page:-100",
		"scp:prev", "scp:next", "scp:-100", "scp:+100",
		"council:prev", "council:next", "keys:toggle", "mark":
		return true
	}
	switch {
	case strings.HasPrefix(id, "pin:"),
		strings.HasPrefix(id, "name:"),
		strings.HasPrefix(id, "tab:"),
		strings.HasPrefix(id, "filter:"),
		strings.HasPrefix(id, "setpage:"),
		strings.HasPrefix(id, "reveal:"):
		return true
	case strings.HasPrefix(id, "key:") && id != "key:ok",
		strings.HasPrefix(id, "scpnum:") && id != "scpnum:ok":
		return true
	}
	return false
}

// inCaseNav is a page turn or a link tap while a case file is already open.
func inCaseNav(id string) bool {
	switch id {
	case "page:next", "page:prev", "page:+100", "page:-100":
		return true
	}
	return strings.HasPrefix(id, "tab:") || strings.HasPrefix(id, "open:")
}

// SidePlate is the small reading-column mark on the device. Page turns are
// already on the panel, so they do not get a second paint. A link to a file
// that has not been wrapped yet does.
func (a *App) SidePlate() bool {
	if !a.Side || a.Partial || a.View.Name != "entity" {
		return false
	}
	return !articleCached(a.View.Arg)
}

// Tap reports whether the finger landed on a control. A miss does not
// rebuild the page.
func (a *App) Tap(x, y int) bool {
	if a.Now.IsZero() {
		a.Now = time.Now()
	}
	var id string
	if len(a.Hits) > 0 {
		id = render.HitTest(a.Hits, x, y)
	} else {
		c := render.New(a.theme())
		u := &UI{A: a, C: c}
		a.paint(u)
		id = c.HitAt(x, y)
	}
	if id == "" {
		return false
	}
	a.Do(id)
	return true
}

// HardwareKey is a gpio or power-key event. A press sleeps on the plates
// Jason sent. A second press returns to the same terminal page.
func (a *App) HardwareKey(code uint16, value int32) bool {
	if value != 1 || !device.IsSleepKey(code) {
		return false
	}
	a.Busy = false
	a.Side = false
	a.Partial = false
	a.toggleSleep()
	return true
}

func (a *App) toggleSleep() {
	if a.View.Name == "sleep" {
		if a.Resume.Name != "" {
			a.View = a.Resume
		} else if a.Unlocked {
			a.View = View{Name: "home"}
		} else {
			a.View = View{Name: "boot"}
		}
		a.Resume = View{}
		return
	}
	a.Resume = a.View
	a.SleepN++
	a.View = View{Name: "sleep", Arg: sleepPlate(a.State.Wallpaper, a.SleepN)}
}

func sleepPlate(selected string, n int) string {
	// The ebook covers are full panel plates too. Selecting one uses that cover
	// directly; the previous generated-wallpaper behaviour remains unchanged.
	if strings.HasPrefix(selected, "ebook-") {
		return selected
	}
	sent := []string{"banner", "redact", "redact-b", "redact-c"}
	for _, s := range sent {
		if selected == s {
			return s
		}
	}
	if n < 1 {
		n = 1
	}
	return sent[(n-1)%len(sent)]
}

func (a *App) paint(u *UI) {
	switch a.View.Name {
	case "boot":
		u.boot()
	case "auth", "setup":
		u.auth()
	case "wall":
		u.wallpaperFull()
	case "photo":
		u.photo()
	case "sleep":
		u.sleepScreen()
	default:
		u.status()
		switch a.View.Name {
		case "home":
			u.home()
		case "browse":
			u.browse()
		case "entity":
			u.entity()
		case "search":
			u.search()
		case "scp-lookup":
			u.scpLookup()
		case "settings":
			u.settings()
		case "themes":
			u.themes()
		case "notices":
			u.notices()
		case "walls":
			u.wallpapers()
		case "classes":
			u.classes()
		case "archives":
			u.archives()
		case "research":
			u.research()
		case "fields":
			u.fieldCodes()
		case "council":
			u.council()
		case "council-member":
			u.councilMemberView()
		case "profile":
			u.profile()
		default:
			u.home()
		}
	}
}

func (a *App) push() {
	if a.View.Name == "" || a.View.Name == "boot" || a.View.Name == "auth" || a.View.Name == "setup" {
		return
	}
	a.Back = append(a.Back, a.View)
	if len(a.Back) > 48 {
		a.Back = a.Back[len(a.Back)-48:]
	}
	a.Fwd = nil
}

func (a *App) Do(id string) {
	if id == "" {
		return
	}
	reading := a.View.Name == "entity"
	a.Partial = partialAction(id)
	a.Busy = false
	a.Side = reading && inCaseNav(id)
	switch {
	case id == "nav:back":
		if len(a.Back) == 0 {
			if a.View.Name != "home" && a.View.Name != "boot" {
				a.View = View{Name: "home"}
			}
			return
		}
		a.Fwd = append(a.Fwd, a.View)
		a.View = a.Back[len(a.Back)-1]
		a.Back = a.Back[:len(a.Back)-1]
	case id == "nav:fwd":
		if len(a.Fwd) == 0 {
			return
		}
		a.Back = append(a.Back, a.View)
		a.View = a.Fwd[len(a.Fwd)-1]
		a.Fwd = a.Fwd[:len(a.Fwd)-1]
	case id == "nav:home":
		a.push()
		a.View = View{Name: "home"}
	case id == "nav:exit":
		a.View = View{Name: "boot", Extra: "exit"}
	case id == "nav:leave":
		a.Quit = true
	case id == "boot:next":
		if a.View.Extra == "exit" {
			a.View = View{Name: "home"}
			return
		}
		last := 4
		if a.reduced() {
			last = 1
		}
		if a.Boot >= last {
			a.Enter()
			return
		}
		a.Boot++
		if a.reduced() {
			a.Boot = last
		}
	case id == "boot:skip":
		a.Enter()
	case id == "photo:sheet":
		if a.View.Name != "photo" {
			return
		}
		if a.View.Tab == 1 {
			a.View.Tab = 0
			a.View.Page = a.View.Page * 4
		} else {
			a.View.Tab = 1
			if a.View.Page < 0 {
				a.View.Page = 0
			}
			a.View.Page = a.View.Page / 4
		}
	case strings.HasPrefix(id, "photo:"):
		des := strings.TrimPrefix(id, "photo:")
		if des == "" || !hasPhoto(des) {
			return
		}
		if a.View.Name != "photo" {
			a.push()
		}
		a.View = View{Name: "photo", Page: photoIndex(des)}
		if !photoReady(des) {
			a.Busy = true
		}
	case strings.HasPrefix(id, "reveal:"):
		nid := strings.TrimPrefix(id, "reveal:")
		if a.Shown == nil {
			a.Shown = map[string]bool{}
		}
		a.Shown[nid] = !a.Shown[nid]
	case strings.HasPrefix(id, "open:"):
		nid := strings.TrimPrefix(id, "open:")
		if nid == "" || a.DB.Get(nid) == nil {
			return
		}
		a.push()
		v := View{Name: "entity", Arg: nid}
		if e := a.DB.Get(nid); e != nil && e.Type == "site" {
			v.Tab = 2
		}
		if e := a.DB.Get(nid); e != nil && (e.Type == "scp" || e.Type == "proposal") && !articleCached(nid) && !reading {
			a.Busy = true
		}
		if a.Shown != nil {
			a.Shown[nid] = false
		}
		a.View = v
		a.State.Remember(nid, v.Tab, 0)
	case strings.HasPrefix(id, "tab:"):
		fmt.Sscanf(id, "tab:%d", &a.View.Tab)
		a.View.Page = 0
	case id == "page:next":
		a.View.Page++
	case id == "page:prev":
		if a.View.Page > 0 {
			a.View.Page--
		}
	case id == "page:+100" || id == "page:-100":
		delta := 100
		if id == "page:-100" {
			delta = -100
		}
		size := 10
		switch a.View.Name {
		case "photo":
			size = 1
			if a.View.Tab == 1 {
				size = 4
			}
		case "fields":
			size = 12
		}
		step := delta / size
		if step == 0 {
			if delta < 0 {
				step = -1
			} else {
				step = 1
			}
		}
		a.View.Page += step
		if a.View.Page < 0 {
			a.View.Page = 0
		}
	case id == "scp:prev":
		a.stepSCP(-1)
	case id == "scp:next":
		a.stepSCP(1)
	case id == "scp:-100":
		a.stepSCP(-100)
	case id == "scp:+100":
		a.stepSCP(100)
	case id == "council:prev" || id == "council:next":
		if a.View.Name != "council-member" || !a.State.O5 {
			return
		}
		n := councilMemberNumber(a.View.Arg)
		if n == 0 {
			return
		}
		delta := 1
		if id == "council:prev" {
			delta = -1
		}
		n = (n-1+delta+len(councilMembers))%len(councilMembers) + 1
		a.View.Arg = strconv.Itoa(n)
		a.View.Page = 0
	case strings.HasPrefix(id, "council:"):
		n := councilMemberNumber(strings.TrimPrefix(id, "council:"))
		if n == 0 || !a.State.O5 {
			return
		}
		a.push()
		a.View = View{Name: "council-member", Arg: strconv.Itoa(n)}
	case strings.HasPrefix(id, "go:"):
		a.push()
		a.View = parseGo(strings.TrimPrefix(id, "go:"))
		if a.View.Name == "scp-lookup" {
			a.Msg = ""
		}
	case strings.HasPrefix(id, "filter:"):
		a.View.Filter = strings.TrimPrefix(id, "filter:")
		a.View.Page = 0
	case id == "mark":
		if a.View.Name == "entity" {
			a.State.ToggleMark(a.View.Arg)
		}
	case strings.HasPrefix(id, "theme:"):
		a.State.Theme = strings.TrimPrefix(id, "theme:")
		a.State.O5 = a.State.Theme == "o5"
		a.Walls = nil
		a.WallOrder = nil
	case strings.HasPrefix(id, "pin:"):
		a.pinKey(strings.TrimPrefix(id, "pin:"))
	case strings.HasPrefix(id, "name:"):
		a.nameKey(strings.TrimPrefix(id, "name:"))
	case strings.HasPrefix(id, "key:"):
		a.typeKey(strings.TrimPrefix(id, "key:"))
	case strings.HasPrefix(id, "scpnum:"):
		a.scpNumberKey(strings.TrimPrefix(id, "scpnum:"))
	case id == "keys:toggle":
		a.Keys = !a.Keys
	case id == "auth:submit":
		a.submitAuth()
	case strings.HasPrefix(id, "clearance:"):
		fmt.Sscanf(id, "clearance:%d", &a.State.Clearance)
	case id == "opt:motion":
		if a.State.Motion == "reduced" {
			a.State.Motion = "full"
		} else {
			a.State.Motion = "reduced"
		}
	case id == "opt:notices":
		a.State.Notices = !a.State.Notices
	case id == "opt:filter":
		a.State.Filter = !a.State.Filter
	case id == "opt:refresh":
		if a.State.Refresh == "partial" {
			a.State.Refresh = "full"
		} else {
			a.State.Refresh = "partial"
		}
	case id == "opt:o5":
		a.State.O5 = !a.State.O5
		if a.State.O5 {
			a.State.Theme = "o5"
		} else if a.State.Theme == "o5" {
			a.State.Theme = "terminal"
		}
	case strings.HasPrefix(id, "wall:"):
		a.State.Wallpaper = strings.TrimPrefix(id, "wall:")
		a.push()
		a.View = View{Name: "wall", Arg: a.State.Wallpaper}
	case strings.HasPrefix(id, "site:"):
		a.State.SiteKicker = strings.TrimPrefix(id, "site:")
	case strings.HasPrefix(id, "light:"):
		a.adjustLight("intensity", strings.TrimPrefix(id, "light:"))
		a.push()
	case strings.HasPrefix(id, "warmth:"):
		a.adjustLight("warmth", strings.TrimPrefix(id, "warmth:"))
		a.push()
	default:
		if strings.HasPrefix(id, "setpage:") {
			fmt.Sscanf(id, "setpage:%d", &a.View.Page)
		}
	}
}

func parseGo(s string) View {
	// name|kind|filter|arg
	p := strings.Split(s, "|")
	v := View{}
	if len(p) > 0 {
		v.Name = p[0]
	}
	if len(p) > 1 {
		v.Kind = p[1]
	}
	if len(p) > 2 {
		v.Filter = p[2]
	}
	if len(p) > 3 {
		v.Arg = p[3]
	}
	return v
}

// Enter opens setup, the access code, or the index. The device uses this
// as the first screen so launch is not a sequence of blank boot taps.
func (a *App) Enter() {
	if !a.State.SetupDone {
		a.View = View{Name: "setup"}
		a.Stage = 1
		if a.State.Profile.Name == "" {
			a.State.Profile.Name = "LOCAL ARCHIVIST"
		}
		a.RecCode = state.NewRecovery()
		return
	}
	if a.State.HasPIN() && !a.Unlocked {
		a.View = View{Name: "auth"}
		a.Pin = ""
		return
	}
	a.View = View{Name: "home"}
}

func (a *App) pinKey(k string) {
	switch k {
	case "del":
		if a.Pin != "" {
			a.Pin = a.Pin[:len(a.Pin)-1]
		}
	case "ok":
		a.submitAuth()
	default:
		if len(a.Pin) < 8 && len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
			a.Pin += k
		}
	}
}

func (a *App) submitAuth() {
	if a.View.Name == "setup" || !a.State.SetupDone {
		switch a.Stage {
		case 0:
			// Older sessions opened on the name keyboard. The code is the only step.
			a.Stage = 1
			a.Pin = ""
		case 1:
			if len(a.Pin) < 4 {
				a.Msg = "ACCESS CODE NEEDS 4 TO 8 DIGITS"
				return
			}
			a.Pin2 = a.Pin
			a.Pin = ""
			a.Stage = 2
		case 2:
			if a.Pin != a.Pin2 {
				a.Msg = "CODES DID NOT MATCH"
				a.Pin = ""
				a.Stage = 1
				return
			}
			a.State.SetPIN(a.Pin, a.RecCode)
			a.Unlocked = true
			a.Pin = ""
			a.Stage = 3
		case 3:
			a.View = View{Name: "home"}
		}
		return
	}
	if a.State.CheckPIN(a.Pin) || a.State.CheckRecovery(a.Pin) {
		if a.State.CheckRecovery(a.Pin) && !a.State.CheckPIN(a.Pin) {
			a.State.ClearAuth()
			a.State.SetupDone = false
			a.View = View{Name: "setup"}
			a.Stage = 1
			a.RecCode = state.NewRecovery()
			a.Pin = ""
			a.Msg = "RECOVERY ACCEPTED — SET A NEW CODE"
			return
		}
		a.Unlocked = true
		a.Pin = ""
		a.View = View{Name: "home"}
		return
	}
	a.Msg = "ACCESS DENIED"
	a.Pin = ""
}

func (a *App) stepSCP(delta int) {
	if a.DB == nil {
		return
	}
	id := a.DB.StepSCP(a.View.Arg, delta)
	if id == "" || id == a.View.Arg {
		return
	}
	a.View = View{Name: "entity", Arg: id}
	a.State.Remember(id, 0, 0)
}

func (a *App) nameKey(k string) {
	switch k {
	case "del":
		r := []rune(a.NameBuf)
		if len(r) > 0 {
			a.NameBuf = string(r[:len(r)-1])
		}
	case "space":
		a.NameBuf += " "
	default:
		if len(a.NameBuf) < 28 {
			a.NameBuf += strings.ToUpper(k)
		}
	}
}

func (a *App) typeKey(k string) {
	switch k {
	case "del":
		r := []rune(a.Query)
		if len(r) > 0 {
			a.Query = string(r[:len(r)-1])
		}
	case "space":
		a.Query += " "
	case "ok":
		a.Keys = false
		a.View.Query = a.Query
		a.View.Page = 0
		// ENTER opens an exact designation directly. Other queries still use
		// ordinary full-text search; do not auto-open after each digit.
		if a.DB != nil {
			if id := a.DB.Resolve(a.Query); id != "" {
				a.Do("open:" + id)
				return
			}
		}
		if a.View.Name != "search" {
			a.push()
			a.View = View{Name: "search", Query: a.Query}
		}
	case "shift":
		a.Shift = !a.Shift
	default:
		ch := k
		if a.Shift && len(ch) == 1 && ch[0] >= 'a' && ch[0] <= 'z' {
			ch = strings.ToUpper(ch)
			a.Shift = false
		}
		a.Query += ch
		a.View.Query = a.Query
		a.View.Page = 0
	}
}

func (a *App) scpNumberKey(k string) {
	if a.View.Name != "scp-lookup" {
		return
	}
	a.Msg = ""
	switch k {
	case "del":
		r := []rune(a.View.Query)
		if len(r) > 0 {
			a.View.Query = string(r[:len(r)-1])
		}
	case "clear":
		a.View.Query = ""
	case "ok":
		if a.View.Query == "" {
			a.Msg = "ENTER AN SCP NUMBER FIRST."
			return
		}
		id := ""
		if a.DB != nil {
			id = a.DB.Resolve(a.View.Query)
		}
		if id == "" {
			a.Msg = "NO LOCAL RECORD FOR SCP-" + a.View.Query + "."
			return
		}
		a.Keys = false
		a.Do("open:" + id)
		return
	default:
		if len(k) == 1 && k[0] >= '0' && k[0] <= '9' && len(a.View.Query) < 5 {
			a.View.Query += k
		}
	}
	a.View.Page = 0
}

func (u *UI) y0() float64     { return statusH }
func (u *UI) y1() float64     { return render.H - bottomH }
func (u *UI) x0() float64     { return padL }
func (u *UI) x1() float64     { return render.W - padR }
func (u *UI) innerW() float64 { return u.x1() - u.x0() }

// statusLabel names the terminal in the status line. A Kindle the interface is
// not drawn at is named by its panel, so a reader on an unusual device can tell
// what it fitted.
func (a *App) statusLabel() string {
	if a.Panel.W <= 0 || a.Panel.Fitted() {
		return "FT-PW5"
	}
	return "FT-" + a.Panel.String()
}

func (u *UI) status() {
	t := u.C.Theme
	bar, fg := t.Bone, t.Ink
	if !t.Dark {
		bar, fg = t.Bg, t.Bone
	}
	u.C.Rect(0, 0, render.W, statusH, bar)
	u.C.Rect(0, statusH-2, render.W, 2, fg)
	labelX := 28.0
	if u.A.State.O5 {
		u.C.Mark("logo:triangle", 14, 8, 46)
		labelX = 70
	}
	u.C.Tracked("sansSemi", 20, u.A.statusLabel(), labelX, 18, 1.2, fg)
	when := strings.ToUpper(u.A.Now.Format("02 Jan 2006  15:04"))
	u.C.Label("sans", 20, when, 220, 18, fg)
	clr := clearanceName(u.A.State.Clearance, u.A.State.O5)
	right := fmt.Sprintf("%s   %s", clr, batteryPercentLabel(u.A.Battery))
	u.C.LabelRight("sansSemi", 20, right, render.W-24, 18, fg)
}

func batteryPercentLabel(percent int) string {
	if percent < 0 || percent > 100 {
		return "--%"
	}
	return fmt.Sprintf("%d%%", percent)
}

func clearanceName(n int, o5 bool) string {
	if o5 {
		return "O5"
	}
	switch n {
	case 0:
		return "L0"
	case 1:
		return "L1"
	case 2:
		return "L2"
	case 3:
		return "L3"
	case 4:
		return "L4"
	default:
		return "L5"
	}
}

func (u *UI) bottom(btns []Btn) {
	t := u.C.Theme
	y := float64(render.H - bottomH)
	bar, fg := t.Bone, t.Ink
	if !t.Dark {
		bar, fg = t.Bg, t.Bone
	}
	u.C.Rect(0, y, render.W, bottomH, bar)
	u.C.Rect(0, y, render.W, 2, fg)
	if len(btns) == 0 {
		return
	}
	w := render.W / float64(len(btns))
	for i, b := range btns {
		x := float64(i) * w
		if i > 0 {
			u.C.Rect(x, y+18, 2, bottomH-36, fg)
		}
		if b.Label == "<<" || b.Label == ">>" {
			u.chevrons(x, y, w, bottomH, b.Label == ">>", fg)
		} else {
			face := "sansSemi"
			u.C.Label(face, 26, u.C.Fit(face, 26, b.Label, w-24), x+16, y+32, fg)
		}
		u.C.Hit(int(x), int(y), int(w), bottomH, b.ID)
	}
}

func (u *UI) chevrons(x, y, w, h float64, right bool, col color.Color) {
	dc := u.C.DC
	dc.Push()
	dc.SetColor(col)
	dc.SetLineWidth(6)
	cx := x + w/2
	cy := y + h/2
	for _, dx := range []float64{-16, 16} {
		ox := cx + dx
		if right {
			dc.DrawLine(ox-12, cy-18, ox+10, cy)
			dc.DrawLine(ox+10, cy, ox-12, cy+18)
		} else {
			dc.DrawLine(ox+12, cy-18, ox-10, cy)
			dc.DrawLine(ox-10, cy, ox+12, cy+18)
		}
	}
	dc.Stroke()
	dc.Pop()
}

func (u *UI) section(y float64, left, right string) float64 {
	t := u.C.Theme
	u.C.Rect(u.x0(), y, u.innerW(), 46, t.Plate)
	u.C.Tracked("sansSemi", 22, left, u.x0()+16, y+12, 1.6, t.PlateFg)
	if right != "" {
		u.C.LabelRight("mono", 22, right, u.x1()-14, y+12, t.PlateFg)
	}
	return y + 46
}

func (u *UI) band(y, h float64) {
	u.C.Rect(u.x0(), y, u.innerW(), h, u.C.Theme.BgAlt)
}

func (a *App) pageClamp(n, pageSize int) (page, pages, from, to int) {
	if pageSize < 1 {
		pageSize = 1
	}
	pages = (n + pageSize - 1) / pageSize
	if pages < 1 {
		pages = 1
	}
	page = a.View.Page
	if page >= pages {
		page = pages - 1
		a.View.Page = page
	}
	if page < 0 {
		page = 0
		a.View.Page = 0
	}
	from = page * pageSize
	to = from + pageSize
	if to > n {
		to = n
	}
	return page, pages, from, to
}

func pageLabel(page, pages, from, to, n int) string {
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d–%d  /  %d", from+1, to, n)
}

func (u *UI) fg() color.Color  { return u.C.Theme.Bone }
func (u *UI) dim() color.Color { return u.C.Theme.Dim }

func meaningful(edges []model.Edge) int {
	n := 0
	for _, e := range edges {
		if e.Type == "authored-by" {
			continue
		}
		n++
	}
	return n
}

func blurb(e *model.Entity) string {
	if e == nil {
		return ""
	}
	if e.Summary != "" && e.Summary != e.Title {
		return e.Summary
	}
	if e.Excerpt != "" {
		return e.Excerpt
	}
	if e.Title != e.Designation {
		return e.Title
	}
	return ""
}
func (u *UI) inkOnPlate() (fg, bg color.Color) {
	return u.C.Theme.PlateFg, u.C.Theme.Plate
}
