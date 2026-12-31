package cause

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// patterns returns all patterns of handbook/logs.json that are fast.
func (k *Knowledge) patterns() (all []*fast) {
	all = slices.Concat(k.jobs, k.places, k.own)
	for _, f := range k.fronts {
		all = append(all, f.pattern)
	}
	for _, s := range k.steps {
		all = append(all, s.pattern)
	}
	for _, l := range k.lines {
		all = append(all, l.pattern)
	}
	return all
}

// TestFast compares every pattern with the regexp of Go, on real lines and on parts of them.
func TestFast(t *testing.T) {
	files, err := filepath.Glob("testdata/*.*")
	if err != nil || len(files) < 10 {
		t.Fatal(files, err)
	}
	seen := map[string]bool{"": true, " ": true, "\n": true, "\xff": true, "✓ \xe2\x9c": true}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		err = logs.EachLine(f, func(number int, line []byte) {
			text := string(line[:min(len(line), 300)])
			seen[text] = true
			if number%5 == 0 {
				seen[strings.TrimLeft(text, " \t")] = true
				seen[text[len(text)/2:]] = true
				seen[text[:len(text)/2]] = true
			}
		})
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	all := load(t).patterns()
	for text := range seen {
		for _, f := range all {
			if got, want := f.Match([]byte(text)), f.Regexp.Match([]byte(text)); got != want {
				t.Fatalf("%s: %v for %q, want %v", f.Regexp, got, text, want)
			}
		}
	}
	for _, f := range all {
		if len(f.known) > maxStates {
			t.Errorf("%s keeps %d states", f.Regexp, len(f.known))
		}
	}
}

func FuzzFast(f *testing.F) {
	patterns := []string{`^a+$`, `\bError\b`, `a\B`, `^\s*(?:x|ä)[^\d]*\d$`, `a.*b.*c.*d`, `$`, `^$`, `[^a]`, `(?i)k`, `(?m)^b$`, `✓|x{2,3}`, `(?:a|b)*?c`}
	var all []*fast
	for _, p := range patterns {
		all = append(all, newFast(regexp.MustCompile(p)))
	}
	all = append(all, load(f).patterns()...)
	f.Add([]byte("a Error: ä 5"))
	f.Add([]byte("xx\nb\nK\xff✓"))
	f.Fuzz(func(t *testing.T, line []byte) {
		for _, f := range all {
			if got, want := f.Match(line), f.Regexp.Match(line); got != want {
				t.Fatalf("%s: %v for %q, want %v", f.Regexp, got, line, want)
			}
		}
	})
}

// A pattern with very many states must still be right, and not keep all of them.
func TestFastForgets(t *testing.T) {
	f := newFast(regexp.MustCompile(`[ab]*a[ab]{12}$`))
	for n := range 3000 {
		text := make([]byte, 16)
		for i := range text {
			text[i] = "ab"[(n>>(i%12)^i*n>>3)&1]
		}
		if got, want := f.Match(text), f.Regexp.Match(text); got != want {
			t.Fatalf("%v for %s, want %v", got, text, want)
		}
	}
	if len(f.known) > maxStates {
		t.Errorf("it keeps %d states", len(f.known))
	}
}
