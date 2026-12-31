package handbook

import (
	"os"
	"strings"
	"testing"
)

// TestHandbookGuides checks every file in handbook/guides/.
func TestHandbookGuides(t *testing.T) {
	list, err := LoadGuides(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{GuideOther}
	for _, k := range FamilyKinds {
		kinds = append(kinds, k.ID)
	}
	for _, kind := range kinds {
		if FindGuide(list, "guides/opened/"+kind) == nil {
			t.Errorf("handbook/guides/opened/%s.md is missing: what to do after such malware ran", kind)
		}
	}
	for _, g := range list {
		texts := []string{g.Title, g.Why}
		for _, s := range g.Steps {
			texts = append(texts, s.Title, s.Text)
		}
		// Nobody can promise this, and people stop too early when they read it.
		for _, promise := range []string{"you are safe", "is safe now", "is clean now", "computer is safe", "completely safe", "100%"} {
			if strings.Contains(strings.ToLower(strings.Join(texts, "\n")), promise) {
				t.Errorf("handbook/%s.md says %q. Nobody can know that, so say it in another way", g.ID, promise)
			}
		}
	}
}

func TestGuideTemplate(t *testing.T) {
	data, err := os.ReadFile("../../handbook/guides/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	g, err := ParseGuide("guides/windows/updates", string(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Steps) != 3 || g.Steps[1].Commands != "sudo ufw enable" || g.Steps[2].Link == "" || g.Opens == "" {
		t.Errorf("the template doesn't show every part: %+v", g)
	}
}

const goodGuide = `---
title: Turn it on
version: Windows 11
opens: 'windowsdefender:'
links: https://example.com/a
---

## Why it matters
It stops other computers from reaching
into yours.

## Steps
1. **Open it.** Click on Start,
   and type Windows Security.
2. **Type this.** Open the terminal first, please.
   ` + "```sh\n   one --now\n     two\n   ```" + `
   [Example: help](https://example.com/b)
`

func TestParseGuide(t *testing.T) {
	g, err := ParseGuide("guides/windows/firewall", goodGuide)
	if err != nil {
		t.Fatal(err)
	}
	if g.Folder() != "windows" || g.About() != "firewall" || g.Why != "It stops other computers from reaching into yours." {
		t.Errorf("got %+v", g)
	}
	want := []GuideStep{
		{Title: "Open it", Text: "Click on Start, and type Windows Security."},
		{Title: "Type this", Text: "Open the terminal first, please.", Commands: "one --now\n  two", Link: "https://example.com/b", LinkName: "Example: help"},
	}
	for i := range want {
		if g.Steps[i] != want[i] {
			t.Errorf("step %d: got %+v, want %+v", i+1, g.Steps[i], want[i])
		}
	}
}

func TestParseGuideProblems(t *testing.T) {
	for _, c := range []struct{ name, id, old, new, want string }{
		{"no folder", "guides/firewall", "", "", "must be in a folder"},
		{"unknown thing", "guides/windows/wifi", "", "", "must be one of these"},
		{"unknown kind", "guides/opened/scary", "", "", "must be a kind of malware"},
		{"version in opened", "guides/opened/worm", "", "", "has no version"},
		{"no version", "", "version: Windows 11\n", "", "version is missing"},
		{"no links", "", "links: https://example.com/a\n", "", "links is missing"},
		{"a program as page", "", "windowsdefender:", "file:///C:/Windows/System32/calc.exe", "isn't in the list"},
		{"a website as page", "", "windowsdefender:", "https://example.com", "isn't in the list"},
		{"a page of another system", "guides/macos/firewall", "", "", "isn't in the list"},
		{"a page with more behind it", "", "windowsdefender:", "windowsdefender: & calc", "isn't in the list"},
		{"short why", "", "It stops other computers from reaching\ninto yours.", "Important.", "one or two sentences"},
		{"one step", "", "2. **Type", "- **Type", "at least two"},
		{"wrong number", "", "2. **Type", "3. **Type", "its number is 3"},
		{"no title", "", "**Open it.** ", "", "short title in **bold**"},
		{"link in the text", "", "Open the terminal first, please.", "See [this](https://example.com/c) first.", "alone on its last line"},
		{"unencrypted link", "", "https://example.com/b", "http://example.com/b", "alone on its last line"},
		{"two links", "", "https://example.com/b)", "https://example.com/b)\n   [Two](https://example.com/c)", "only one"},
	} {
		t.Run(c.name, func(t *testing.T) {
			id := c.id
			if id == "" {
				id = "guides/windows/firewall"
			}
			_, err := ParseGuide(id, strings.Replace(goodGuide, c.old, c.new, 1))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}

func TestSettingsPage(t *testing.T) {
	for _, c := range []struct {
		address, system string
		want            bool
	}{
		{"ms-settings:windowsupdate", "windows", true},
		{"ms-settings:windowsupdate", "darwin", false},
		{"ms-settings:windowsupdate", "", false},
		{"ms-settings:somethingelse", "windows", false},
		{"calc.exe", "", false},
		{"", "", false},
		{"", "linux", false},
	} {
		if got := SettingsPage(c.address, c.system); got != c.want {
			t.Errorf("%q on %q: got %v", c.address, c.system, got)
		}
	}
}

func TestOpenedGuide(t *testing.T) {
	list := []Guide{{ID: "guides/opened/worm"}, {ID: "guides/opened/other"}}
	for kind, want := range map[string]string{"worm": "guides/opened/worm", "new-kind": "guides/opened/other", "": "guides/opened/other"} {
		if g := OpenedGuide(list, kind); g == nil || g.ID != want {
			t.Errorf("%q: got %+v, want %s", kind, g, want)
		}
	}
	if OpenedGuide(nil, "worm") != nil {
		t.Error("without a handbook, there is no guide")
	}
}
