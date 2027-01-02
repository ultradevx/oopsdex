package handbook

import (
	"strings"
	"testing"
)

func TestOwnPage(t *testing.T) {
	good := Family{ID: "malware/stealer/a", Title: "Example", Names: []string{"Other"}, Since: 2020, About: strings.Repeat("a", enoughText),
		Links: []string{"https://example.com/a", "https://www.example.org/b"}}
	if !OwnPage(good, false) {
		t.Error("a family with two sources, a year, a long text and another name needs its own page")
	}
	for name, change := range map[string]func(f *Family){
		"one website":    func(f *Family) { f.Links = []string{"https://example.com/a", "https://www.example.com/b"} },
		"no year":        func(f *Family) { f.Since = 0 },
		"a short text":   func(f *Family) { f.About = f.About[1:] },
		"no other names": func(f *Family) { f.Names = nil },
	} {
		f := good
		change(&f)
		if OwnPage(f, false) {
			t.Errorf("a family with %s gets its own page", name)
		}
	}
	good.Names = nil
	if !OwnPage(good, true) {
		t.Error("other malware that is named with it counts like another name")
	}
}

func TestHasName(t *testing.T) {
	for text, want := range map[string]bool{
		"It brings Lumma and others.": true, "Lumma": true, "It is LummaC2.": false, "A Pre-Lumma tool": false, "It has no name": false,
	} {
		if hasName(text, "Lumma") != want {
			t.Errorf("%q: want %v", text, want)
		}
	}
	if hasName("It uses a hook.", "hook") {
		t.Error("a short name is often a normal word")
	}
}

func TestMicrosoftName(t *testing.T) {
	const page = "https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Backdoor:MSIL/XWorm!MSR"
	for link, want := range map[string]string{page: "Backdoor:MSIL/XWorm!MSR", "https://www.microsoft.com/en-us/security/blog/": "", "https://example.com/?Name=a": ""} {
		if got := MicrosoftName(Family{Links: []string{"https://example.com", link}}); got != want {
			t.Errorf("%s: got %q, want %q", link, got, want)
		}
	}
}

func TestPagePath(t *testing.T) {
	for want, f := range map[string]Family{"malware/wacatac/": {ID: "names/wacatac"}, "malware/stealer/vidar/": {ID: "malware/stealer/vidar"}} {
		if got := f.PagePath(true); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if got := (&Family{ID: "malware/stealer/vidar"}).PagePath(false); got != "malware/stealer/#vidar" {
		t.Errorf("got %q", got)
	}
}
