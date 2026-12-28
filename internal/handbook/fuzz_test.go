package handbook

import (
	"os"
	"testing"
	"time"
)

// The patterns of the handbook only run their expression when a line has a piece of plain
// text. That must never change the answer, and all of them together must be done with one
// line within a second.
func FuzzPatterns(f *testing.F) {
	entries, err := LoadErrors(os.DirFS("../.."))
	if err != nil {
		f.Fatal(err)
	}
	for _, e := range entries {
		for _, example := range e.Examples {
			f.Add([]byte(example))
		}
	}
	f.Fuzz(func(t *testing.T, line []byte) {
		if len(line) > 4000 {
			return
		}
		start := time.Now()
		found := make([]int, len(entries))
		for i := range entries {
			found[i] = entries[i].Find(line)
		}
		if took := time.Since(start); took > time.Second {
			t.Fatalf("one line took %v", took)
		}
		for i, e := range entries {
			matches := false
			for _, p := range e.Patterns {
				matches = matches || p.re.Match(line)
			}
			if matches != (found[i] >= 0) {
				t.Fatalf("%s: the expression says %v, Find says %d, for %q", e.ID, matches, found[i], line)
			}
		}
	})
}
