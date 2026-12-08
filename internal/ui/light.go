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
// own background, so the tick tracks are never covered.
func (u *UI) lightGauges() {
	t := u.C.Theme
	intensity, warmth := u.A.LightLevels()

	u.C.Label("sansSemi", 15, "LGT", 2, u.y0()+8, t.Ink2)
	u.C.LabelRight("sansSemi", 15, "WRM", render.W-2, u.y0()+8, t.Ink2)
	u.C.Label("sansBold", 17, strconv.Itoa(intensity), 2, u.y0()+30, t.Ink)
	u.C.LabelRight("sansBold", 17, strconv.Itoa(warmth), render.W-2, u.y0()+30, t.Ink)

	top, bottom := u.y0()+railSkip, u.y1()
	h := (bottom - top) / float64(device.LightSteps+1)
	if h <= 0 {
		return
	}
	for i := 0; i <= device.LightSteps; i++ {
		level := device.LightSteps - i
		y := top + float64(i)*h
		col := t.Ink2
		if level <= intensity {
			col = t.Ink
		}
		u.C.Rect(8, y, 6, h*0.62, col)
		col = t.Ink2
		if level <= warmth {
			col = t.Ink
		}
		u.C.Rect(render.W-14, y, 6, h*0.62, col)
	}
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
