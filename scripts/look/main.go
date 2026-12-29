// Look takes a first look at a pull request, and prints a comment for it. first-look.yml runs it
// for people who aren't in the team, and Oopsie writes the comment.
//
//	go run ./scripts/look <pull.json> [<number of a task>...]
//
// The file is the answer of GitHub about the pull request, and the tasks are the ones that this
// person has. If the commit of the pull request isn't here yet, it asks Git for it. It never checks
// it out.
//
// Everybody can open a pull request, so this never runs code from it. It only takes the text files
// of the handbook and the examples, and runs our own tests with them. Go code is only read.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Pull is the part of GitHub's answer that we need.
type Pull struct {
	Number int    `json:"number"`
	Body   string `json:"body"`
	User   struct {
		Login string `json:"login"`
	} `json:"user"`
	Known string `json:"author_association"`
	Head  struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/look <pull.json> [<number of a task>...]")
		os.Exit(2)
	}
	comment, err := look(os.Args[1], os.Args[2:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Print(comment)
}

func look(file string, tasks []string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	var pull Pull
	if err := json.Unmarshal(data, &pull); err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(pull.Head.SHA) {
		return "", fmt.Errorf("%s has no commit", file)
	}
	if _, err := git("cat-file", "-e", pull.Head.SHA+"^{commit}"); err != nil {
		if _, err := git("fetch", "--quiet", "origin", fmt.Sprintf("refs/pull/%d/head", pull.Number)); err != nil {
			return "", err
		}
	}
	tree, conflicts, err := merge(pull.Head.SHA)
	if err != nil {
		return "", err
	}
	changes, err := changedFiles(tree)
	if err != nil {
		return "", err
	}
	var hints []string
	if conflicts {
		hints = append(hints, "Somebody changed the same lines on `main` in the meantime. Please merge `main` into your branch, or write here if you want help with it.")
		changes = nil // they have the marks of the conflict in them
	}
	if h := aboutTask(pull.Body, tasks); h != "" {
		hints = append(hints, h)
	}
	if h := aboutFormat(changes); h != "" {
		hints = append(hints, h)
	}
	tested := slices.ContainsFunc(changes, change.isText)
	if tested {
		mistakes, err := test(changes)
		if err != nil {
			return "", err
		}
		if len(mistakes) > 0 {
			hints = append(hints, "Our tests found this in your files:\n"+fence(strings.Join(mistakes, "\n")))
		}
	}
	return write(pull, hints, tested), nil
}

// change is a file that the pull request adds, changes or deletes.
type change struct {
	name    string
	deleted bool
	data    []byte
}

// isText says whether our tests read this file as data, and nothing can run it.
func (c change) isText() bool {
	return strings.HasPrefix(c.name, "handbook/") && strings.HasSuffix(c.name, ".md") ||
		strings.HasPrefix(c.name, "examples/security/")
}

// merge returns our newest code together with the pull request, as a tree of Git. The branch can be
// older than that. No file is written.
func merge(head string) (tree string, conflicts bool, err error) {
	out, err := git("merge-tree", "--write-tree", "--name-only", "--no-messages", "HEAD", head)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		conflicts, err = true, nil
	}
	tree, _, _ = strings.Cut(string(out), "\n")
	return tree, conflicts, err
}

// changedFiles reads what the pull request changes. It leaves out everything that isn't a normal
// file, like a link to another place on this computer.
func changedFiles(tree string) ([]change, error) {
	// :<old mode> <new mode> <old> <new> <A, M, D or T>, and then the name
	out, err := git("diff-tree", "-r", "--raw", "-z", "--no-renames", "--no-abbrev", "HEAD", tree)
	if err != nil {
		return nil, err
	}
	var list []change
	parts := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i+1 < len(parts); i += 2 {
		about, name := strings.Fields(parts[i]), parts[i+1]
		if len(about) != 5 || !filepath.IsLocal(name) {
			return nil, fmt.Errorf("can't read the change %q", parts[i])
		}
		c := change{name: name, deleted: about[4] == "D"}
		if !c.deleted {
			if !strings.HasPrefix(about[1], "100") {
				continue
			}
			if c.isText() || strings.HasSuffix(name, ".go") {
				if c.data, err = git("cat-file", "blob", about[3]); err != nil {
					return nil, err
				}
			}
		}
		list = append(list, c)
	}
	return list, nil
}

func git(args ...string) ([]byte, error) {
	var problem bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stderr = &problem
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w\n%s", args[0], err, problem.String())
	}
	return out, nil
}

var (
	hidden = regexp.MustCompile(`(?s)<!--.*?-->`) // the help in our template
	closes = regexp.MustCompile(`(?i)\b(close[sd]?|fix(e[sd])?|resolve[sd]?):?\s+(ultradevx/oopsdex)?(#|https://github\.com/ultradevx/oopsdex/issues/)[0-9]`)
	empty  = regexp.MustCompile(`(?i)\b(close[sd]?|fix(e[sd])?|resolve[sd]?):?\s+#([^0-9]|$)`)
)

// aboutTask looks whether the task closes together with the pull request.
func aboutTask(body string, tasks []string) string {
	body = hidden.ReplaceAllString(body, "")
	if closes.MatchString(body) || len(tasks) == 0 && !empty.MatchString(body) {
		return ""
	}
	switch len(tasks) {
	case 0:
		return "Please write the number of the task in the description, like `Closes #123`. Then it closes together with your pull request."
	case 1:
		return "Is this for #" + tasks[0] + "? Then please write `Closes #" + tasks[0] + "` in the description, so that the task closes too."
	}
	return "Please write in the description which of your tasks this is for (#" + strings.Join(tasks, ", #") + "), like `Closes #" + tasks[0] + "`. Then the task closes too."
}

// plain are names that are safe to copy into a terminal.
var plain = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

func aboutFormat(changes []change) string {
	var names []string
	for _, c := range changes {
		if c.deleted || !strings.HasSuffix(c.name, ".go") {
			continue
		}
		if good, err := format.Source(c.data); err == nil && bytes.Equal(good, c.data) {
			continue
		}
		if !plain.MatchString(c.name) {
			names = []string{"."}
			break
		}
		names = append(names, c.name)
	}
	if len(names) > 5 {
		names = []string{"."}
	}
	if len(names) == 0 {
		return ""
	}
	return "The Go code isn't formatted yet. This does it:\n" + fence("gofmt -w "+strings.Join(names, " "))
}

// test runs our own tests with the text files of the pull request, in a copy of our newest code.
func test(changes []change) ([]string, error) {
	folder, err := os.MkdirTemp("", "oopsdex-look-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	folder = filepath.Join(folder, "code")
	if _, err := git("worktree", "add", "--quiet", "--detach", folder, "HEAD"); err != nil {
		return nil, err
	}
	defer git("worktree", "remove", "--force", folder)
	for _, c := range changes {
		if !c.isText() {
			continue
		}
		name := filepath.Join(folder, filepath.FromSlash(c.name))
		if c.deleted {
			err = os.Remove(name)
			if errors.Is(err, os.ErrNotExist) {
				err = nil
			}
		} else if err = os.MkdirAll(filepath.Dir(name), 0o755); err == nil {
			err = os.WriteFile(name, c.data, 0o644)
		}
		if err != nil {
			return nil, err
		}
	}
	cmd := exec.Command("go", "test", "-timeout", "2m", "-run", "^(TestHandbook|TestHandbookSecurity|TestHandbookServices|TestExamples)$", "./internal/handbook", "./internal/check")
	cmd.Dir = folder
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil, nil
	}
	mistakes := messages(string(out))
	if len(mistakes) == 0 {
		return nil, fmt.Errorf("the tests didn't run: %w\n%s", err, out)
	}
	return mistakes, nil
}

var (
	testName = regexp.MustCompile(`^\s*--- FAIL: Test[A-Za-z]+(?:/(\S+))? \(`)
	testLine = regexp.MustCompile(`^\s+[a-z_]+_test\.go:[0-9]+: (.*)`)
)

// most is how many mistakes one comment shows, and long is the longest line of one.
const most, long = 12, 300

// messages takes what is wrong out of the output of the tests, without the names of our tests.
func messages(out string) []string {
	var list []string
	about := ""
	for _, line := range strings.Split(out, "\n") {
		if m := testName.FindStringSubmatch(line); m != nil {
			about = m[1]
			continue
		}
		text := ""
		if m := testLine.FindStringSubmatch(line); m != nil {
			text = m[1]
			if about != "" {
				text = about + ": " + text
			}
		} else if len(list) > 0 && strings.HasPrefix(line, "        ") { // one test says several things
			text = strings.TrimSpace(line)
		}
		if text = strings.TrimSpace(text); text == "" || slices.Contains(list, text) {
			continue
		}
		if r := []rune(text); len(r) > long {
			text = string(r[:long]) + "…"
		}
		if list = append(list, text); len(list) == most {
			return append(list, "…")
		}
	}
	return list
}

var ticks = regexp.MustCompile("`+")

// fence shows text from a stranger as it is: in there, no @name gets a message and no link works.
func fence(text string) string {
	mark := "```"
	for _, run := range ticks.FindAllString(text, -1) {
		if len(run) >= len(mark) {
			mark = run + "`"
		}
	}
	return mark + "text\n" + text + "\n" + mark
}

// sign is how first-look.yml finds the comment again.
const sign = "<!-- oopsie: first look -->"

// name is the first line of each comment of Oopsie, with the logo. GitHub doesn't show the picture
// of the bot on a phone. take.sh and quiet.sh use it too.
//
//go:embed name.md
var name string

func write(pull Pull, hints []string, tested bool) string {
	var b strings.Builder
	b.WriteString(sign + "\n" + name + "\n")
	switch pull.Known {
	case "NONE", "FIRST_TIMER", "FIRST_TIME_CONTRIBUTOR":
		fmt.Fprintf(&b, "Welcome, @%s, and thank you for your first pull request here! 💛", pull.User.Login)
	default:
		fmt.Fprintf(&b, "Thank you, @%s! 💛", pull.User.Login)
	}
	b.WriteString(" I'm the bot of Oopsdex, and I took a first look.\n\n")
	switch {
	case len(hints) == 1:
		b.WriteString("One small thing:\n\n")
	case len(hints) > 1:
		fmt.Fprintf(&b, "%d small things:\n\n", len(hints))
	case tested:
		b.WriteString("Your files pass the tests of our handbook. 🎉\n\n")
	default:
		b.WriteString("Nothing to change from my side.\n\n")
	}
	for _, h := range hints {
		b.WriteString("- " + strings.ReplaceAll(h, "\n", "\n  ") + "\n")
	}
	if len(hints) > 0 {
		b.WriteString("\nI look again when you change something, and update this comment. ")
	}
	b.WriteString("Next, one of us reads it. Questions are welcome here or on [Discord](https://discord.gg/KgAMnmDbje).\n")
	return b.String()
}
