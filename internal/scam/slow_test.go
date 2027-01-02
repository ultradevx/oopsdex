package scam

import (
	"strings"
	"testing"
	"time"
)

// TestSlow checks long texts that are made to be slow. Somebody waits for the answer.
func TestSlow(t *testing.T) {
	signs := load(t)
	for _, piece := range tests(t).Slow {
		start := time.Now()
		Look(strings.Repeat(piece, Most/len(piece)), signs)
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("%q takes %v", piece, d)
		} else {
			t.Logf("%q %v", piece, d)
		}
	}
}
