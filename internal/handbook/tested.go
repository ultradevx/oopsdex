package handbook

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// TestsFile says which steps of the fixes ran on a real app. labs/index writes it from the
// pages in labs/evidence/, so nobody edits it by hand.
const TestsFile = "handbook/tested.json"

// Test is one run of a fix on a real app, by a case in labs/.
type Test struct {
	Steps []int    `json:"steps,omitempty"` // the steps of the fix that ran together. Empty if the case doesn't say it
	Date  string   `json:"date"`            // like "2026-12-30"
	With  []string `json:"with"`            // like "Node.js 22.24.0"
	Mark  string   `json:"mark,omitempty"`  // Mark of these steps, or of the whole fix, when they ran
	Row   *Row     `json:"row,omitempty"`   // other versions that the same steps ran with
}

// Row says with which versions of a program some steps fixed the problem, and with which they didn't.
// Most cases don't have one: it is for a fix that names a version.
type Row struct {
	Program string   `json:"program"`         // like "Node.js"
	Works   []string `json:"works"`           // like "20.11.0", from old to new
	Fails   []string `json:"fails,omitempty"` // the same
}

func loadTests(files fs.FS) (map[string][]Test, error) {
	data, err := fs.ReadFile(files, TestsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without tests, like in the tests of other packages
	}
	if err != nil {
		return nil, err
	}
	var tests map[string][]Test
	if err := json.Unmarshal(data, &tests); err != nil {
		return nil, fmt.Errorf("%s: %w", TestsFile, err)
	}
	return tests, nil
}

var (
	stepStart = regexp.MustCompile(`^([0-9]+)\. `)
	listItem  = regexp.MustCompile(`^ +([0-9]+\.|-) `)
)

// step is one numbered step of a fix: its number, and the lines from first up to end.
type step struct{ number, first, end int }

// steps finds the numbered steps in a fix. A step goes on as long as its lines have spaces
// in front.
func steps(lines []string) []step {
	var out []step
	open := false
	for i, line := range lines {
		if m := stepStart.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			out = append(out, step{n, i, i + 1})
			open = true
		} else if strings.HasPrefix(line, " ") && open {
			out[len(out)-1].end = i + 1
		} else if line != "" {
			open = false
		}
	}
	return out
}

// StepCount is how many numbered steps a fix has.
func StepCount(fix string) int { return len(steps(strings.Split(fix, "\n"))) }

var (
	codeSpan = regexp.MustCompile("`[^`]+`")
	version  = regexp.MustCompile(`[0-9]+(\.[0-9]+)*`)
)

// Mark is a short fingerprint of what a text tells people to do: its code, and numbers like the
// one in "webpack 5". If somebody corrects a word in a step, its mark stays the same. With
// another command it changes, and then the test of the old command doesn't count anymore. A step
// without code uses all its words.
func Mark(text string) string {
	var code, rest []string
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "```"):
			inBlock = !inBlock
		case inBlock:
			code = append(code, strings.TrimSpace(line))
		default:
			rest = append(rest, strings.Fields(stepStart.ReplaceAllString(line, ""))...)
		}
	}
	words := strings.Join(rest, " ")
	code = append(code, codeSpan.FindAllString(words, -1)...)
	if len(code) == 0 {
		code = rest
	} else {
		code = append(code, version.FindAllString(codeSpan.ReplaceAllString(words, ""), -1)...)
	}
	sum := sha256.Sum256([]byte(strings.Join(code, "\n")))
	return hex.EncodeToString(sum[:4])
}

// markNow is Mark for some steps of a fix as they are now, or for the whole fix without numbers.
// It is "" if the fix doesn't have one of the steps, or has two with this number.
func markNow(fix string, numbers []int) string {
	if len(numbers) == 0 {
		return Mark(fix)
	}
	lines := strings.Split(fix, "\n")
	var text []string
	for _, n := range numbers {
		found := slices.DeleteFunc(steps(lines), func(s step) bool { return s.number != n })
		if len(found) != 1 {
			return ""
		}
		text = append(text, lines[found[0].first:found[0].end]...)
	}
	return Mark(strings.Join(text, "\n"))
}

// Current keeps the tests that still count: what they tested is the same as when it ran. It is
// never nil, and leaves out the marks, because nobody needs them anymore.
func Current(fix string, tests []Test) []Test {
	out := []Test{}
	for _, t := range tests {
		// The pages from before the steps had their own parts don't quote the fix, so they have no mark.
		old := t.Mark == "" && len(t.Steps) == 0
		if old || t.Mark != "" && t.Mark == markNow(fix, t.Steps) {
			t.Mark = ""
			out = append(out, t)
		}
	}
	return out
}

// StepsRan are the steps that ran in one of the tests, each one once.
func StepsRan(tests []Test) []int {
	var out []int
	for _, t := range tests {
		out = append(out, t.Steps...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// The labels start with these signs, so that a terminal or a page can show them in their own
// color. No line in the handbook starts with one of them.
const (
	Ran    = "✓ "
	NotRan = "○ "
)

// Fails starts the second half of a line about several versions, see Row.
const Fails = "✗ "

// WithLabels returns a fix with one more line per step: when it fixed the problem on a real app and
// with which versions, or that it isn't tested yet. If no test says which steps it did, there is one
// line for the whole fix. It only says that a part ran, because the test may have left out the rest. tests are what Current returns. Without a list there are no labels: then
// nobody knows, like for the check of a plugin.
func WithLabels(fix string, tests []Test) string {
	if tests == nil {
		return fix
	}
	if len(StepsRan(tests)) == 0 {
		if len(tests) == 0 {
			return fix + "\n\n" + NotRan + "Not tested on a real app yet"
		}
		return fix + "\n\n" + Ran + "A part of this fix ran" + tests[0].when()
	}
	lines := strings.Split(fix, "\n")
	var out []string
	next := 0 // the first line that isn't in out yet
	for _, s := range steps(lines) {
		out = append(out, lines[next:s.end]...)
		next = s.end
		last := len(out) - 1
		switch {
		case strings.HasPrefix(strings.TrimSpace(out[last]), "```"):
		case slices.ContainsFunc(lines[s.first:s.end], listItem.MatchString):
			out = append(out, "") // or Markdown would make the label a part of the last item
		default:
			out[last] += "  " // in Markdown, this starts a new line
		}
		indent := len(stepStart.FindString(lines[s.first]))
		text, row := label(s.number, tests)
		out = append(out, strings.Repeat(" ", indent)+text)
		if row != "" {
			out[len(out)-1] += "  "
			out = append(out, strings.Repeat(" ", indent)+row)
		}
	}
	return strings.Join(append(out, lines[next:]...), "\n")
}

// label is the line for one step. If a step ran in several tests, the one with the fewest other
// steps says the most about it. row is a second line if it ran with several versions. When several
// steps ran together, it only stands below the last one, because it is about all of them.
func label(number int, tests []Test) (text, row string) {
	var best *Test
	for i, t := range tests {
		if slices.Contains(t.Steps, number) && (best == nil || len(t.Steps) < len(best.Steps)) {
			best = &tests[i]
		}
	}
	if best == nil {
		return NotRan + "Not tested yet", ""
	}
	if best.Row != nil && number == slices.Max(best.Steps) {
		row = best.Row.label()
	}
	others := slices.DeleteFunc(slices.Clone(best.Steps), func(n int) bool { return n == number })
	switch len(others) {
	case 0:
		return Ran + "Fixed it" + best.when(), row
	case 1:
		return Ran + "Fixed it together with step " + Numbers(others) + best.when(), row
	}
	return Ran + "Fixed it together with steps " + Numbers(others) + best.when(), row
}

// label is like "✓ Works with Node.js 20.11.0 and 22.24.0. ✗ Doesn't work with 21.1.0."
func (r Row) label() string {
	text := Ran + "Works with " + r.Program + " " + together(r.Works) + "."
	if len(r.Fails) > 0 {
		text += " " + Fails + "Doesn't work with " + together(r.Fails) + "."
	}
	return text
}

// Numbers is like "1, 3 and 4".
func Numbers(list []int) string {
	words := make([]string, len(list))
	for i, n := range list {
		words[i] = strconv.Itoa(n)
	}
	return together(words)
}

func together(list []string) string {
	text := ""
	for i, word := range list {
		switch {
		case i == 0:
		case i == len(list)-1:
			text += " and "
		default:
			text += ", "
		}
		text += word
	}
	return text
}

// when is like " on Linux on 30 Dec 2026, with Node.js 22.24.0, webpack 4.47.0". The labs only
// run on Linux, so a step with a command for Windows needs to say that.
func (t Test) when() string {
	date := t.Date
	if d, err := time.Parse(time.DateOnly, t.Date); err == nil {
		date = d.Format("2 Jan 2006")
	}
	return " on Linux on " + date + ", with " + strings.Join(t.With, ", ")
}
