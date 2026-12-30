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
	Mark  string   `json:"mark,omitempty"`  // Mark of these steps when they ran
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

var stepStart = regexp.MustCompile(`^([0-9]+)\. `)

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

var codeSpan = regexp.MustCompile("`[^`]+`")

// Mark is a short fingerprint of the code in a text. If somebody corrects a word in a step, its
// mark stays the same. With another command it changes, and then the test of the old command
// doesn't count anymore. A step without code uses all its words.
func Mark(text string) string {
	var code []string
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inBlock = !inBlock
		} else if inBlock {
			code = append(code, strings.TrimSpace(line))
		}
	}
	outside := regexp.MustCompile("(?s)```.*?```").ReplaceAllString(text, "")
	code = append(code, codeSpan.FindAllString(strings.Join(strings.Fields(outside), " "), -1)...)
	if len(code) == 0 {
		code = strings.Fields(text)
	}
	sum := sha256.Sum256([]byte(strings.Join(code, "\n")))
	return hex.EncodeToString(sum[:4])
}

// MarkSteps is Mark for some steps of a fix, or "" if one of them isn't there.
func MarkSteps(fix string, numbers []int) string {
	lines := strings.Split(fix, "\n")
	var text []string
	for _, n := range numbers {
		at := slices.IndexFunc(steps(lines), func(s step) bool { return s.number == n })
		if at < 0 {
			return ""
		}
		s := steps(lines)[at]
		text = append(text, lines[s.first:s.end]...)
	}
	return Mark(strings.Join(text, "\n"))
}

// StepCount is how many numbered steps a fix has.
func StepCount(fix string) int { return len(steps(strings.Split(fix, "\n"))) }

// Current keeps the tests that still count: their steps are the same as when they ran.
func Current(fix string, tests []Test) []Test {
	var out []Test
	for _, t := range tests {
		if len(t.Steps) == 0 || t.Mark == MarkSteps(fix, t.Steps) {
			out = append(out, t)
		}
	}
	return out
}

// The labels start with these signs, so that a terminal or a page can show them in their own
// color. No line in the handbook starts with one of them.
const (
	Ran    = "✓ "
	NotRan = "○ "
)

// WithLabels returns a fix with one more line per step: when it ran on a real app and with
// which versions, or that it isn't tested yet. The lines before a label end with two spaces, so
// that Markdown keeps it on its own line.
func WithLabels(fix string, tests []Test) string {
	tests = Current(fix, tests)
	if len(tests) == 0 {
		return fix + "\n\n" + NotRan + "Not tested on a real app yet"
	}
	lines := strings.Split(fix, "\n")
	found := steps(lines)
	var out []string
	next := 0 // the first line that isn't in out yet
	for _, s := range found {
		label := NotRan + "Not tested yet"
		for _, t := range tests {
			if slices.Contains(t.Steps, s.number) {
				label = Ran + "Ran" + t.when()
				if len(t.Steps) > 1 {
					label = Ran + "Ran together with step " + others(t.Steps, s.number) + t.when()
				}
			}
		}
		out = append(out, lines[next:s.end]...)
		if last := len(out) - 1; !strings.HasPrefix(strings.TrimSpace(out[last]), "```") {
			out[last] += "  "
		}
		out = append(out, "   "+label)
		next = s.end
	}
	out = append(out, lines[next:]...)
	for _, t := range tests {
		if len(t.Steps) == 0 {
			// Without a step, no step gets a wrong label: this line says it for the whole fix.
			return fix + "\n\n" + Ran + "Tested on a real app" + t.when()
		}
	}
	return strings.Join(out, "\n")
}

func others(numbers []int, without int) string {
	var out []string
	for _, n := range numbers {
		if n != without {
			out = append(out, strconv.Itoa(n))
		}
	}
	return strings.Join(out, " and ")
}

// when is like " on Linux on 30 Dec 2026 with Node.js 22.24.0, webpack 4.47.0". The labs only
// run on Linux, so a step with a command for Windows needs to say that.
func (t Test) when() string {
	date := t.Date
	if d, err := time.Parse(time.DateOnly, t.Date); err == nil {
		date = d.Format("2 Jan 2006")
	}
	return " on Linux on " + date + " with " + strings.Join(t.With, ", ")
}
