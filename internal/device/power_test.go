package device

import "testing"

func TestButtonDevicesSkipTheTouchscreen(t *testing.T) {
	proc := `I: Bus=0018 Vendor=0000 Product=0000 Version=0000
N: Name="pt_mt"
H: Handlers=event1

I: Bus=0019 Vendor=0001 Product=0001 Version=0100
N: Name="bd71828-pwrkey"
H: Handlers=kbd event0
B: EV=3
B: KEY=100000 0 0 0

I: Bus=0019 Vendor=0001 Product=0001 Version=0100
N: Name="gpio-keys"
H: Handlers=kbd event2
`
	got := ButtonDevices(proc)
	if len(got) != 2 || got[0] != "/dev/input/event0" || got[1] != "/dev/input/event2" {
		t.Fatalf("buttons %v", got)
	}
}

func TestSyntheticPowerKeyRoundTrip(t *testing.T) {
	code, value, err := KeyEvent(keyPower, 1)
	if err != nil {
		t.Fatal(err)
	}
	if code != keyPower || value != 1 || !IsSleepKey(code) {
		t.Fatalf("code %d value %d", code, value)
	}
	if !IsSleepKey(keySleep) || !IsSleepKey(keyWakeup) || IsSleepKey(1) {
		t.Fatal("sleep key set")
	}
}
