package handbook

import (
	"slices"

	"github.com/ultradevx/oopsdex/internal/texts"
)

// Index finds the entries whose error can be in a line, with one look at the line. So a log is
// read as fast with 1,000 entries as with 100. It never changes, so several goroutines can use it.
type Index struct {
	entries []Entry
	texts   *texts.Set // the plain texts of all patterns
	entryOf []int      // for each text, the number of its entry
}

// NewIndex makes an Index for these entries.
func NewIndex(entries []Entry) *Index {
	x := &Index{entries: entries}
	var all [][]byte
	for i := range entries {
		for _, p := range entries[i].Patterns {
			for _, lit := range p.literals {
				all = append(all, lit)
				x.entryOf = append(x.entryOf, i)
			}
		}
	}
	x.texts = texts.New(all)
	return x
}

// Possible adds the entries to list that have one of their plain texts in the line, in the order
// of the handbook. Only Entry.Find knows whether the error is really there. For all other entries,
// Find would return -1.
func (x *Index) Possible(line []byte, list []*Entry) []*Entry {
	var space [32]int // enough for nearly every line, without new memory
	found := x.texts.Find(line, space[:0])
	if len(found) == 0 {
		return list
	}
	for i, text := range found {
		found[i] = x.entryOf[text]
	}
	slices.Sort(found)
	for _, i := range slices.Compact(found) {
		list = append(list, &x.entries[i])
	}
	return list
}
