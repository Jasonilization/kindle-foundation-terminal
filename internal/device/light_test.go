package device

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// powerd owns the frontlight, so the reader must speak to lipc rather than
// writing backlight sysfs and desynchronising the system reader's slider.
func TestReadLightUsesPowerdProperties(t *testing.T) {
	var seen []string
	c := lightConfig{
		get: func(prop string) (string, error) {
			seen = append(seen, prop)
			switch prop {
			case "flIntensity":
				return "12\n", nil
			case "currentAmberLevel":
				return "7\n", nil
			}
			return "", errors.New("unknown")
		},
	}
	got := readLight(c)
	if got.Intensity != 12 || got.Warmth != 7 {
		t.Fatalf("intensity=%d warmth=%d", got.Intensity, got.Warmth)
	}
	if len(seen) != 2 || seen[0] != "flIntensity" || seen[1] != "currentAmberLevel" {
		t.Fatalf("queried %v", seen)
	}
}

// A device with no warm light must read as "not supported", which is a
// different fact from a cold light.
func TestReadLightWithoutWarmth(t *testing.T) {
	c := lightConfig{get: func(prop string) (string, error) {
		if prop == "flIntensity" {
			return "20", nil
		}
		return "", errors.New("no such property")
	}}
	got := readLight(c)
	if got.Intensity != 20 {
		t.Fatalf("intensity=%d", got.Intensity)
	}
	if got.Warmth != LightUnset {
		t.Fatalf("warmth=%d, want unset", got.Warmth)
	}
}

func TestSetLightWritesWhatIsSupported(t *testing.T) {
	var wrote map[string]int
	c := lightConfig{set: func(prop string, v int) error {
		wrote = map[string]int{prop: v}
		return nil
	}}
	setLight(c, Light{Intensity: 24, Warmth: LightUnset})
	if wrote["flIntensity"] != 24 {
		t.Fatalf("wrote %v", wrote)
	}
	if _, ok := wrote["currentAmberLevel"]; ok {
		t.Fatal("unset warmth must not be pushed as zero")
	}
	setLight(c, Light{Intensity: LightUnset, Warmth: 6})
	if wrote["currentAmberLevel"] != 6 {
		t.Fatalf("wrote %v", wrote)
	}
}

// powerd speaks whole steps 0-24. A value outside that must be clamped, not
// forwarded to a property that would reject it.
func TestLightStepIsClamped(t *testing.T) {
	for in, want := range map[int]int{-5: 0, 24: 24, 99: 24, 7: 7} {
		if got := clampStep(in); got != want {
			t.Fatalf("clampStep(%d)=%d, want %d", in, got, want)
		}
	}
}

func TestLightStepParses(t *testing.T) {
	for in, want := range map[string]int{"18": 18, " 24\n": 24, "flIntensity = 5": 5, "0": 0, "": -1, "abc": -1, "99": -1} {
		got, ok := lightStep(in)
		if want < 0 {
			if ok {
				t.Fatalf("lightStep(%q) accepted %d", in, got)
			}
			continue
		}
		if !ok || got != want {
			t.Fatalf("lightStep(%q)=%d ok=%v", in, got, ok)
		}
	}
}

// The release must not depend on the build machine having lipc.
func TestReadLightWithoutPowerdIsNotAFatal(t *testing.T) {
	c := lightConfig{}
	got := readLight(c)
	if got.Intensity != LightUnset || got.Warmth != LightUnset {
		t.Fatalf("%+v", got)
	}
	_ = os.Remove(filepath.Join(t.TempDir(), "lipc"))
}
