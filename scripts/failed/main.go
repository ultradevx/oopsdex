// Failed explains why the tests of a pull request failed, and prints a comment for it. It prints
// nothing when there is nothing new to say. failed-tests.yml runs it.
//
//	go run ./scripts/failed <person> <jobs.json> <folder>   the tests failed
//	go run ./scripts/failed <person>                        they pass now
//
// jobs.json is the answer of GitHub about the jobs, and the folder has the log of each failed job,
// like 123.log. All of it can come from a stranger, also the names of the steps, so it is only
// shown inside a block of code.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/scripts/oopsie"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/failed <person> [<jobs.json> <folder>]")
		os.Exit(2)
	}
	if len(os.Args) == 2 {
		fmt.Print(passed(os.Args[1]))
		return
	}
	entries, err := handbook.LoadErrors(os.DirFS("."))
	if err == nil {
		var comment string
		comment, err = failed(os.Args[1], os.Args[2], os.Args[3], entries)
		fmt.Print(comment)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// sign is how comment.sh finds the comment again.
const sign = "<!-- oopsie: failed tests -->"

func passed(person string) string {
	return sign + "\n" + oopsie.Name + "\nAll tests pass now. Well done, @" + person + "! 🎉\n"
}

// step is a step of ci.yml that runs on the computer of a person too.
type step struct{ name, command string }

var steps = []step{
	{"Run go vet ./...", "go vet ./..."},
	{"Check that the code compiles for macOS", "GOOS=darwin GOARCH=arm64 go vet ./..."},
	{"Run go test ./...", "go test ./..."},
	{"Run go build -o oopsdex-bin .", "go build ."},
	{"Check the npm packages", "node --test scripts/npm/npm.test.js"},
	{"Check the scripts of Oopsie", "node --test scripts/*.test.js"},
	{"Check the VS Code extension without VS Code", "node --test editors/vscode/test/unit.test.js"},
	{"Check the Discord bot", "go run ./bot > bot/handbook.json && node --test bot/bot.test.js"},
	{"Check the website in Chrome", "npm ci --prefix website && go run ./website && node --test website/*.test.js"},
}

// told are steps that need no comment: the first look says the same already.
var told = []string{"Check formatting", "Check the handbook entries"}

// failure is a step that failed, on one or more systems.
type failure struct {
	step    step // empty for a step that we don't know
	systems []string
	output  []string
}

func failed(person, jobsFile, folder string, entries []handbook.Entry) (string, error) {
	data, err := os.ReadFile(jobsFile)
	if err != nil {
		return "", err
	}
	var answer struct {
		Jobs []struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
			Steps      []struct {
				Name       string `json:"name"`
				Conclusion string `json:"conclusion"`
			} `json:"steps"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return "", err
	}
	var list []*failure
	var good []string // systems where everything passed
	for _, job := range answer.Jobs {
		system := "Linux"
		if strings.Contains(job.Name, "windows") {
			system = "Windows"
		}
		if job.Conclusion == "success" {
			good = append(good, system)
		}
		if job.Conclusion != "failure" {
			continue
		}
		var s step
		name := ""
		for _, one := range job.Steps {
			if one.Conclusion == "failure" {
				name = one.Name
				break
			}
		}
		if slices.Contains(told, name) {
			continue
		}
		if i := slices.IndexFunc(steps, func(s step) bool { return s.name == name }); i >= 0 {
			s = steps[i]
		}
		if i := slices.IndexFunc(list, func(f *failure) bool { return f.step == s }); i >= 0 {
			list[i].systems = append(list[i].systems, system)
			continue
		}
		log, err := os.ReadFile(filepath.Join(folder, fmt.Sprintf("%d.log", job.ID)))
		if err != nil {
			return "", err
		}
		list = append(list, &failure{s, []string{system}, important(output(string(log)))})
	}
	if len(list) == 0 {
		return "", nil
	}
	return write(person, list, good, entries), nil
}

// stamp is the time that GitHub writes before each line.
var stamp = regexp.MustCompile(`^\x{FEFF}?[0-9-]{10}T[0-9:.]+Z `)

// output returns what the failed step printed: the lines between its commands and the first error.
func output(log string) []string {
	var lines []string
	for _, line := range strings.Split(log, "\n") {
		line = stamp.ReplaceAllString(strings.TrimRight(line, "\r"), "")
		if strings.HasPrefix(line, "##[error]Process completed") {
			break
		}
		if strings.HasPrefix(line, "##[endgroup]") {
			lines = nil
			continue
		}
		lines = append(lines, string(logs.Clean([]byte(line))))
	}
	return lines
}

var (
	// begin is where the interesting part begins: a failed test in Go or Node.js, or an error of
	// the Go compiler.
	begin = regexp.MustCompile(`^\s*--- FAIL: |^panic: |^# [a-z]|^✖ failing tests:`)
	// boring are lines of go test that say nothing about the mistake.
	boring = regexp.MustCompile(`^(ok|\?|FAIL) *\t|^(FAIL|PASS)$|^exit status [0-9]+$|^=== |^\s*$`)
)

// most is how many lines of a failed step a comment shows.
const most = 25

// important leaves out the tests that passed, and shortens the rest.
func important(lines []string) []string {
	start := slices.IndexFunc(lines, begin.MatchString)
	var list []string
	for _, line := range lines[max(start, 0):] {
		if !boring.MatchString(line) {
			list = append(list, oopsie.Shorten(line))
		}
	}
	switch {
	case len(list) <= most:
		return list
	case start < 0: // then the end is the best guess
		return append([]string{"…"}, list[len(list)-most:]...)
	}
	return append(list[:most:most], "…")
}

func write(person string, list []*failure, good []string, entries []handbook.Entry) string {
	var b strings.Builder
	b.WriteString(sign + "\n" + oopsie.Name + "\n")
	what := "One test doesn't"
	if len(list) > 1 {
		what = fmt.Sprintf("%d tests don't", len(list))
	}
	fmt.Fprintf(&b, "Hi @%s! %s pass yet. That happens to all of us. 💛\n", person, what)
	for _, f := range list {
		fmt.Fprintf(&b, "\n**On %s", strings.Join(f.systems, " and "))
		if len(list) == 1 && len(good) > 0 {
			fmt.Fprintf(&b, " only.** On %s, everything passes", strings.Join(good, " and "))
		} else {
			b.WriteString("**")
		}
		b.WriteString(":\n\n")
		text := strings.Join(f.output, "\n")
		if text == "" {
			b.WriteString("The log says nothing about it. You find it under **Checks** at the top of this page.\n")
		} else {
			b.WriteString(oopsie.Fence(text) + "\n")
		}
		if e := known(text, entries); e != nil {
			fmt.Fprintf(&b, "\nOur handbook explains it: [%s](https://oopsdex.ultradevx.dev/errors/%s/)\n", e.Title, e.ID)
		}
		if f.step.command != "" {
			fmt.Fprintf(&b, "\nTo try it on your computer: `%s`\n", f.step.command)
		}
	}
	b.WriteString("\nI look again after your next push, and update this comment. Are you stuck? Just write here or on " + oopsie.Discord + ", we like to help.\n")
	return b.String()
}

// known returns the entry about an error in Go. Entries about other languages would be wrong: our
// tests are full of their errors.
func known(text string, entries []handbook.Entry) *handbook.Entry {
	entries = slices.DeleteFunc(slices.Clone(entries), func(e handbook.Entry) bool { return !strings.HasPrefix(e.ID, "go/") })
	report, err := explain.Text(text, entries)
	if err != nil || len(report.Findings) == 0 {
		return nil
	}
	return report.Findings[0].Entry
}
