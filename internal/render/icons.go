package render

import (
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
)

// Icon draws a heavy interface mark in a square of size s at (x, y).
// fg is the mark. bg is used only where a knockout reads as the surrounding plate.
func (c *Canvas) Icon(name string, x, y, s float64, fg, bg color.Color) {
	if c.Mark(name, x, y, s) || c.Mark("class:"+name, x, y, s) {
		return
	}
	// No invented emblem for a real record. Chrome marks below are only
	// interface controls, not Foundation insignia.
	if strings.HasPrefix(name, "site:") || strings.HasPrefix(name, "mtf:") || strings.HasPrefix(name, "org:") || strings.HasPrefix(name, "class:") || strings.HasPrefix(name, "scp") {
		return
	}
	dc := c.DC
	dc.Push()
	dc.Translate(x, y)
	dc.Scale(s/64, s/64)
	drawIcon(dc, name, fg, bg)
	dc.Pop()
}

func drawIcon(dc *gg.Context, name string, fg, bg color.Color) {
	switch name {
	case "seal":
		seal(dc, fg)
	case "safe", "euclid", "keter", "thaumiel", "apollyon", "explained", "neutralized", "esoteric", "maksur":
		// Chart glyphs are insignia. A miss stays blank rather than the old mark.
	case "archon":
		ring(dc, fg, 4.5)
		dc.SetColor(fg)
		dc.DrawRectangle(22, 30, 20, 16)
		dc.Fill()
		dc.SetColor(bg)
		dc.DrawRectangle(28, 34, 8, 12)
		dc.Fill()
		dc.SetColor(fg)
		dc.DrawArc(32, 30, 7, math.Pi, 0)
		dc.SetLineWidth(3)
		dc.Stroke()
	case "pending":
		dc.SetColor(fg)
		dc.SetLineWidth(4)
		dc.SetDash(2, 5)
		dc.DrawCircle(32, 32, 22)
		dc.Stroke()
		dc.SetDash()
	case "unclassified":
		dc.SetColor(fg)
		dc.SetLineWidth(4)
		dc.DrawRectangle(14, 14, 36, 36)
		dc.Stroke()
	case "decommissioned":
		dc.SetColor(fg)
		dc.DrawRectangle(14, 18, 36, 28)
		dc.Fill()
		dc.SetColor(bg)
		bar(dc, 18, 29, 28, 5, bg)
	case "database":
		for _, yy := range []float64{14, 28, 42} {
			dc.SetColor(fg)
			dc.DrawRectangle(12, yy, 40, 8)
			dc.Fill()
		}
	case "archives":
		dc.SetColor(fg)
		dc.DrawRectangle(14, 18, 36, 34)
		dc.Fill()
		dc.DrawRectangle(18, 10, 16, 10)
		dc.Fill()
		dc.SetColor(bg)
		dc.DrawRectangle(20, 28, 24, 3)
		dc.Fill()
		dc.DrawRectangle(20, 36, 16, 3)
		dc.Fill()
	case "sites":
		dc.SetColor(fg)
		dc.DrawRectangle(10, 16, 44, 34)
		dc.Fill()
		dc.SetColor(bg)
		dc.DrawRectangle(28, 16, 8, 34)
		dc.Fill()
		dc.DrawRectangle(10, 30, 44, 6)
		dc.Fill()
	case "personnel":
		dc.SetColor(fg)
		dc.DrawRectangle(8, 14, 48, 36)
		dc.Fill()
		dc.SetColor(bg)
		dc.DrawCircle(22, 30, 7)
		dc.Fill()
		dc.DrawRectangle(32, 24, 18, 3)
		dc.Fill()
		dc.DrawRectangle(32, 32, 14, 3)
		dc.Fill()
	case "classes":
		dc.SetColor(fg)
		dc.DrawCircle(16, 40, 12)
		dc.Fill()
		dc.DrawRectangle(30, 16, 22, 22)
		dc.Fill()
		dc.MoveTo(32, 44)
		dc.LineTo(46, 58)
		dc.LineTo(18, 58)
		dc.ClosePath()
		dc.Fill()
	case "incidents":
		dc.SetColor(fg)
		dc.DrawRectangle(14, 10, 36, 44)
		dc.Fill()
		dc.SetColor(bg)
		dc.MoveTo(36, 10)
		dc.LineTo(50, 24)
		dc.LineTo(36, 24)
		dc.ClosePath()
		dc.Fill()
		dc.SetColor(fg)
		dc.DrawRectangle(20, 30, 20, 3)
		dc.Fill()
		dc.DrawRectangle(20, 38, 14, 3)
		dc.Fill()
	case "research":
		dc.SetColor(fg)
		dc.DrawCircle(28, 26, 14)
		dc.Fill()
		dc.SetLineWidth(6)
		dc.DrawLine(38, 36, 52, 50)
		dc.Stroke()
		dc.SetColor(bg)
		dc.DrawCircle(28, 26, 6)
		dc.Fill()
	case "settings":
		dc.SetColor(fg)
		dc.SetLineWidth(4)
		dc.DrawLine(10, 18, 54, 18)
		dc.DrawLine(10, 32, 54, 32)
		dc.DrawLine(10, 46, 54, 46)
		dc.Stroke()
		dc.DrawRectangle(18, 12, 10, 12)
		dc.Fill()
		dc.DrawRectangle(34, 26, 10, 12)
		dc.Fill()
		dc.DrawRectangle(22, 40, 10, 12)
		dc.Fill()
	case "search":
		dc.SetColor(fg)
		dc.SetLineWidth(5)
		dc.DrawCircle(28, 28, 14)
		dc.Stroke()
		dc.DrawLine(38, 38, 52, 52)
		dc.Stroke()
	case "back":
		dc.SetColor(fg)
		dc.SetLineWidth(6)
		dc.DrawLine(40, 12, 16, 32)
		dc.DrawLine(16, 32, 40, 52)
		dc.Stroke()
	case "mark":
		dc.SetColor(fg)
		dc.MoveTo(32, 6)
		dc.LineTo(40, 24)
		dc.LineTo(58, 26)
		dc.LineTo(44, 38)
		dc.LineTo(48, 56)
		dc.LineTo(32, 46)
		dc.LineTo(16, 56)
		dc.LineTo(20, 38)
		dc.LineTo(6, 26)
		dc.LineTo(24, 24)
		dc.ClosePath()
		dc.Fill()
	case "battery":
		dc.SetColor(fg)
		dc.SetLineWidth(3)
		dc.DrawRectangle(8, 18, 42, 28)
		dc.Stroke()
		dc.DrawRectangle(50, 26, 6, 12)
		dc.Fill()
		dc.DrawRectangle(12, 22, 22, 20)
		dc.Fill()
	case "notice":
		bar(dc, 10, 12, 8, 40, fg)
		bar(dc, 24, 20, 30, 5, fg)
		bar(dc, 24, 32, 22, 5, fg)
	case "warning":
		dc.SetColor(fg)
		dc.MoveTo(32, 6)
		dc.LineTo(58, 54)
		dc.LineTo(6, 54)
		dc.ClosePath()
		dc.Fill()
		dc.SetColor(bg)
		bar(dc, 29, 22, 6, 18, bg)
		dot(dc, 32, 46, 3.5, bg)
	case "restricted":
		dc.SetColor(fg)
		dc.DrawRectangle(8, 8, 48, 48)
		dc.Fill()
		dc.SetColor(bg)
		dc.SetLineWidth(3)
		for i := 8.0; i < 56; i += 8 {
			dc.DrawLine(i, 8, i-20, 56)
		}
		dc.Stroke()
	case "emergency":
		dc.SetColor(fg)
		dc.DrawRectangle(6, 16, 52, 32)
		dc.Fill()
		dc.SetColor(bg)
		bar(dc, 12, 29, 40, 6, bg)
	case "mtf":
		dc.SetColor(fg)
		dc.MoveTo(32, 4)
		dc.LineTo(56, 16)
		dc.LineTo(56, 36)
		dc.LineTo(32, 60)
		dc.LineTo(8, 36)
		dc.LineTo(8, 16)
		dc.ClosePath()
		dc.Fill()
		dc.SetColor(bg)
		bar(dc, 28, 20, 8, 24, bg)
	case "org":
		dc.SetColor(fg)
		dc.DrawRegularPolygon(6, 32, 32, 24, 0)
		dc.Fill()
	case "dept":
		dc.SetColor(fg)
		dc.DrawRectangle(10, 26, 44, 26)
		dc.Fill()
		dc.DrawRectangle(24, 12, 16, 16)
		dc.Fill()
	case "history":
		ring(dc, fg, 4)
		dc.SetColor(fg)
		dc.SetLineWidth(4)
		dc.DrawLine(32, 32, 32, 18)
		dc.DrawLine(32, 32, 42, 38)
		dc.Stroke()
	case "reader":
		dc.SetColor(fg)
		dc.DrawRectangle(12, 8, 40, 48)
		dc.Fill()
		dc.SetColor(bg)
		for _, yy := range []float64{16, 24, 32, 40} {
			dc.DrawRectangle(18, yy, 28, 3)
			dc.Fill()
		}
	case "scp173":
		dc.SetColor(fg)
		dc.MoveTo(24, 4)
		dc.LineTo(40, 4)
		dc.LineTo(42, 22)
		dc.LineTo(54, 30)
		dc.LineTo(48, 60)
		dc.LineTo(16, 60)
		dc.LineTo(10, 30)
		dc.LineTo(22, 22)
		dc.ClosePath()
		dc.Fill()
	case "scp049":
		dc.SetColor(fg)
		dc.DrawCircle(28, 26, 14)
		dc.Fill()
		dc.MoveTo(36, 24)
		dc.LineTo(56, 32)
		dc.LineTo(36, 40)
		dc.ClosePath()
		dc.Fill()
		dc.DrawRectangle(22, 40, 16, 14)
		dc.Fill()
	case "scp096":
		dc.SetColor(fg)
		dc.DrawRectangle(18, 6, 28, 36)
		dc.Fill()
		dc.DrawRectangle(8, 28, 16, 12)
		dc.Fill()
		dc.DrawRectangle(40, 28, 16, 12)
		dc.Fill()
		dc.DrawRectangle(22, 42, 20, 16)
		dc.Fill()
	case "scp106":
		dc.SetColor(fg)
		dc.DrawRectangle(20, 6, 22, 50)
		dc.Fill()
		dc.SetColor(bg)
		dc.MoveTo(42, 6)
		dc.LineTo(42, 22)
		dc.LineTo(28, 6)
		dc.ClosePath()
		dc.Fill()
	case "scp682":
		dc.SetColor(fg)
		dc.MoveTo(4, 42)
		dc.LineTo(16, 16)
		dc.LineTo(38, 10)
		dc.LineTo(60, 26)
		dc.LineTo(54, 44)
		dc.LineTo(24, 54)
		dc.ClosePath()
		dc.Fill()
		dc.SetColor(bg)
		dc.SetLineWidth(3)
		dc.DrawLine(18, 36, 50, 30)
		dc.Stroke()
		dot(dc, 42, 22, 3.2, bg)
	case "scp079":
		dc.SetColor(fg)
		dc.DrawRectangle(8, 10, 48, 36)
		dc.Fill()
		dc.DrawRectangle(24, 46, 16, 6)
		dc.Fill()
		dc.DrawRectangle(16, 52, 32, 4)
		dc.Fill()
		dc.SetColor(bg)
		dc.DrawRectangle(14, 16, 36, 24)
		dc.Fill()
		dc.SetColor(fg)
		bar(dc, 20, 24, 8, 3, fg)
		bar(dc, 36, 24, 8, 3, fg)
		bar(dc, 22, 32, 18, 3, fg)
	case "scp999":
		dc.SetColor(fg)
		dc.DrawCircle(24, 36, 16)
		dc.Fill()
		dc.DrawCircle(40, 34, 14)
		dc.Fill()
		dc.DrawCircle(32, 24, 14)
		dc.Fill()
	case "scp914":
		gear(dc, 24, 32, 14, fg, bg)
		gear(dc, 42, 32, 10, fg, bg)
	case "scp3008":
		dc.SetColor(fg)
		dc.SetLineWidth(4)
		dc.DrawLine(8, 50, 32, 18)
		dc.DrawLine(56, 50, 32, 18)
		dc.DrawLine(8, 50, 56, 50)
		dc.Stroke()
		dc.DrawRectangle(26, 34, 12, 16)
		dc.Fill()
	case "scp055":
		ring(dc, fg, 4)
		bar(dc, 16, 29, 32, 8, fg)
	case "scp087":
		dc.SetColor(fg)
		dc.DrawRectangle(8, 14, 48, 8)
		dc.Fill()
		dc.DrawRectangle(14, 26, 36, 8)
		dc.Fill()
		dc.DrawRectangle(20, 38, 24, 8)
		dc.Fill()
		dc.DrawRectangle(26, 50, 12, 6)
		dc.Fill()
	case "scp2521":
		dc.SetColor(fg)
		dc.DrawRectangle(10, 18, 44, 28)
		dc.Fill()
	case "medical":
		dc.SetColor(fg)
		dc.SetLineWidth(8)
		dc.DrawLine(12, 32, 52, 32)
		dc.Stroke()
	case "security":
		dc.SetColor(fg)
		dc.MoveTo(32, 6)
		dc.LineTo(54, 16)
		dc.LineTo(48, 36)
		dc.LineTo(32, 58)
		dc.LineTo(16, 36)
		dc.LineTo(10, 16)
		dc.ClosePath()
		dc.Fill()
	default:
		ring(dc, fg, 4)
	}
}

func seal(dc *gg.Context, fg color.Color) {
	dc.SetColor(fg)
	dc.SetLineWidth(3.5)
	dc.DrawCircle(32, 32, 26)
	dc.Stroke()
	inward(dc, fg, -math.Pi/2)
	inward(dc, fg, math.Pi/6)
	inward(dc, fg, 5*math.Pi/6)
}

func ring(dc *gg.Context, col color.Color, w float64) {
	dc.SetColor(col)
	dc.SetLineWidth(w)
	dc.DrawCircle(32, 32, 22)
	dc.Stroke()
}

func dot(dc *gg.Context, x, y, r float64, col color.Color) {
	dc.SetColor(col)
	dc.DrawCircle(x, y, r)
	dc.Fill()
}

func bar(dc *gg.Context, x, y, w, h float64, col color.Color) {
	dc.SetColor(col)
	dc.DrawRectangle(x, y, w, h)
	dc.Fill()
}

func inward(dc *gg.Context, col color.Color, ang float64) {
	dc.Push()
	dc.Translate(32, 32)
	dc.Rotate(ang)
	dc.SetColor(col)
	dc.MoveTo(0, -6)
	dc.LineTo(-8, -18)
	dc.LineTo(8, -18)
	dc.ClosePath()
	dc.Fill()
	dc.Pop()
}

func gear(dc *gg.Context, x, y, r float64, fg, bg color.Color) {
	dc.SetColor(fg)
	dc.DrawCircle(x, y, r)
	dc.Fill()
	dc.SetColor(bg)
	dc.DrawCircle(x, y, r*0.4)
	dc.Fill()
	dc.SetColor(fg)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		dc.DrawRectangle(x+math.Cos(a)*r*0.7-2, y+math.Sin(a)*r*0.7-2, 4, 4)
	}
	dc.Fill()
}

// ClassIcon maps an object class to an icon name.
func ClassIcon(class string) string {
	switch {
	case contains(class, "Apollyon"):
		return "apollyon"
	case contains(class, "Archon"):
		return "archon"
	case contains(class, "Thaumiel"):
		return "thaumiel"
	case contains(class, "Keter"):
		return "keter"
	case contains(class, "Euclid"):
		return "euclid"
	case contains(class, "Safe"):
		return "safe"
	case contains(class, "Neutral"):
		return "neutralized"
	case contains(class, "Explained"):
		return "explained"
	case contains(class, "Decommission"):
		return "decommissioned"
	case contains(class, "Pending"):
		return "pending"
	case contains(class, "Esoteric"):
		return "esoteric"
	case contains(class, "Maksur"):
		return "maksur"
	default:
		return "unclassified"
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (indexOf(s, sub) >= 0)))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// FamousIcon returns a dedicated mark for a handful of entries.
func FamousIcon(id string) string { return "" }
