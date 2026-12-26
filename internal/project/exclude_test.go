package project

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExclude(t *testing.T) {
	for _, tt := range []struct {
		pattern string
		name    string // a "/" at the end means that it is a folder
		want    bool
	}{
		{"*.min.js", "app.min.js", true},
		{"*.min.js", "public/js/app.min.js", true},
		{"*.min.js", "app.js", false},
		{"fixtures", "a/fixtures/", true},
		{"fixtures", "a/fixtures", true},
		{"fixtures", "a/fixtures2/", false},
		{"fixtures/", "a/fixtures/", true},
		{"fixtures/", "a/fixtures", false},
		{"a/fixtures/", "a/fixtures/", true},
		{"a/fixtures/", "b/a/fixtures/", false},
		{"./app.js", "app.js", true},
		{"./app.js", "src/app.js", false},
		{"/app.js", "app.js", true},
		{"/app.js", "src/app.js", false},
		{"src/*.js", "src/app.js", true},
		{"src/*.js", "src/lib/app.js", false},
		{"src/*.js", "a/src/app.js", false},
		{"src/?.js", "src/a.js", true},
		{"src/?.js", "src/ab.js", false},
		{"src/[ab].js", "src/b.js", true},
		{"src/[^ab].js", "src/b.js", false},
		{"**", "a.js", true},
		{"**", "a/b/c/", true},
		{"**/demo.go", "demo.go", true},
		{"**/demo.go", "a/b/demo.go", true},
		{"a/**/demo.go", "a/demo.go", true},
		{"a/**/demo.go", "a/b/c/demo.go", true},
		{"a/**/demo.go", "b/demo.go", false},
		{"a/**/x/**/demo.go", "a/x/x/1/demo.go", true},
		{"a/**", "a/b", true},
		{"a/**", "a/b/c.go", true},
		{"a/**", "a", false},
		{"a/**", "a/", false},
		{"a/**", "ab/c", false},
		{"*", ".env", true},
		{".hidden/**", ".hidden/x.go", true},
		{"**/*.go", ".hidden/x.go", true},
		{"Examples", "examples/", false},
		// Written as on this system, so with "\" on Windows.
		{filepath.FromSlash("tests/fixtures/**"), "tests/fixtures/a.go", true},
		{filepath.FromSlash("./src/*.js"), "src/app.js", true},
		{filepath.FromSlash("fixtures/"), "a/fixtures/", true},
	} {
		exclude, err := ParseExclude([]string{tt.pattern})
		if err != nil {
			t.Errorf("%q: %v", tt.pattern, err)
			continue
		}
		name, dir := strings.CutSuffix(tt.name, "/")
		if got := exclude.Has(name, dir); got != tt.want {
			t.Errorf("%q and %q: %v, want %v", tt.pattern, tt.name, got, tt.want)
		}
	}
}

func TestExcludeInvalid(t *testing.T) {
	for _, pattern := range []string{"", "/", "./", ".", "..", "../x", "a//b", "[a", "a/[", "x/[a/b]", "[]"} {
		if _, err := ParseExclude([]string{"ok", pattern}); err == nil || !strings.Contains(err.Error(), "invalid --exclude pattern") {
			t.Errorf("%q: error %v", pattern, err)
		}
	}
}

func TestExcludeManyStars(t *testing.T) {
	exclude, err := ParseExclude([]string{strings.Repeat("**/a/", 50) + "b"})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if exclude.Has(strings.Repeat("a/", 500)+"c", false) || time.Since(start) > time.Second {
		t.Errorf("it matched, or took %v", time.Since(start))
	}
}
