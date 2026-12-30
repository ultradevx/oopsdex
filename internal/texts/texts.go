// Package texts looks for many texts in a line at once. One search after the other would get
// slower with every text that somebody adds.
package texts

import (
	"bytes"
	"encoding/binary"
)

const (
	// size is how many bytes of a text the search looks at first. They fit into one number, so
	// comparing them is one step.
	size = 4

	filterBits = 16 // for a filter of 8 KB, which stays in the fastest memory of a processor
	tableBits  = 12
)

// Set is a list of texts to look for. It never changes, so several goroutines can use it.
//
// From each text, it takes the four bytes that the fewest other texts have. At every place of a
// line, the filter says whether four such bytes can start there. That is almost never true, and
// only then the texts themselves are compared.
type Set struct {
	texts  [][]byte
	filter [1 << filterBits / 64]uint64
	table  [1 << tableBits]int32 // the first of pieces for these bytes, or 0
	pieces []piece
	short  []int // texts that are too short for this, which are looked for one by one
}

// piece is the part of a text that the search looks for.
type piece struct {
	bytes uint32
	text  int
	at    int   // where the piece is in the text
	next  int32 // another one with the same place in the table, or 0
}

// New makes a Set. An empty text is never found.
func New(texts [][]byte) *Set {
	s := &Set{texts: texts, pieces: make([]piece, 1, len(texts)+1)}
	count := make([]uint16, 1<<tableBits) // how often four bytes are in the texts
	for _, text := range texts {
		for i := 0; i+size <= len(text); i++ {
			if n := &count[place(load(text[i:]), tableBits)]; *n < 1<<16-1 {
				*n++
			}
		}
	}
	for number, text := range texts {
		if len(text) < size {
			if len(text) > 0 {
				s.short = append(s.short, number)
			}
			continue
		}
		best, fewest := 0, uint16(1<<16-1)
		for i := 0; i+size <= len(text); i++ {
			if n := count[place(load(text[i:]), tableBits)]; n < fewest {
				best, fewest = i, n
			}
		}
		p := piece{bytes: load(text[best:]), text: number, at: best}
		bit, first := place(p.bytes, filterBits), &s.table[place(p.bytes, tableBits)]
		s.filter[bit/64] |= 1 << (bit % 64)
		p.next, *first = *first, int32(len(s.pieces))
		s.pieces = append(s.pieces, p)
	}
	return s
}

// Find adds the numbers of the texts that are in the line to found, in any order. A text that is
// there twice can be added twice.
func (s *Set) Find(line []byte, found []int) []int {
	for _, number := range s.short {
		if bytes.Contains(line, s.texts[number]) {
			found = append(found, number)
		}
	}
	for i := 0; i+size <= len(line); i++ {
		four := load(line[i:])
		if bit := place(four, filterBits); s.filter[bit/64]&(1<<(bit%64)) != 0 {
			found = s.compare(line, i, four, found)
		}
	}
	return found
}

// compare adds the texts whose piece is at this place of the line.
func (s *Set) compare(line []byte, i int, four uint32, found []int) []int {
	for n := s.table[place(four, tableBits)]; n != 0; n = s.pieces[n].next {
		p := &s.pieces[n]
		if p.bytes == four && i >= p.at && bytes.HasPrefix(line[i-p.at:], s.texts[p.text]) {
			found = append(found, p.text)
		}
	}
	return found
}

func load(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }

// place spreads four bytes over a table with 1<<bits places.
func place(four uint32, bits int) uint32 { return four * 0x9E3779B1 >> (32 - bits) }
