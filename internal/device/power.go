package device

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Linux input codes. On a Paperwhite the power key is usually KEY_POWER
// or KEY_SLEEP on the gpio / pwrkey device, not on the touchscreen.
const (
	keyPower  = 116
	keySleep  = 142
	keyWakeup = 143
)

// Input is one touch or one hardware key.
type Input struct {
	X, Y  int
	Key   bool
	Code  uint16
	Value int32
}

func IsSleepKey(code uint16) bool {
	return code == keyPower || code == keySleep || code == keyWakeup
}

// KeyEvent encodes a key and reads it back, so a test can use the same
// bytes the device loop would see.
func KeyEvent(code uint16, value int32) (uint16, int32, error) {
	ev := rawEvent{Type: evKey, Code: code, Value: value}
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, ev); err != nil {
		return 0, 0, err
	}
	got, err := decode(buf.Bytes())
	if err != nil {
		return 0, 0, err
	}
	return got.Code, got.Value, nil
}

// ButtonDevices returns evdev nodes that look like a power or gpio button.
// Touchscreens are left to the touch reader.
func ButtonDevices(proc string) []string {
	var out []string
	seen := map[string]bool{}
	for _, block := range strings.Split(proc, "\n\n") {
		low := strings.ToLower(block)
		if strings.TrimSpace(low) == "" || isTouchBlock(low) || !isButtonBlock(low) {
			continue
		}
		path := eventNode(block)
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, path)
	}
	return out
}

func isTouchBlock(low string) bool {
	for _, s := range []string{"pt_mt", "goodix", "touchscreen", "touch", "zinitix", "cyttsp", "wacom"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return false
}

func isButtonBlock(low string) bool {
	for _, s := range []string{"pwrkey", "pwrbutton", "power_button", "power-button", "gpio-keys", "gpio_keys", "gpio-key", "bd71828"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return strings.Contains(low, "button")
}

func eventNode(block string) string {
	for _, line := range strings.Split(block, "\n") {
		if !strings.HasPrefix(line, "H:") {
			continue
		}
		for _, f := range strings.Fields(line) {
			if strings.HasPrefix(f, "event") {
				return "/dev/input/" + f
			}
		}
	}
	return ""
}

// ReadInput waits for a finger or a power key, already translated into the
// interface's own coordinates. A power press is value 1. Key-up and
// auto-repeat are ignored so one press is one event.
func ReadInput(designW, designH int) (Input, error) {
	sp := TouchSpace(designW, designH)
	touchPath := findTouch()
	touch, err := os.Open(touchPath)
	if err != nil {
		return Input{}, err
	}
	proc, _ := os.ReadFile("/proc/bus/input/devices")
	var keys []*os.File
	for _, p := range ButtonDevices(string(proc)) {
		if p == touchPath {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		grabExclusive(f)
		keys = append(keys, f)
	}
	var once sync.Once
	closeAll := func() {
		once.Do(func() {
			_ = touch.Close()
			for _, f := range keys {
				_ = f.Close()
			}
		})
	}
	defer closeAll()

	ch := make(chan Input, 4)
	errCh := make(chan error, 1)
	go func() {
		in, err := readTouchInput(touch, sp)
		if err != nil {
			select {
			case errCh <- err:
			default:
			}
			return
		}
		ch <- in
	}()
	for _, f := range keys {
		f := f
		go func() {
			in, err := readKeyInput(f)
			if err != nil {
				return
			}
			ch <- in
		}()
	}
	select {
	case in := <-ch:
		return in, nil
	case err := <-errCh:
		return Input{}, err
	}
}

func readTouchInput(f *os.File, sp Space) (Input, error) {
	var s touchState
	buf := make([]byte, int(unsafe.Sizeof(rawEvent{})))
	for {
		if s.waiting() {
			_ = f.SetReadDeadline(time.Now().Add(140 * time.Millisecond))
		} else {
			_ = f.SetReadDeadline(time.Time{})
		}
		_, err := f.Read(buf)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				if x, y, ok := s.expire(sp); ok {
					return Input{X: x, Y: y}, nil
				}
				continue
			}
			return Input{}, err
		}
		ev, err := decode(buf)
		if err != nil {
			continue
		}
		if ev.Type == evKey && ev.Value == 1 && IsSleepKey(ev.Code) {
			return Input{Key: true, Code: ev.Code, Value: ev.Value}, nil
		}
		if x, y, ok := s.push(ev.Type, ev.Code, ev.Value, sp); ok {
			return Input{X: x, Y: y}, nil
		}
	}
}

func readKeyInput(f *os.File) (Input, error) {
	buf := make([]byte, int(unsafe.Sizeof(rawEvent{})))
	for {
		_, err := f.Read(buf)
		if err != nil {
			return Input{}, err
		}
		ev, err := decode(buf)
		if err != nil || ev.Type != evKey || ev.Value != 1 || !IsSleepKey(ev.Code) {
			continue
		}
		return Input{Key: true, Code: ev.Code, Value: ev.Value}, nil
	}
}

// grabExclusive keeps the Kindle from also treating the power key as a
// system sleep while the terminal is the program on the panel.
func grabExclusive(f *os.File) {
	const eviocGrab = 0x40044590
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(eviocGrab), 1)
}
