package guard

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxScript is how much of a script is read. A longer one is no script that a person wrote.
const maxScript = 20 << 20

// comments are how a line starts that doesn't run.
var comments = map[string][]string{
	"Shell": {"#"}, "Python": {"#"}, "PowerShell": {"#"}, "Ruby": {"#"}, "Perl": {"#"}, "Linux": {"#"}, "PHP": {"#", "//"}, "JavaScript": {"//"},
	"Windows batch": {"::", "rem "}, "VBScript": {"'", "rem "}, "AppleScript": {"--"},
}

// continues is the sign at the end of a line that goes on in the next one.
var continues = map[string]string{"Shell": `\`, "Windows batch": "^", "PowerShell": "`"}

// scriptWarnings looks for the signs of the handbook in each line of a script. Each sign is given once,
// with its first line.
func scriptWarnings(r io.Reader, of string, signs []handbook.Sign) ([]Warning, error) {
	var out []Warning
	seen := map[string]bool{}
	first, whole := 0, ""
	look := func(number int, line string) {
		start := strings.ToLower(strings.TrimSpace(line)) + " "
		if slices.ContainsFunc(comments[of], func(c string) bool { return strings.HasPrefix(start, c) }) {
			return
		}
		for i := range signs {
			s := &signs[i]
			if !s.Finds(line) {
				continue
			}
			if !seen[s.Title] {
				seen[s.Title] = true
				out = append(out, Warning{ID: s.ID, Title: s.Title, Line: number, Code: strings.TrimSpace(line), Sign: s,
					Why: fmt.Sprintf("Line %d has a sign that malware often has. Good programs have it only sometimes.", number)})
			}
			return // the clearest reason is enough
		}
	}
	err := logs.EachLine(r, func(number int, line []byte) {
		if whole == "" {
			first = number
		}
		text := string(line)
		if sign := continues[of]; sign != "" && strings.HasSuffix(text, sign) && len(whole) < logs.MaxPiece {
			whole += strings.TrimSuffix(text, sign) + " "
			return
		}
		look(first, whole+text)
		whole = ""
	})
	if whole != "" {
		look(first, whole)
	}
	return out, err
}
