package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// Scam is a sign of a scam in a message, like "It wants a code from your phone".
type Scam struct {
	ID     string // like "scam/asks-for-a-code"
	Title  string
	Strong bool // nobody good writes this, so one such sign is enough
	Match  []*regexp.Regexp
	Except []*regexp.Regexp // not in a sentence that has this
	Scam   []string         // invented messages with the sign
	Fine   []string         // and without it
	Links  []string
	Why    string
	Check  string // how somebody finds out if the message is real. "" if there is nothing special
}

var scamFormat = format{
	keys:     []string{"strong", "match", "except", "scam", "fine"},
	quoted:   []string{"match", "except", "scam", "fine"},
	sections: []string{"Why"},
	more:     []string{"Check it like this"},
}

// LoadScams reads every file in handbook/scam/.
func LoadScams(files fs.FS) ([]Scam, error) {
	const dir = "handbook/scam"
	if _, err := fs.Stat(files, dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without them, like in the tests of other packages
	}
	return load(files, dir, func(id, text string) (Scam, error) { return ParseScam("scam/"+id, text) })
}

// ParseScam reads one sign of a scam.
func ParseScam(id, text string) (Scam, error) {
	d, err := scamFormat.parse(text)
	if err != nil {
		return Scam{}, err
	}
	if _, name, _ := strings.Cut(id, "/"); !familyID.MatchString(name) {
		return Scam{}, errors.New("the file must be in handbook/scam/, with only small letters, numbers and - in its name")
	}
	for _, key := range []string{"match", "scam", "fine", "links"} {
		if len(d.header[key]) == 0 {
			return Scam{}, fmt.Errorf("%s is missing", key)
		}
	}
	s := Scam{ID: id, Title: d.header["title"][0], Scam: d.header["scam"], Fine: d.header["fine"], Links: d.header["links"],
		Why: oneLine(d.sections["Why"]), Check: oneLine(d.sections["Check it like this"])}
	switch strong := d.header["strong"]; {
	case slices.Equal(strong, []string{"yes"}):
		s.Strong = true
	case len(strong) > 0:
		return Scam{}, errors.New("strong can only be yes. Leave the line out if it isn't")
	}
	for key, list := range map[string]*[]*regexp.Regexp{"match": &s.Match, "except": &s.Except} {
		for _, expr := range d.header[key] {
			re, err := regexp.Compile("(?i)" + expr)
			if err != nil {
				return Scam{}, fmt.Errorf("%s '%s' is not a valid regular expression: %w", key, expr, err)
			}
			if re.MatchString("") {
				return Scam{}, fmt.Errorf("%s '%s' finds every text", key, expr)
			}
			*list = append(*list, re)
		}
	}
	return s, nil
}

// MostScam is how long a message can be for Find, in bytes. A longer text is no message.
const MostScam = 10_000

// decimal is the point in 1.99. It ends no sentence, so Find reads it as a comma.
var decimal = regexp.MustCompile(`\.(\d)`)

// Find gives the places of the sign in a text, as pairs of a start and an end.
func (s *Scam) Find(text string) [][]int {
	if len(text) > MostScam {
		return nil
	}
	text = decimal.ReplaceAllString(text, ",$1") // as long as before
	var found [][]int
	for _, re := range s.Match {
		for _, at := range re.FindAllStringIndex(text, mostFound) {
			from, to := strings.LastIndexAny(text[:at[0]], ".!?\n")+1, len(text)
			if n := strings.IndexAny(text[at[1]:], ".!?\n"); n >= 0 {
				to = at[1] + n
			}
			if !slices.ContainsFunc(s.Except, func(re *regexp.Regexp) bool { return re.MatchString(text[from:to]) }) {
				found = append(found, at)
			}
		}
	}
	return found
}

const mostFound = 50 // nobody needs more to see the sign
