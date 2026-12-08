package state

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

type Profile struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type Auth struct {
	Salt    []byte `json:"salt,omitempty"`
	Hash    []byte `json:"hash,omitempty"`
	Iter    int    `json:"iter,omitempty"`
	RecSalt []byte `json:"recSalt,omitempty"`
	RecHash []byte `json:"recHash,omitempty"`
}

type Hist struct {
	ID   string `json:"id"`
	Tab  int    `json:"tab"`
	Page int    `json:"page"`
	At   string `json:"at"`
}

type State struct {
	Profile    Profile  `json:"profile"`
	Auth       Auth     `json:"auth"`
	Theme      string   `json:"theme"`
	Clearance  int      `json:"clearance"`
	O5         bool     `json:"o5"`
	Filter     bool     `json:"filterClearance"`
	Motion     string   `json:"motion"`
	Notices    bool     `json:"notices"`
	Refresh    string   `json:"refresh"`
	Density    string   `json:"density"`
	Wallpaper  string   `json:"wallpaper"`
	LightStep  *int     `json:"light,omitempty"`
	WarmthStep *int     `json:"warmth,omitempty"`
	Favorites  []string `json:"favorites"`
	History    []Hist   `json:"history"`
	EPUB       string   `json:"epub"`
	SetupDone  bool     `json:"setupDone"`
	SiteKicker string   `json:"siteKicker"`
}

func Demo() *State {
	return &State{
		Profile:   Profile{Name: "LOCAL ARCHIVIST", ID: "AT-LOCAL"},
		Theme:     "terminal",
		Clearance: 5,
		Motion:    "full",
		Notices:   true,
		Refresh:   "full",
		Density:   "regular",
		Wallpaper: "seal",
		// Nil: inherit whatever frontlight the system reader already set.
		SetupDone:  true,
		SiteKicker: "SITE-19",
	}
}

func Load(dir string) *State {
	s := Demo()
	s.SetupDone = false
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(b, s)
	if s.Wallpaper == "" || s.Wallpaper == "banner" {
		s.Wallpaper = "seal"
	}
	return s
}

func (s *State) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "state.json"), b, 0o600)
}

func (s *State) SetPIN(pin, recovery string) {
	s.Auth.Salt = randBytes(16)
	s.Auth.Iter = 120000
	s.Auth.Hash = pbkdf2.Key([]byte(pin), s.Auth.Salt, s.Auth.Iter, 32, sha256.New)
	s.Auth.RecSalt = randBytes(16)
	s.Auth.RecHash = pbkdf2.Key([]byte(recovery), s.Auth.RecSalt, s.Auth.Iter, 32, sha256.New)
	s.SetupDone = true
}

func (s *State) CheckPIN(pin string) bool {
	if len(s.Auth.Hash) == 0 {
		return true
	}
	got := pbkdf2.Key([]byte(pin), s.Auth.Salt, iter(s.Auth.Iter), 32, sha256.New)
	return hmacEqual(got, s.Auth.Hash)
}

func (s *State) CheckRecovery(code string) bool {
	if len(s.Auth.RecHash) == 0 {
		return false
	}
	got := pbkdf2.Key([]byte(code), s.Auth.RecSalt, iter(s.Auth.Iter), 32, sha256.New)
	return hmacEqual(got, s.Auth.RecHash)
}

func (s *State) ClearAuth() {
	s.Auth = Auth{}
}

func (s *State) HasPIN() bool { return len(s.Auth.Hash) > 0 }

func (s *State) Remember(id string, tab, page int) {
	if id == "" {
		return
	}
	h := Hist{ID: id, Tab: tab, Page: page, At: time.Now().Format(time.RFC3339)}
	out := []Hist{h}
	for _, old := range s.History {
		if old.ID == id {
			continue
		}
		out = append(out, old)
		if len(out) >= 24 {
			break
		}
	}
	s.History = out
}

// LightUnset is the frontlight's "not written yet" value. It is negative so
// a real step 0 (the light is off) can never be confused with it.
const LightUnset = -1

// Light reports the stored frontlight step. A nil field means the terminal
// has never written one, so the device's own setting is the truth until it
// does. Zero is a real step: the light is off.
func (s *State) Light() (intensity, warmth int, known bool) {
	if s.LightStep == nil || s.WarmthStep == nil {
		return LightUnset, LightUnset, false
	}
	return *s.LightStep, *s.WarmthStep, true
}

// SetLight records a step. The device write happens in the caller so this
// stays a plain value object.
func (s *State) SetLight(intensity, warmth int) {
	l, w := intensity, warmth
	s.LightStep, s.WarmthStep = &l, &w
}

func (s *State) Marked(id string) bool {
	for _, f := range s.Favorites {
		if f == id {
			return true
		}
	}
	return false
}

func (s *State) ToggleMark(id string) {
	if s.Marked(id) {
		out := s.Favorites[:0]
		for _, f := range s.Favorites {
			if f != id {
				out = append(out, f)
			}
		}
		s.Favorites = out
		return
	}
	s.Favorites = append([]string{id}, s.Favorites...)
}

func iter(n int) int {
	if n < 10000 {
		return 120000
	}
	return n
}

func randBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func hmacEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := range a {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

func NewRecovery() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	raw := randBytes(12)
	out := make([]byte, 0, 14)
	for i, b := range raw {
		if i > 0 && i%4 == 0 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(b)%len(alphabet)])
	}
	return string(out)
}
