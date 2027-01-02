// Package clean makes text from outside ready for the pages: names of files and programs, commands, and
// what other programs say. Strangers choose these names, and some of them want to look like another one.
package clean

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

const (
	// MostName is how long a name can get. It still fits into a title.
	MostName = 60
	// MostText is how long every other text can get.
	MostText = 2000
	// mostRead is how much of the start and of the end of a text Cut reads. For a text of 1 MB, it takes a
	// second to hide the secrets.
	mostRead = 4000
)

// Cleaner makes texts ready, and remembers the last ones. Its methods can be called at the same time.
type Cleaner struct {
	checks []handbook.Check // for hiding secrets

	mu    sync.Mutex
	ready map[string]string
}

// New makes a Cleaner. It hides the secrets that these checks find.
func New(checks []handbook.Check) *Cleaner {
	return &Cleaner{checks: checks, ready: map[string]string{}}
}

// Name is for a name.
func (c *Cleaner) Name(text string) string { return c.Cut(text, MostName) }

// Text is for everything else.
func (c *Cleaner) Text(text string) string { return c.Cut(text, MostText) }

// Cut gives a text without secrets, without signs that nobody sees or that change the order of the letters, and with
// most letters at most. The end stays, because it can be the important part, like in "invoice.pdf.exe".
func (c *Cleaner) Cut(text string, most int) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	text = ends(text)
	key := fmt.Sprint(most, " ", text)
	if ready, ok := c.ready[key]; ok {
		return ready
	}
	hide := redact.New(c.checks)                                  // a new one: it remembers that a private key began
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // it's their own computer
	letters := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Bidi_Control, unicode.Other_Default_Ignorable_Code_Point) {
			return '?'
		}
		return r
	}, hide.Line(text)))
	if len(letters) > most {
		end := most / 3
		letters = slices.Concat(letters[:most-1-end], []rune("…"), letters[len(letters)-end:])
	}
	if len(c.ready) > 5000 {
		clear(c.ready)
	}
	c.ready[key] = string(letters)
	return string(letters)
}

// ends leaves the middle of a very long text out. A word at the cut goes too: half of a secret would
// not be found.
func ends(text string) string {
	if len(text) <= 2*mostRead {
		return text
	}
	start, end := text[:mostRead], text[len(text)-mostRead:]
	if i := strings.LastIndexByte(start, ' '); i > 0 {
		start = start[:i]
	}
	if i := strings.IndexByte(end, ' '); i >= 0 {
		end = end[i:]
	}
	return strings.ToValidUTF8(start+" … "+end, "")
}

// ForFile makes a text ready for a file that somebody shows to another person. The folder of the user
// becomes ~, and on Windows (system is like runtime.GOOS) the lines end in a way that the old Notepad shows.
func ForFile(text, home, system string) string {
	if home = strings.TrimRight(home, `/\`); home != "" {
		// Windows doesn't care about capital letters in a path. After the folder, the name must be over: sara isn't sarah.
		own := regexp.MustCompile(`(?im)` + regexp.QuoteMeta(home) + `([/\\"'\s]|$)`)
		text = own.ReplaceAllString(text, "~$1")
	}
	if system == "windows" {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	}
	return text
}

// Sentence makes a sentence of a text that begins small, like the one of an error.
func Sentence(text string) string {
	letters := []rune(strings.TrimSpace(text))
	if len(letters) == 0 {
		return ""
	}
	letters[0] = unicode.ToUpper(letters[0])
	out := string(letters)
	if !strings.HasSuffix(out, ".") {
		out += "."
	}
	return out
}
