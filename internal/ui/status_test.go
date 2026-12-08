package ui

import (
	"testing"

	"foundation-terminal/internal/device"
	"foundation-terminal/internal/state"
)

func TestBatteryStatusNeverInventsAReading(t *testing.T) {
	app := New(nil, state.Demo())
	if app.Battery != device.BatteryUnknown {
		t.Fatalf("new app battery = %d, want unknown", app.Battery)
	}
	for _, test := range []struct {
		percent int
		want    string
	}{
		{device.BatteryUnknown, "--%"},
		{-2, "--%"},
		{101, "--%"},
		{0, "0%"},
		{73, "73%"},
		{100, "100%"},
	} {
		if got := batteryPercentLabel(test.percent); got != test.want {
			t.Errorf("batteryPercentLabel(%d) = %q, want %q", test.percent, got, test.want)
		}
	}
}
