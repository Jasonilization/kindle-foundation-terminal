package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"foundation-terminal/internal/render"
)

// Photographs are full-panel. The case file stays covered until this
// screen is opened. Files with no picture on the wiki are not in the list.

var (
	nameOnce sync.Once
	names    []string
)

func photoNames() []string {
	loadImages()
	nameOnce.Do(func() {
		for name := range imgFiles {
			des := strings.TrimSuffix(name, ".jpg")
			des = strings.TrimSuffix(des, ".JPG")
			if des == "" {
				continue
			}
			names = append(names, des)
		}
		sort.Slice(names, func(i, j int) bool { return photoLess(names[i], names[j]) })
	})
	return names
}

func photoIndex(des string) int {
	des = strings.ToUpper(strings.TrimSpace(des))
	for i, n := range photoNames() {
		if strings.EqualFold(n, des) {
			return i
		}
	}
	return 0
}

func photoLess(a, b string) bool {
	na, sa := splitSCP(a)
	nb, sb := splitSCP(b)
	if na != nb {
		return na < nb
	}
	return sa < sb
}

func splitSCP(s string) (int, string) {
	s = strings.TrimPrefix(strings.ToUpper(s), "SCP-")
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n, _ := strconv.Atoi(s[:i])
	return n, s[i:]
}

func (u *UI) photo() {
	names := photoNames()
	ink := u.C.Theme.Bone
	if len(names) == 0 {
		u.C.Label("sansBold", 36, "NO PHOTOGRAPHS ON FILE", u.x0(), u.y0()+80, ink)
		u.C.Paragraph("serif", 26, 36, "The local archive has no pictures yet. Articles that never carried a photograph are not given one.", u.x0(), u.y0()+160, u.innerW(), ink, 4)
		u.bottom([]Btn{{"nav:back", "BACK"}, {"nav:home", "INDEX"}})
		return
	}
	if u.A.View.Tab == 1 {
		u.photoSheet(names)
		return
	}
	u.A.pageClamp(len(names), 1)
	des := names[u.A.View.Page]
	u.C.CoverImage(photoImage(des), 0, 0, render.W, render.H-bottomH)
	u.photoBar(des, fmt.Sprintf("%d  /  %d", u.A.View.Page+1, len(names)), "SHEET")
}

func (u *UI) photoSheet(names []string) {
	_, _, from, to := u.A.pageClamp(len(names), 4)
	cw := float64(render.W) / 2
	ch := float64(render.H-bottomH) / 2
	for i, des := range names[from:to] {
		col := float64(i % 2)
		row := float64(i / 2)
		x := col * cw
		y := row * ch
		u.C.Rect(x, y, cw, 36, u.C.Theme.Bg)
		u.C.Label("sansSemi", 22, des, x+12, y+6, u.C.Theme.Bone)
		u.C.CoverImage(photoImage(des), x, y+36, cw, ch-36)
		u.C.Hit(int(x), int(y), int(cw), int(ch), "photo:"+des)
	}
	u.photoBar("SHEET", fmt.Sprintf("%d–%d  /  %d", from+1, to, len(names)), "PLATE")
}

func (u *UI) photoBar(des, count, mode string) {
	t := u.C.Theme
	y := float64(render.H - bottomH)
	u.C.Rect(0, y, render.W, bottomH, t.Bg)
	u.C.Rect(0, y, render.W, 2, t.Bone)
	label := des
	if mode == "PLATE" {
		label = "SHEET"
	}
	u.C.Label("sansSemi", 22, u.C.Fit("sansSemi", 22, label, 280), 16, y+8, t.Bone)
	u.C.LabelRight("mono", 20, count, render.W-16, y+8, t.Dim)
	btns := []Btn{
		{"nav:back", "BACK"},
		{"page:prev", "PREV"},
		{"page:next", "NEXT"},
		{"photo:sheet", mode},
	}
	w := render.W / float64(len(btns))
	for i, b := range btns {
		x := float64(i) * w
		if i > 0 {
			u.C.Rect(x, y+40, 2, bottomH-52, t.Bone)
		}
		u.C.Label("sansSemi", 24, b.Label, x+16, y+48, t.Bone)
		u.C.Hit(int(x), int(y), int(w), bottomH, b.ID)
	}
}
