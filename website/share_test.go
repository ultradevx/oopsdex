package main

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestShareCards(t *testing.T) {
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	card, err := loadShareCard()
	if err != nil {
		t.Fatal(err)
	}
	pictures, err := s.shareCards()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range append(append([]entry{}, s.Errors...), s.Checks...) {
		for _, r := range e.Title {
			if _, ok := card.big.places[r]; !ok {
				t.Errorf("%s: share/letters.html has no %q; add it there and run node letters.js", e.Path, r)
			}
		}
		picture, err := png.Decode(bytes.NewReader(pictures[e.Path+"/share.png"]))
		if err != nil {
			t.Fatalf("%s: %v", e.Path, err)
		}
		if size := picture.Bounds().Size(); size.X != 1200 || size.Y != 630 {
			t.Fatalf("%s: %v", e.Path, size)
		}
	}
}

func TestShareLines(t *testing.T) {
	card, err := loadShareCard()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range card.big.lines("a title with a VeryLongNameInCodeThatDoesNotFitOnOneLineAtAllEverEver") {
		if card.big.width(line) > textWidth {
			t.Errorf("%q is too wide", line)
		}
	}
}
