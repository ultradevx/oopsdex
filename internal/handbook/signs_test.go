package handbook

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// TestSigns checks the real files: each example must be right, and each pattern needs one.
func TestSigns(t *testing.T) {
	signs, err := LoadSigns(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if len(signs) == 0 {
		t.Fatal("there are no signs")
	}
	for i := range signs {
		s := &signs[i]
		t.Run(s.ID, func(t *testing.T) {
			for _, command := range s.Unsafe {
				if !s.Finds(command) {
					t.Errorf("it doesn't find this command: %s", command)
				}
			}
			for _, command := range s.Safe {
				for j := range signs {
					if signs[j].About == s.About && signs[j].Finds(command) {
						t.Errorf("%s finds this command, which is fine: %s", signs[j].ID, command)
					}
				}
			}
			for _, p := range s.Patterns {
				if !slices.ContainsFunc(s.Unsafe, func(c string) bool { return p.re.MatchString(strings.ToLower(c)) }) {
					t.Errorf("no unsafe example matches '%s'; add one that does", p.re)
				}
			}
		})
	}
}

func TestParseSign(t *testing.T) {
	const id = "guard/start/hidden"
	const good = `---
title: It hides
match: 'mshta\s+http'
except: 'example\.com'
unsafe: 'mshta http://203.0.113.24'
safe: 'mshta http://example.com'
links: https://attack.mitre.org/techniques/T1218/005/
---

## Why it is suspicious
It hides.

## What to do
1. Scan it.
`
	s, err := ParseSign(id, good)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Finds("MSHTA.exe HTTP://a") && !s.Finds("MSHTA HTTP://a") || s.Finds("mshta http://example.com") || s.About != SignStart || s.Why != "It hides." {
		t.Errorf("got %+v", s)
	}
	for _, bad := range [][3]string{
		{"match: 'mshta", "match: 'Mshta", "capital letter"},
		{"except: 'example\\.com'", "except: 'example('", "except 'example('"},
		{"safe: 'mshta http://example.com'\n", "", "safe is missing"},
		{"## What to do\n1. Scan it.\n", "", "What to do"},
	} {
		if _, err := ParseSign(id, strings.Replace(good, bad[0], bad[1], 1)); err == nil || !strings.Contains(err.Error(), bad[2]) {
			t.Errorf("%q → %q gives the error %v, want %q", bad[0], bad[1], err, bad[2])
		}
	}
	if _, err := ParseSign("guard/other/hidden", good); err == nil || !strings.Contains(err.Error(), "must be in") {
		t.Errorf("a file in the wrong folder gives the error %v", err)
	}
}
