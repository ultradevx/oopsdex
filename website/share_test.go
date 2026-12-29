package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

// TestPictures draws the picture of every entry. To look at them, run "go run ./website" and open
// one in website/public.
func TestPictures(t *testing.T) {
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	if err := s.addPictures(files); err != nil {
		t.Fatal(err)
	}
	if want := len(s.Errors) + len(s.Checks); len(files) != want {
		t.Errorf("%d pictures for %d entries", len(files), want)
	}
	seen := map[string]string{}
	for name, data := range files {
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width != 1200 || config.Height != 630 {
			t.Errorf("%s: %d x %d (%v)", name, config.Width, config.Height, err)
		}
		if len(data) > 100<<10 {
			t.Errorf("%s has %d KB", name, len(data)>>10)
		}
		if other := seen[string(data)]; other != "" {
			t.Errorf("%s and %s are the same picture", name, other)
		}
		seen[string(data)] = name
	}
}

// TestPictureText checks that every text fits into its place, whatever somebody writes.
func TestPictureText(t *testing.T) {
	a, err := newArtist()
	if err != nil {
		t.Fatal(err)
	}
	if len(a.palette) > 256 {
		t.Errorf("%d colors", len(a.palette))
	}
	for _, style := range []string{"large", "medium", "small", "label", "code"} {
		f := a.styles[style]
		for r := '!'; r <= '~'; r++ {
			if f.Letters[string(r)][2] == 0 {
				t.Errorf("%s has no %q", style, r)
			}
		}
		for _, text := range []string{"", "a", "Laravel can't reach the database server", strings.Repeat("x", 200), "a " + strings.Repeat("W", 50) + " b"} {
			lines := f.lines(text, 700)
			for _, line := range lines {
				if f.width(line) > 700 {
					t.Errorf("%s: %q is too wide", style, line)
				}
			}
			if got := strings.Join(lines, ""); strings.ReplaceAll(got, " ", "") != strings.ReplaceAll(text, " ", "") {
				t.Errorf("%s: %q became %q", style, text, lines)
			}
		}
	}
	// 70 letters are the most that a title can have. Letters that we don't have become "?".
	long := entry{Path: "errors/js/node/x", Title: strings.Repeat("WWWWWW ", 10), Message: strings.Repeat("日本 ", 200)}
	if _, err := a.picture(long); err != nil {
		t.Error(err)
	}
	// Every title in the handbook needs at most three lines.
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range append(s.Errors, s.Checks...) {
		if n := len(a.styles["small"].lines(e.Title, shareRight-shareLeft)); n > 3 {
			t.Errorf("%s: the title needs %d lines", e.Path, n)
		}
	}
}
