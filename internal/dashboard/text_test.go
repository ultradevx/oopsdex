package dashboard

import (
	"slices"
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	for text, want := range map[string]int{
		"abc": 3, "é": 1, "e\u0301": 1, "支付": 4, "🚀": 2, "한글": 4, "…·─●": 4, "ｱ": 1, "": 0,
	} {
		if got := width(text); got != want {
			t.Errorf("width(%q) = %d, want %d", text, got, want)
		}
	}
	if !slices.IsSortedFunc(wide, func(a, b [2]rune) int { return int(a[1] - b[0]) }) {
		t.Error("the table of wide characters must be sorted, or the search in it fails")
	}
}

func TestClean(t *testing.T) {
	for text, want := range map[string]string{
		"a\tb": "a b", "a\nb": "a?b", "\x1b[31m": "?[31m", "a\u202eb": "ab", "⚠\ufe0f": "⚠",
		"👨\u200d👩": "👨👩", "a\xffb": "a\ufffdb", "ok 支付": "ok 支付",
	} {
		if got := clean(text); got != want {
			t.Errorf("clean(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCut(t *testing.T) {
	if got := (line{{"支付网关", plain}}).cut(6).String(); got != "支付…" {
		t.Errorf("got %q", got)
	}
	if got := cutPath("app/Http/Controllers/OrderController.php:5", 24); got != "…s/OrderController.php:5" {
		t.Errorf("got %q", got)
	}
}

func lines(list []line) string {
	var out []string
	for _, l := range list {
		out = append(out, l.String())
	}
	return strings.Join(out, "\n")
}

func TestWrap(t *testing.T) {
	for _, tt := range []struct {
		text    string
		columns int
		want    string
	}{
		{"one two three", 7, "one two\nthree"},
		{"https://example.com/a b", 10, "https://ex\nample.com/\na b"},
		{"支付网关", 5, "支付\n网关"},
		{"", 5, ""},
	} {
		if got := lines((line{{tt.text, plain}}).wrap(tt.columns)); got != tt.want {
			t.Errorf("wrap(%q, %d) = %q, want %q", tt.text, tt.columns, got, tt.want)
		}
	}
}

func TestMarkdown(t *testing.T) {
	const text = "One line\nand its end.\n\n1. Do this:\n   `run me`\n   - more\n2. Write a long line that ends\n   here:\n   ```sh\n   a  b\n     c\n   ```"
	const want = "One line and its end.\n\n1. Do this:\n   run me\n   - more\n2. Write a long line that\n   ends here:\n   a  b\n     c"
	if got := lines(markdown(text, 26, true)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if got := lines(markdown("run `a`", 26, false)); got != "run `a`" {
		t.Errorf("without colors, the marks must stay: %q", got)
	}
	for _, tt := range [][2]string{
		{"Open **Project > Settings** or **`a.b`**.", "Open Project > Settings or a.b."},
		{"Use `**/*.md` and **this**", "Use **/*.md and this"},
		{"char **names = x", "char **names = x"},
	} {
		if got := lines(markdown(tt[0], 80, true)); got != tt[1] {
			t.Errorf("%q: got %q, want %q", tt[0], got, tt[1])
		}
	}
	if got := lines(markdown("Use `**/*.md` and **this**, `x", 80, false)); got != "Use `**/*.md` and this, `x" {
		t.Errorf("without colors, only the stars go: %q", got)
	}
}

// A label is a line of its own below its step, and one color says the same as its sign.
func TestLabels(t *testing.T) {
	const text = "1. Do this:\n   `run me`  \n   ✓ Fixed it on Linux, with Go 1.27\n2. Or this:\n   - a\n   - b\n\n   ○ Not tested yet\n\nGood luck."
	const want = "1. Do this:\n   run me\n   ✓ Fixed it on Linux,\n     with Go 1.27\n2. Or this:\n   - a\n   - b\n\n   ○ Not tested yet\n\nGood luck."
	rows := markdown(text, 24, true)
	if got := lines(rows); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	looks := map[style]string{}
	for _, row := range rows {
		for _, s := range row {
			looks[s.style] += s.text + "|"
		}
	}
	if looks[green] != "✓ Fixed it on Linux,|  with Go 1.27|" || looks[faint] != "○ Not tested yet|" {
		t.Errorf("green is %q and faint is %q", looks[green], looks[faint])
	}

	rows = markdown("1. Do this  \n   ✓ Works with Go 1.26 and 1.27. ✗ Doesn't work with 1.25.", 40, true)
	if got := lines(rows); got != "1. Do this\n   ✓ Works with Go 1.26 and 1.27. ✗\n     Doesn't work with 1.25." {
		t.Errorf("a line about several versions is\n%s", got)
	}
	if first := rows[1]; len(first) != 3 || first[1].style != green || first[2] != (span{"✗", red}) {
		t.Errorf("the half that doesn't work must be red: %v", first)
	}
}
