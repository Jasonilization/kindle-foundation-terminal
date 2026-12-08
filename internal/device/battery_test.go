package device

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseBatteryPercent(t *testing.T) {
	tests := []struct {
		raw  string
		want int
		ok   bool
	}{
		{"73\n", 73, true},
		{"battLevel=41\n", 41, true},
		{"100%", 100, true},
		{"0", 0, true},
		{"", 0, false},
		{"unknown", 0, false},
		{"-1", 0, false},
		{"101", 0, false},
		{"12.5", 0, false},
	}
	for _, test := range tests {
		got, ok := parseBatteryPercent(test.raw)
		if got != test.want || ok != test.ok {
			t.Errorf("parseBatteryPercent(%q) = %d, %v; want %d, %v", test.raw, got, ok, test.want, test.ok)
		}
	}
}

func TestBatteryPrefersRealSysfsBattery(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"AC", "max77696-battery"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AC/type", "Mains\n")
	write("AC/capacity", "99\n")
	write("max77696-battery/type", "Battery\n")
	write("max77696-battery/capacity", "73\n")
	fallbackCalled := false
	got := readBatteryPercent(batteryConfig{
		sysfsRoot: root,
		readDir:   os.ReadDir,
		readFile:  os.ReadFile,
		lipc: func() (string, error) {
			fallbackCalled = true
			return "41\n", nil
		},
	})
	if got != 73 || fallbackCalled {
		t.Fatalf("battery = %d, fallback called = %v; want sysfs 73 only", got, fallbackCalled)
	}
}

func TestBatteryFallsBackToPowerdAndReportsUnknown(t *testing.T) {
	root := t.TempDir()
	config := batteryConfig{
		sysfsRoot: root,
		readDir:   os.ReadDir,
		readFile:  os.ReadFile,
		lipc:      func() (string, error) { return "battLevel=42\n", nil },
	}
	if got := readBatteryPercent(config); got != 42 {
		t.Fatalf("powerd fallback = %d, want 42", got)
	}
	config.lipc = func() (string, error) { return "not available\n", nil }
	if got := readBatteryPercent(config); got != BatteryUnknown {
		t.Fatalf("unavailable battery = %d, want %d", got, BatteryUnknown)
	}
}
