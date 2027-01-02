package handbook

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const goodChange = `---
title: Everybody is logged out
old: Laravel 12
new: Laravel 13
hits:
  - an updated app
  - a new app
links: https://laravel.com/docs/13.x/upgrade
---

## What happens
The name of the cookie is another one.

## Example
` + "```php\n'cookie' => 'x'\n```" + `

## Fix
1. Keep the old name.

## Why it changed
We don't know.
`

func TestParseChange(t *testing.T) {
	const id = "updates/php/laravel-13/logged-out"
	c, err := ParseChange(id, goodChange)
	if err != nil {
		t.Fatal(err)
	}
	if c.Old != "Laravel 12" || c.New != "Laravel 13" || len(c.Hits) != 2 || c.Why != "We don't know." || c.Page() != "updates/laravel-13/#logged-out" {
		t.Errorf("got %+v, page %s", c, c.Page())
	}
	for _, bad := range [][3]string{
		{"old: Laravel 12\n", "", "old is missing"},
		{"new: Laravel 13\n", "new:\n  - Laravel 13\n  - Laravel 14\n", "only have one value"},
		{"- a new app", "- every app", `hits can't be "every app"`},
		{"- a new app", "- an updated app", "twice"},
		{"links: https://laravel.com/docs/13.x/upgrade\n", "", "links"},
		{"1. Keep", "Keep", "numbered steps"},
		{"## Why it changed\nWe don't know.\n", "", "Why it changed"},
	} {
		if _, err := ParseChange(id, strings.Replace(goodChange, bad[0], bad[1], 1)); err == nil || !strings.Contains(err.Error(), bad[2]) {
			t.Errorf("%q → %q gives the error %v, want %q", bad[0], bad[1], err, bad[2])
		}
	}
	if _, err := ParseChange("updates/logged-out", goodChange); err == nil || !strings.Contains(err.Error(), "folders") {
		t.Errorf("a file in the wrong folder gives the error %v", err)
	}
}

// TestChanges checks the real files. Each one needs a test that still fits its fix.
func TestChanges(t *testing.T) {
	changes, err := LoadChanges(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if c.Proof == nil {
			t.Errorf("%s has no test, or its fix has changed since the test: labs/run.sh --save", c.ID)
		}
		if c.Look != nil {
			testLook(t, c.Look)
		}
		if c.Fixed != nil {
			testLook(t, c.Fixed)
			for _, line := range c.Look.Unsafe {
				if c.Fixed.Finds([]byte(line)) {
					t.Errorf("%s takes this line for the fix: %s", c.ID, line)
				}
			}
		}
	}
}

// testLook checks that the lines of a project are found as the examples say.
func testLook(t *testing.T, c *Check) {
	t.Helper()
	for _, line := range c.Unsafe {
		if !c.Finds([]byte(line)) {
			t.Errorf("%s doesn't find this line: %s", c.ID, line)
		}
	}
	for _, line := range c.Safe {
		if c.Finds([]byte(line)) {
			t.Errorf("%s finds this line, which isn't hit: %s", c.ID, line)
		}
	}
	for _, p := range c.Patterns {
		if !slices.ContainsFunc(c.Unsafe, p.re.MatchString) {
			t.Errorf("%s: no unsafe example matches '%s'; add one that does", c.ID, p.re)
		}
	}
	for _, re := range c.Except {
		if !slices.ContainsFunc(c.Safe, re.MatchString) {
			t.Errorf("%s: no safe example needs the except '%s'; add one or remove it", c.ID, re)
		}
	}
}

func TestParseLook(t *testing.T) {
	const id = "updates/php/laravel-13/logged-out"
	const look = "files: '*.php'\nmatch: 'Cache::put'\nexcept: 'toArray'\nunsafe: 'Cache::put(1)'\nsafe: 'Cache::put(toArray)'\n"
	with := func(look string) (Change, error) {
		return ParseChange(id, strings.Replace(goodChange, "old: Laravel 12\n", "old: Laravel 12\n"+look, 1))
	}
	c, err := with(look)
	if err != nil || c.Look == nil || c.Look.ID != id || !c.Look.Reads("app/Shop.php") {
		t.Fatalf("got %+v, %v", c.Look, err)
	}
	testLook(t, c.Look)
	const fixed = "fixed-in: '*.css'\nfixed: 'hover'\nfixed-line: 'hover'\n"
	if c, err := with(look + fixed); err != nil || c.Fixed == nil || !c.Fixed.Reads("app.css") {
		t.Errorf("with the fix: %+v, %v", c.Fixed, err)
	}
	for text, want := range map[string]string{fixed: "fixed needs match", look + "fixed: 'hover'\n": "fixed-in", look + strings.Replace(fixed, "*.css", "*", 1): "fixed-in must say"} {
		if _, err := with(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q gives the error %v, want %q", text, err, want)
		}
	}
	if c, err := with(""); err != nil || c.Look != nil {
		t.Errorf("without the keys: %+v, %v", c.Look, err)
	}
	for _, bad := range [][3]string{
		{"files: '*.php'\n", "", "files is missing"},
		{"safe: 'Cache::put(toArray)'\n", "", "safe is missing"},
		{"'*.php'", "'*'", "which files to read"},
		{"'Cache::put'", "'Cache::put('", "regular expression"},
		{"'toArray'", "'toArray('", "except 'toArray('"},
	} {
		if _, err := with(strings.Replace(look, bad[0], bad[1], 1)); err == nil || !strings.Contains(err.Error(), bad[2]) {
			t.Errorf("%q → %q gives the error %v, want %q", bad[0], bad[1], err, bad[2])
		}
	}
}
