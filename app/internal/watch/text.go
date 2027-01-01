package watch

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/app/internal/clean"
)

// signedSays has the words of the page for Start.Signed.
var signedSays = map[string]string{"yes": "Yes", "no": "No", "": "Not known"}

// Text gives the page Starts by itself as a text, for somebody who helps a friend and first asks what
// starts with the computer. It has the same words as the page, and what somebody should look at comes
// first. The extensions of the editors and the browsers are in it too, whatever tab somebody sees. name is
// a name for the file, and version is the one of Oopsdex. Oopsdex never sends it.
func (w *Watch) Text(version string) (text, name string, err error) {
	v := w.View() // its texts are already without secrets, see clean.Cleaner
	w.mu.Lock()
	looked := w.lookedAt
	w.mu.Unlock()
	if v.LookedAt == "" || looked.IsZero() {
		return "", "", &Problem{Says: "There is nothing to save yet, because Oopsdex is still looking."}
	}
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	part := func(title string) { line("\n%s\n%s", title, strings.Repeat("-", len(title))) }

	line("What starts by itself, from Oopsdex %s", version)
	line("\nRead this file before you send it to somebody. There can be private things in it, like the name")
	line("of a user in a folder. Your own folder is written as ~, but your name can be in other places.")
	line("Oopsdex never sends this file.")
	line("\nLast look: %s", w.day(looked))

	part("Programs")
	line("%s.", v.Starting.Text)
	n := 0
	program := func(title string, says []string, facts [][2]string, command string) {
		n++
		line("\n%d. %s", n, title)
		for _, s := range says {
			if s != "" {
				line("   %s", s)
			}
		}
		for _, fact := range facts {
			if fact[1] != "" {
				line("   %s: %s", fact[0], fact[1])
			}
		}
		if command != "" {
			line("   Command: %s", command)
		}
	}
	// As on the page: first what somebody should look at, then what is new, then the others.
	items := map[int]bool{}
	for _, i := range v.Items {
		if i.From == "" {
			continue // a program that was online. It is on the page Connections
		}
		items[i.ID] = true
		status := "Isn't there any more"
		if !i.Gone {
			status = upper(i.Short)
			if i.Off {
				status += ", turned off"
			}
		}
		signed := ""
		for _, s := range v.Starts {
			if s.Item == i.ID {
				signed = signedSays[s.Signed]
				break
			}
		}
		says := strings.TrimSpace(i.Name + " " + i.Says + ". " + plain(i.Why))
		if len(i.Also) > 0 {
			says += " " + strings.Join(i.Also, " ")
		}
		if i.Off {
			says += " Somebody turned it off, so it doesn't start right now. Anybody can turn it on again."
		}
		program(i.Name, []string{says, i.When}, [][2]string{{"Status", status}, {"Started by", i.From}, {"Signed", signed}, {"Runs", i.Script}, {"File changed", i.Changed}}, i.Command)
	}
	for _, fresh := range []bool{true, false} {
		for _, s := range v.Starts {
			if items[s.Item] || (s.New != "") != fresh {
				continue
			}
			status, since := "No warning sign", ""
			switch {
			case s.Off:
				status, since = "Turned off", s.New // the page has both, in the details
			case s.New != "":
				status = "New since " + s.New
			}
			program(s.Name, nil, [][2]string{{"Status", status}, {"New since", since}, {"Started by", s.From}, {"Signed", signedSays[s.Signed]}, {"Runs", s.Script}, {"File changed", s.Changed}}, s.Command)
		}
	}

	part("Editor extensions")
	if len(v.Editors) == 0 {
		line("Oopsdex found no editor with extensions.")
	} else {
		line("Extensions can read your code and your files.")
	}
	for _, ask := range []bool{true, false} {
		for _, e := range v.Editors {
			if (e.Mark == "ask") == ask {
				line("%s (%s): %s", strings.TrimSpace(e.Name), e.Editor, e.Says)
			}
		}
	}

	part("Browser extensions")
	lead := "These didn't come from the store, or a policy installed them. Oopsdex looks at Chrome, Edge, Brave and Firefox."
	if v.BrowsersClosed && len(v.Browsers) > 0 {
		lead += " It couldn't read all of them."
	}
	line("%s", lead)
	switch {
	case len(v.Browsers) > 0:
	case !v.BrowsersLooked:
		line("Oopsdex is looking.")
	case v.BrowsersClosed:
		line("Oopsdex couldn't read all of your browsers, so nobody knows. The files are under Not readable.")
	default:
		line("Oopsdex found none that came from outside the store.")
	}
	for _, unknown := range []bool{true, false} {
		for _, e := range v.Browsers {
			if (e.ID != 0) != unknown {
				continue
			}
			says := e.Says
			if e.ID == 0 {
				says += ", and you know it"
			}
			reads := "Only some websites"
			if e.All {
				reads = "All websites. So it sees your emails there, and what you type"
			}
			line("\n%s (%s): %s", e.Name, e.Browser, says)
			if e.Why != "" {
				line("   %s", e.Why)
			}
			for _, fact := range [][2]string{{"Profile", e.Profiles}, {"Folder", e.Folder}, {"May read", reads}} {
				if fact[1] != "" {
					line("   %s: %s", fact[0], fact[1])
				}
			}
		}
	}

	if len(v.Unread) > 0 {
		part("Not readable")
		line("Mostly, this needs an administrator. So nobody knows what is there.")
		for _, place := range v.Unread {
			line("%s", place)
		}
	}
	text = clean.ForFile(b.String(), w.o.Home, w.o.System)
	return text, "Oopsdex starts by itself " + looked.Format("2006-01-02 15.04") + ".txt", nil
}

// upper begins a text with a capital letter, like the page does.
func upper(text string) string {
	r, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return text
	}
	return string(unicode.ToUpper(r)) + text[size:]
}

// plain is a text of the handbook without its marks for code, on one line.
func plain(markdown string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(markdown, "`", "")), " ")
}
