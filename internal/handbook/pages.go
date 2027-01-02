package handbook

import (
	"net/url"
	"slices"
	"strings"
)

// Which page of our website explains a family of malware. The website and bot/export.go use it.

// PagePath is where the website explains it: its own page, or its line on the page of its kind.
func (f *Family) PagePath(own bool) string {
	if name, ok := strings.CutPrefix(f.ID, "names/"); ok {
		return "malware/" + name + "/"
	}
	if own {
		return f.ID + "/"
	}
	return "malware/" + f.Kind() + "/#" + f.Anchor()
}

// Anchor is the place of a family on the page of its kind, like "lumma-stealer".
func (f *Family) Anchor() string { return f.ID[strings.LastIndex(f.ID, "/")+1:] }

// enoughText is how many letters a family needs for its own page: two full sentences.
const enoughText = 110

// OwnPage is the rule for a page of its own. Google calls hundreds of nearly empty pages "scaled content", and shows
// none of them. So a family needs two websites that write about it, its year, two full sentences, and something that
// its line in the list doesn't have: another name, a name of a file, or a tie to other malware.
func OwnPage(f Family, tied bool) bool {
	if len(f.More) > 0 { // somebody wrote a long text about it
		return true
	}
	return websites(f.Links) >= 2 && f.Since > 0 && len([]rune(f.About)) >= enoughText &&
		(len(f.Names) > 0 || len(f.Traces) > 0 || tied || MicrosoftName(f) != "")
}

func websites(links []string) int {
	seen := map[string]bool{}
	for _, link := range links {
		seen[Website(link)] = true
	}
	return len(seen)
}

// Website is the name of the website behind a link.
func Website(link string) string {
	address, err := url.Parse(link)
	if err != nil {
		return link
	}
	return strings.TrimPrefix(address.Host, "www.")
}

// MicrosoftName is how Microsoft Defender writes the name of a family, like "Backdoor:MSIL/AsyncRAT". It is a part of
// the address of its page at Microsoft, so we only know it if that is a source. "" if we don't know it.
func MicrosoftName(f Family) string {
	for _, link := range f.Links {
		if address, err := url.Parse(link); err == nil && Website(link) == "microsoft.com" && strings.Contains(address.Path, "malware-encyclopedia") {
			return address.Query().Get("Name")
		}
	}
	return ""
}

// NamedTogether finds families whose text names another one, like "It brings stealers such as Lumma Stealer". Both get
// the other one.
func NamedTogether(families []Family) map[string][]string {
	named := map[string][]string{}
	add := func(from, to string) {
		if !slices.Contains(named[from], to) {
			named[from] = append(named[from], to)
		}
	}
	for _, f := range families {
		for _, other := range families {
			if f.ID != other.ID && hasName(f.About, other.Title) {
				add(f.ID, other.ID)
				add(other.ID, f.ID)
			}
		}
	}
	return named
}

// hasName says whether a text has this name as a whole word. Short names are often normal words, so they don't count.
func hasName(text, name string) bool {
	at := strings.Index(text, name)
	if len(name) < 5 || at < 0 {
		return false
	}
	const inWord = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"
	before, after := text[:at], text[at+len(name):]
	return !strings.ContainsAny(before[max(0, len(before)-1):], inWord) && !strings.ContainsAny(after[:min(1, len(after))], inWord)
}
