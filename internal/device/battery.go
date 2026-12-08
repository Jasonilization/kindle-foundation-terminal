package device

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const BatteryUnknown = -1

type batteryConfig struct {
	sysfsRoot string
	readDir   func(string) ([]os.DirEntry, error)
	readFile  func(string) ([]byte, error)
	lipc      func() (string, error)
}

// BatteryPercent reads a real battery capacity from Linux power-supply sysfs.
// Kindle builds without a usable sysfs battery fall back to powerd's LIPC
// property. Unknown is deliberately distinct from zero: a missing probe must
// never turn into a plausible-looking charge percentage.
func BatteryPercent() int {
	return readBatteryPercent(batteryConfig{
		sysfsRoot: "/sys/class/power_supply",
		readDir:   os.ReadDir,
		readFile:  os.ReadFile,
		lipc:      lipcBatteryLevel,
	})
}

func readBatteryPercent(config batteryConfig) int {
	if config.readDir != nil && config.readFile != nil {
		if entries, err := config.readDir(config.sysfsRoot); err == nil {
			for _, entry := range entries {
				base := filepath.Join(config.sysfsRoot, entry.Name())
				kind, err := config.readFile(filepath.Join(base, "type"))
				if err != nil || !strings.EqualFold(strings.TrimSpace(string(kind)), "Battery") {
					continue
				}
				capacity, err := config.readFile(filepath.Join(base, "capacity"))
				if err != nil {
					continue
				}
				if percent, ok := parseBatteryPercent(string(capacity)); ok {
					return percent
				}
			}
		}
	}
	if config.lipc != nil {
		if raw, err := config.lipc(); err == nil {
			if percent, ok := parseBatteryPercent(raw); ok {
				return percent
			}
		}
	}
	return BatteryUnknown
}

func parseBatteryPercent(raw string) (int, bool) {
	text := strings.TrimSpace(raw)
	if equals := strings.LastIndex(text, "="); equals >= 0 {
		text = strings.TrimSpace(text[equals+1:])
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
	percent, err := strconv.Atoi(text)
	if err != nil || percent < 0 || percent > 100 {
		return 0, false
	}
	return percent, true
}

func lipcBatteryLevel() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "lipc-get-prop", "com.lab126.powerd", "battLevel").Output()
	return string(out), err
}
