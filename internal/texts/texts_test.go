package texts

import (
	"bytes"
	"math/rand/v2"
	"slices"
	"testing"
)

// one looks for each text alone.
func one(texts [][]byte, line []byte) (found []int) {
	for i, text := range texts {
		if len(text) > 0 && bytes.Contains(line, text) {
			found = append(found, i)
		}
	}
	return found
}

func all(s *Set, line []byte) []int {
	found := s.Find(line, nil)
	slices.Sort(found)
	return slices.Compact(found)
}

func TestFind(t *testing.T) {
	texts := [][]byte{
		[]byte("not found"), []byte("connection refused"), []byte("refused"), []byte("ERR"), []byte("é"), []byte(""),
		[]byte("not found"), []byte("\x00\xff\x00\xff"), []byte("aaaa"), []byte("aaaaaaab"),
	}
	s := New(texts)
	for line, want := range map[string][]int{
		"":                               nil,
		"no":                             nil,
		"not foun":                       nil,
		"not found":                      {0, 6},
		"x: connection refused":          {1, 2},
		"connection refuse":              nil,
		"onnection refused":              {2},
		"ERR":                            {3},
		"ERé":                            {4},
		"a\x00\xff\x00\xff":              {7},
		"aaa":                            nil,
		"aaaaaaaaab":                     {8, 9},
		"not founnot found not found ER": {0, 6},
	} {
		if got := all(s, []byte(line)); !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
	if got := New(nil).Find([]byte("anything"), []int{5}); !slices.Equal(got, []int{5}) {
		t.Errorf("without texts: got %v", got)
	}
}

// Few different letters make many texts that are nearly the same, and that overlap.
func TestFindManyTexts(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	random := func(letters, length int) []byte {
		text := make([]byte, length)
		for i := range text {
			text[i] = 'a' + byte(r.IntN(letters))
		}
		return text
	}
	for range 300 {
		letters := 1 + r.IntN(4)
		var texts [][]byte
		for range r.IntN(400) {
			texts = append(texts, random(letters, r.IntN(12)))
		}
		s := New(texts)
		for range 20 {
			line := random(letters, r.IntN(60))
			if got, want := all(s, line), one(texts, line); !slices.Equal(got, want) {
				t.Fatalf("%s in %q: got %v, want %v", line, texts, got, want)
			}
		}
	}
}
