package guard

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestTurnedOff(t *testing.T) {
	for name, tt := range map[string]struct {
		data []byte
		want bool
	}{
		"on":                    {[]byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, false},
		"on again":              {[]byte{6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, false},
		"off, with the time":    {[]byte{3, 0, 0, 0, 0x10, 0x5a, 0x31, 0x9c, 0x2e, 0x7b, 0xdc, 1}, true},
		"off in another way":    {[]byte{7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true},
		"nothing":               {nil, false},
		"too short":             {[]byte{3, 0, 0, 0}, false},
		"too long":              {[]byte{3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, false},
		"something else":        {[]byte{0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0}, false},
		"text instead of bytes": {[]byte("3\x000\x000\x000\x000\x000\x00"), false},
	} {
		if got := TurnedOff(tt.data); got != tt.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestApproved(t *testing.T) {
	now := time.Date(2026, 12, 30, 21, 14, 0, 0, time.UTC)
	off := approved(true, now)
	if !TurnedOff(off) || TurnedOff(approved(false, now)) {
		t.Errorf("got %v and %v", off, approved(false, now))
	}
	// 1601 is where Windows begins to count.
	seconds := binary.LittleEndian.Uint64(off[4:]) / 10_000_000
	if got := time.Date(1601, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(seconds/86400)).Add(time.Duration(seconds%86400) * time.Second); !got.Equal(now) {
		t.Errorf("got %v", got)
	}
}
