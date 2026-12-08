package device

// The frontlight belongs to powerd, not to the backlight sysfs nodes. Writing
// brightness directly desynchronises the system reader's own slider, so the
// terminal asks powerd for both of its properties and leaves every other
// power setting alone.
//
// Measured on a Paperwhite 11 (Signature, warm light):
//
//	lipc-get-prop     com.lab126.powerd flIntensity      0..24
//	lipc-get-prop -i  com.lab126.powerd currentAmberLevel 0..24, warm light only
//
// The same call without -i works for both; the typed form is kept because
// firmware builds have been seen to answer a query but refuse a plain set.

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// LightSteps is the device's own scale. powerd speaks whole steps; a UI that
// invents 100 levels has to round anyway, so the terminal uses the real ones.
const LightSteps = 24

// LightUnset means "whatever the device is already doing". A fresh install
// inherits the system reader's level instead of forcing the light off.
const LightUnset = -1

// Light is one frontlight state. Warmth is LightUnset when the device has no
// warm light, which is a different fact from a cold light.
type Light struct {
	Intensity int
	Warmth    int
}

type lightConfig struct {
	get func(prop string) (string, error)
	set func(prop string, value int) error
}

// ReadLight reports the current frontlight. A missing property is not an
// error worth surfacing: no warm light just means Warmth stays LightUnset.
func ReadLight() Light {
	return readLight(lightConfig{get: lipcGet, set: lipcSet})
}

// SetLight writes what the device accepts. An unset warmth value is left
// alone rather than being pushed as zero, which would warm a device that
// cannot warm in the first place.
func SetLight(l Light) {
	setLight(lightConfig{get: lipcGet, set: lipcSet}, l)
}

func readLight(c lightConfig) Light {
	out := Light{Intensity: LightUnset, Warmth: LightUnset}
	if c.get == nil {
		return out
	}
	if raw, err := c.get("flIntensity"); err == nil {
		if v, ok := lightStep(raw); ok {
			out.Intensity = v
		}
	}
	if raw, err := c.get("currentAmberLevel"); err == nil {
		if v, ok := lightStep(raw); ok {
			out.Warmth = v
		}
	}
	return out
}

func setLight(c lightConfig, l Light) {
	if c.set == nil {
		return
	}
	if l.Intensity >= 0 {
		_ = c.set("flIntensity", clampStep(l.Intensity))
	}
	if l.Warmth >= 0 {
		_ = c.set("currentAmberLevel", clampStep(l.Warmth))
	}
}

func clampStep(v int) int {
	if v < 0 {
		return 0
	}
	if v > LightSteps {
		return LightSteps
	}
	return v
}

// lightStep accepts a bare number and the "key = value" line some builds add.
func lightStep(raw string) (int, bool) {
	text := strings.TrimSpace(raw)
	if eq := strings.LastIndex(text, "="); eq >= 0 {
		text = strings.TrimSpace(text[eq+1:])
	}
	text = strings.TrimSpace(strings.TrimSuffix(text, "%"))
	if text == "" {
		return 0, false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(text)
	if err != nil || v < 0 || v > LightSteps {
		return 0, false
	}
	return v, true
}

func lipcGet(prop string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "lipc-get-prop", "com.lab126.powerd", prop).Output()
	return string(out), err
}

func lipcSet(prop string, value int) error {
	// powerd rejects a set it cannot type, so retry once with the integer form.
	if err := lightRun("lipc-set-prop", "com.lab126.powerd", prop, strconv.Itoa(value)); err == nil {
		return nil
	}
	return lightRun("lipc-set-prop", "-i", "com.lab126.powerd", prop, strconv.Itoa(value))
}

func lightRun(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Run()
}
