package scam

import (
	"strings"
	"testing"
	"time"
)

// TestSlow checks long texts that are made to be slow. Somebody waits for the answer.
func TestSlow(t *testing.T) {
	signs := load(t)
	for _, piece := range []string{"a.", "send ", "https://a.b/ ", "a@b.cc ", "send the code ", "your account is locked", "x.top/ ", "[a.com](https://b.top) ", "1.", "send money today ", "é", "a.com <", "http://"} {
		start := time.Now()
		Look(strings.Repeat(piece, Most/len(piece)), signs)
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("%q takes %v", piece, d)
		} else {
			t.Logf("%q %v", piece, d)
		}
	}
}
