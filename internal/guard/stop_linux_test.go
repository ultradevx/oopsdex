package guard

import (
	"testing"
	"time"
)

func TestStartedIn(t *testing.T) {
	const rest = " 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 777 20 21\n"
	for stat, want := range map[string]uint64{"12 (node) S" + rest: 777, "12 (a) b (c)) R" + rest: 777, "12 (node) Z" + rest: 0, "12 (node) S 1 2": 0, "broken": 0} {
		if got := startedIn([]byte(stat)); got != want {
			t.Errorf("%q: got %d", stat, got)
		}
	}
}

func TestStartTime(t *testing.T) {
	boot := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for started, want := range map[uint64]time.Time{
		0: boot, 250: boot.Add(2500 * time.Millisecond),
		100 * 60 * 60 * 24 * 365 * 5: boot.Add(5 * 365 * 24 * time.Hour), // five years without a restart
		1 << 63:                      {},
	} {
		if got := startTime(boot, started); !got.Equal(want) {
			t.Errorf("%d: %v, want %v", started, got, want)
		}
	}
}
