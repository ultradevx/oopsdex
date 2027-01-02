package guard

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/reveal"
)

// maxScript is how much of a script is read. A longer one is no script that a person wrote, or it has a
// program behind its lines.
const maxScript = 20 << 20

// maxCode is the most of a line that is shown.
const maxCode = 500

// comments are how a line starts that doesn't run.
var comments = map[string][]string{
	"Shell": {"#"}, "Python": {"#"}, "PowerShell": {"#"}, "Ruby": {"#"}, "Perl": {"#"}, "Linux": {"#"}, "PHP": {"#", "//"}, "JavaScript": {"//"},
	"Windows batch": {"::", "rem "}, "VBScript": {"'", "rem "}, "VBA": {"'", "rem "}, "AppleScript": {"--"},
	"": {"#"}, // a text that doesn't say what it is, like "install"
}

// ends are signs in a line that look like a comment, but after them something runs. Most of them end a
// longer comment that began in another line.
var ends = map[string][]string{
	"PowerShell": {"#>"}, "JavaScript": {"*/"}, "PHP": {"*/", "?>", "#["}, "Python": {`"""`, "'''"}, "Windows batch": {"&", "|"},
}

// continues is the sign at the end of a line that goes on in the next one.
var continues = map[string]string{"Shell": `\`, "Windows batch": "^", "PowerShell": "`", "VBA": " _"}

// isComment says whether nothing in a line runs.
func isComment(of, line string) bool {
	start := strings.ToLower(strings.TrimSpace(line)) + " "
	return slices.ContainsFunc(comments[of], func(c string) bool { return strings.HasPrefix(start, c) }) &&
		!slices.ContainsFunc(ends[of], func(e string) bool { return strings.Contains(start, e) })
}

// scriptWarnings looks for the signs of the handbook in each line of a script, and in what the script hides. Each
// sign is given once, with its first line. whose is "" or " of its main program", for the text. unread says what
// nobody can read.
func scriptWarnings(ctx context.Context, r io.Reader, of, whose string, signs []handbook.Sign) (warnings []Warning, unread []string, err error) {
	code, err := io.ReadAll(logs.Text(r))
	if err != nil {
		return nil, nil, err
	}
	hidden := make(chan reveal.Result, 1)
	go func() { hidden <- reveal.Script(ctx, code, of) }() // both take about a second for a file of 20 MB
	warnings = lineWarnings(code, of, whose, signs)
	warnings, unread = hiddenWarnings(<-hidden, whose, signs, warnings)
	return warnings, unread, ctx.Err()
}

// lineWarnings looks for the signs in the lines as they are.
func lineWarnings(code []byte, of, whose string, signs []handbook.Sign) []Warning {
	var out []Warning
	seen := map[string]bool{}
	first, whole := 0, []byte{} // a line that goes on in the next one
	look := func(number int, line string) {
		if isComment(of, line) {
			return
		}
		for i := range signs {
			s := &signs[i]
			if !s.Finds(line) {
				continue
			}
			if !seen[s.Title] {
				seen[s.Title] = true
				out = append(out, Warning{ID: s.ID, Title: s.Title, Line: number, Code: logs.Shorten([]byte(strings.TrimSpace(line)), maxCode), Sign: s,
					Why: fmt.Sprintf("Line %d%s has a sign that malware often has. Good programs have it only sometimes.", number, whose)})
			}
			return // the clearest reason is enough
		}
	}
	// It can't fail, because the code is in the memory already.
	_ = logs.RawLines(bytes.NewReader(code), func(number int, line []byte) {
		// Most languages also end a line at a single carriage return, and JavaScript at two signs of its own.
		// An editor may show all of that as one comment.
		parts := strings.FieldsFunc(string(line), func(r rune) bool { return r == '\r' || r == '\u2028' || r == '\u2029' })
		if len(parts) > 1 {
			for _, part := range parts {
				look(number, string(logs.Clean([]byte(part))))
			}
		}
		text := string(logs.Clean(line))
		comment := isComment(of, text)
		if len(whole) == 0 {
			if comment {
				return // it can't go on in the next line
			}
			first = number
		}
		if sign := continues[of]; sign != "" && !comment && strings.HasSuffix(text, sign) && len(whole) < logs.MaxPiece {
			whole = append(append(whole, strings.TrimSuffix(text, sign)...), ' ')
			return
		}
		look(first, string(whole)+text)
		whole = whole[:0]
	})
	if len(whole) > 0 {
		look(first, string(whole))
	}
	return out
}
