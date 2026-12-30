package handbook

import (
	"os"
	"slices"
	"testing"
)

// TestIndex checks that no entry is missing whose error is in a line, and that they come once
// and in the order of the handbook.
func TestIndex(t *testing.T) {
	entries, err := LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	x := NewIndex(entries)
	number := map[*Entry]int{}
	for i := range entries {
		number[&entries[i]] = i
	}
	before := ""
	for _, e := range entries {
		for _, example := range e.Examples {
			line := []byte(example + " " + before) // so most lines have several errors
			before = example
			var got []int
			for _, p := range x.Possible(line, nil) {
				got = append(got, number[p])
			}
			if !slices.IsSorted(got) || len(slices.Compact(slices.Clone(got))) != len(got) {
				t.Errorf("%s: the entries aren't in order: %v", line, got)
			}
			for i := range entries {
				if entries[i].Find(line) >= 0 && !slices.Contains(got, i) {
					t.Errorf("%s: %s is missing", line, entries[i].ID)
				}
			}
		}
	}
	if got := x.Possible([]byte("everything is fine"), nil); len(got) != 0 {
		t.Errorf("got %d entries for a line without an error", len(got))
	}
}
