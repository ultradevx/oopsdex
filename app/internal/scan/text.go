package scan

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/watch"
)

// Text gives the last result of a tab as a text, for somebody who wants to show it to another person. It has the same words
// as the page, and name is a name for the file. version is the one of Oopsdex.
func (s *Scan) Text(tab Tab, version string) (text, name string, err error) {
	s.mu.Lock()
	last, busy := s.last[tab], s.running != nil
	s.mu.Unlock()
	if last == nil || busy || tab == TabDownloads {
		return "", "", &watch.Problem{Says: "There is no result to save right now."}
	}
	v, r := s.View(tab), last.report
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	part := func(title string) { line("\n%s\n%s", title, strings.Repeat("-", len(title))) }

	line("Result of a scan with Oopsdex %s", version)
	line("\nRead this file before you send it to somebody. It has names of files and folders of this")
	line("computer. Your own folder is written as ~, but your name can be in other places.")
	line("\nEnded:              %s", r.Ended.Format("2 January 2006, 15:04"))
	antivirus := "none looked at the files"
	if r.Antivirus != "" {
		antivirus = s.o.Clean.Name(r.Antivirus)
	}
	line("Antivirus program:  %s", antivirus)

	part("Result")
	line("%s.", strings.TrimSuffix(v.Title, "."))
	for _, says := range []string{v.Text, v.Known} {
		if says != "" {
			line("%s", says)
		}
	}
	if len(v.Findings) > 0 {
		part("What it found")
	}
	for n, f := range v.Findings {
		if n > 0 {
			line("")
		}
		line("%d. %s", n+1, f.Title)
		for _, says := range []string{f.Calls, f.About, f.Note} {
			if says != "" {
				line("   %s", says)
			}
		}
		for _, why := range f.Reasons {
			line("   - %s. %s", strings.TrimSuffix(why.Title, "."), why.Why)
			for _, more := range [][2]string{{"Command", why.Code}, {"Runs", why.Script}, {"Started by", why.From}} {
				if more[1] != "" {
					line("     %s: %s", more[0], more[1])
				}
			}
		}
		for _, fact := range f.Facts {
			if fact.Name == cameFrom {
				continue // its address says which website somebody visited, and can have a name in it
			}
			line("   %s: %s", fact.Name, fact.Text)
		}
	}
	missed := func(title string, list []Missed) {
		if len(list) > 0 {
			part(title)
		}
		for _, m := range list {
			line("%s: %s. %s", m.Where, m.Count, m.Why)
			for _, file := range m.Files {
				line("   %s", file)
			}
			if m.More > 0 {
				line("   and %d more", m.More)
			}
		}
	}
	missed("Where nobody knows whether there is malware", v.Missed)
	if len(v.Extensions) > 0 {
		part("Extensions of an editor that came from a file")
		for _, e := range v.Extensions {
			line("%s (%s)", e.Name, e.Editor)
		}
	}
	if len(v.Parts) > 0 {
		part("What Oopsdex looked at")
		for _, p := range v.Parts {
			line("%s: %s", p.Title, p.Text)
		}
	}
	missed("What it left out on purpose", v.Left)

	text = b.String()
	if home := strings.TrimRight(s.o.Home, `/\`); home != "" {
		// Windows doesn't care about capital letters in a path. After the folder, the name must be over: sara isn't sarah.
		own := regexp.MustCompile(`(?im)` + regexp.QuoteMeta(home) + `([/\\"'\s]|$)`)
		text = own.ReplaceAllString(text, "~$1")
	}
	if s.o.System == "windows" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text, "Oopsdex scan " + r.Ended.Format("2006-01-02 15.04") + ".txt", nil
}
