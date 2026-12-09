package ui

// The frontlight rides on the margins of a case file.
//
// The command bar already carries four buttons and the home screen eight
// tiles, so a light button would be the fifth of five in a row nobody reads.
// Instead the left and right margins become two rails: the dead space beside
// the text becomes a control that looks physical. The rail is drawn, so it
// teaches itself, and its steps are powerd's own 0-24, which means a tap is
// one whole step and no drag has to survive an e-ink refresh.
//
// Left rail: intensity. Right rail: amber warmth.

import (
	"fmt"
	"strconv"

	"foundation-terminal/internal/device"
	"foundation-terminal/internal/render"
)

const (
	railLeft  = 34  // from the panel edge inwards, still beside padL
	railRight = 28  // from the panel edge inwards, still beside padR
	railSkip  = 118 // the record tab strip owns the top of the sheet
)

// lightBands registers the rail. It runs before the sheet paints so a real
// control — a photo, a tab, a command button — still wins over the rail
// underneath it, and the rail only catches the margin.
func (u *UI) lightBands() {
	top := u.y0() + railSkip
	h := (u.y1() - top) / float64(device.LightSteps+1)
	if h <= 0 {
		return
	}
	for i := 0; i <= device.LightSteps; i++ {
		// The brightest step sits at the top of the rail.
		level := device.LightSteps - i
		y := int(top + float64(i)*h)
		u.C.Hit(0, y, railLeft, int(h), fmt.Sprintf("light:%d", level))
		u.C.Hit(render.W-railRight, y, railRight, int(h), fmt.Sprintf("warmth:%d", level))
	}
}

// lightGauges draws both rails. It runs last, after the sheet has painted its
// own background, so the sliders are never covered. Each rail is one control:
// its name, the step the device is on, a track, a fill up to that step, and a
// thumb sitting on it.
func (u *UI) lightGauges() {
	intensity, warmth := u.A.LightLevels()
	u.rail(2, railLeft, "LGT", intensity)
	u.rail(render.W-railRight, railRight, "WRM", warmth)
}

// rail is one frontlight slider. The inks are the sheet's own bone and dim,
// which stay legible on every theme's paper; a rail drawn in a plate theme's
// ink disappears on the cream case file.
func (u *UI) rail(x, w float64, name string, level int) {
	t := u.C.Theme
	u.C.Tracked("sansSemi", 12, name, x, u.y0()+6, 1.1, t.Dim)
	u.C.Label("sansBold", 22, strconv.Itoa(level), x, u.y0()+24, t.Bone)
	u.C.Rect(x, u.y0()+56, 20, 2, t.Bone)

	top, bottom := u.y0()+railSkip, u.y1()
	span := (bottom - top) / float64(device.LightSteps+1)
	if span <= 0 {
		return
	}
	cx := x + w/2
	// Step 0 sits at the bottom of the rail and the brightest step at the top,
	// matching the hit bands lightBands registers.
	levelY := top + (float64(device.LightSteps-level)+0.5)*span
	if levelY > bottom {
		levelY = bottom
	}
	if levelY < top {
		levelY = top
	}
	// Track, then the fill from the bottom of the rail up to the thumb: the
	// lit part of the slider is the part the finger is standing on.
	const track = 6.0
	u.C.Rect(cx-track/2, top, track, bottom-top, t.Line2)
	u.C.Rect(cx-track/2, levelY, track, bottom-levelY, t.Bone)
	// One tick per step, so the rail is countable without reading the number.
	for i := 0; i <= device.LightSteps; i++ {
		ty := top + (float64(i)+0.5)*span
		if ty > bottom-2 {
			break
		}
		u.C.Rect(cx-6, ty-1, 12, 2, t.Dim)
	}
	// Thumb, with a grip line so it does not merge into the fill. The grip is
	// cut in the page's own paper colour, so it reads on every theme.
	const tw, th = 24.0, 20.0
	u.C.Rect(cx-tw/2, levelY-th/2, tw, th, t.Bone)
	u.C.Rect(cx-6, levelY-1, 12, 2, t.Bg)
}

// LightLevels is the frontlight as the interface understands it: the steps the
// rail has written, or the ones the device already had before the first tap.
// A device with no warm light reads back nothing, which shows as a cold rail
// rather than as a broken number.
func (a *App) LightLevels() (intensity, warmth int) {
	if l, w, ok := a.State.Light(); ok {
		return lightStep(l), lightStep(w)
	}
	return lightStep(a.DeviceLight), lightStep(a.DeviceWarmth)
}

func lightStep(v int) int {
	if v < 0 {
		return 0
	}
	if v > device.LightSteps {
		return device.LightSteps
	}
	return v
}

// adjustLight moves one rail. The step is written straight to powerd so the
// panel changes while the finger is still down, and to the state file so it
// survives a suspend and the system reader's own slider.
func (a *App) adjustLight(rail string, level string) {
	v, err := strconv.Atoi(level)
	if err != nil {
		return
	}
	intensity, warmth := a.LightLevels()
	if rail == "warmth" {
		warmth = lightStep(v)
	} else {
		intensity = lightStep(v)
	}
	a.DeviceLight, a.DeviceWarmth = intensity, warmth
	a.State.SetLight(intensity, warmth)
	if a.OnDevice {
		device.SetLight(device.Light{Intensity: intensity, Warmth: warmth})
	}
}

// SeedLight takes the device's frontlight on startup. When the state file has
// never recorded one, the Kindle's own level is the truth and is drawn on the
// rail; when it has, the saved steps go back to the device.
func (a *App) SeedLight() {
	if l, w, ok := a.State.Light(); ok {
		a.DeviceLight, a.DeviceWarmth = l, w
		device.SetLight(device.Light{Intensity: l, Warmth: w})
		return
	}
	got := device.ReadLight()
	a.DeviceLight, a.DeviceWarmth = got.Intensity, got.Warmth
}
