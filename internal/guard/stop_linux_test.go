package guard

import "testing"

func TestStartedIn(t *testing.T) {
	const rest = " 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 777 20 21\n"
	for stat, want := range map[string]uint64{"12 (node) S" + rest: 777, "12 (a) b (c)) R" + rest: 777, "12 (node) Z" + rest: 0, "12 (node) S 1 2": 0, "broken": 0} {
		if got := startedIn([]byte(stat)); got != want {
			t.Errorf("%q: got %d", stat, got)
		}
	}
}
