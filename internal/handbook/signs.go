package handbook

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// Sign is something that malware typically does, and good programs almost never.
type Sign struct {
	ID       string // like "guard/start/hidden-powershell"
	Title    string
	About    string // SignStart, SignInstall, SignPaste or SignPython
	Patterns Patterns
	Except   []*regexp.Regexp
	Unsafe   []string // commands with the sign
	Safe     []string // commands without it
	Links    []string
	Why      string // why it is suspicious
	Do       string // what to do now
}

// What a sign is about: the folder of its file.
const (
	SignStart   = "start"   // the command of a program that starts by itself
	SignInstall = "install" // a script that a package runs when it is installed
	SignPaste   = "paste"   // a command that a website wants somebody to paste, see guard.Pasted
	SignPython  = "python"  // a line that Python runs at each start, see guard.PythonStarts
)

var signFormat = format{
	keys:     []string{"match", "except", "unsafe", "safe"},
	quoted:   []string{"match", "except", "unsafe", "safe"},
	sections: []string{"Why it is suspicious", "What to do"},
}

// Finds says whether a command has the sign. Windows doesn't care about capital letters, so the
// patterns are in small letters and look at the command in small letters.
func (s *Sign) Finds(command string) bool {
	line := bytes.ToLower([]byte(command))
	return s.Patterns.Find(line) >= 0 && !slices.ContainsFunc(s.Except, func(re *regexp.Regexp) bool { return re.Match(line) })
}

// LoadSigns reads every file in handbook/guard/.
func LoadSigns(files fs.FS) ([]Sign, error) {
	const dir = "handbook/guard"
	if _, err := fs.Stat(files, dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without them, like in the tests of other packages
	}
	return load(files, dir, func(id, text string) (Sign, error) { return ParseSign("guard/"+id, text) })
}

// ParseSign reads one sign.
func ParseSign(id, text string) (Sign, error) {
	d, err := signFormat.parse(text)
	if err != nil {
		return Sign{}, err
	}
	parts := strings.Split(id, "/")
	if len(parts) != 3 || !slices.Contains([]string{SignStart, SignInstall, SignPaste, SignPython}, parts[1]) {
		return Sign{}, fmt.Errorf("the file must be in handbook/guard/%s/, handbook/guard/%s/, handbook/guard/%s/ or handbook/guard/%s/", SignStart, SignInstall, SignPaste, SignPython)
	}
	for _, key := range []string{"match", "unsafe", "safe", "links"} {
		if len(d.header[key]) == 0 {
			return Sign{}, fmt.Errorf("%s is missing", key)
		}
	}
	s := Sign{ID: id, Title: d.header["title"][0], About: parts[1], Unsafe: d.header["unsafe"], Safe: d.header["safe"], Links: d.header["links"],
		Why: d.sections["Why it is suspicious"], Do: d.sections["What to do"]}
	for _, expr := range slices.Concat(d.header["match"], d.header["except"]) {
		if capital.MatchString(escapedSign.ReplaceAllString(expr, "")) {
			return Sign{}, fmt.Errorf("'%s' has a capital letter: write it in small letters, it then finds both", expr)
		}
	}
	if s.Patterns, err = newPatterns(d.header["match"], 2); err != nil {
		return Sign{}, err
	}
	for _, expr := range d.header["except"] {
		re, err := regexp.Compile(expr)
		if err != nil {
			return Sign{}, fmt.Errorf("except '%s' is not a valid regular expression: %w", expr, err)
		}
		s.Except = append(s.Except, re)
	}
	return s, nil
}

var (
	capital     = regexp.MustCompile(`[A-Z]`)
	escapedSign = regexp.MustCompile(`\\.`) // like \S and \W, which are no letters
)
