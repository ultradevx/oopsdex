package handbook

import (
	"os"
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
	}
}
