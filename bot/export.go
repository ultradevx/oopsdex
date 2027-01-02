// Export prints the handbook as JSON for Oopsie, our Discord bot. Run it from the
// main folder: go run ./bot > bot/handbook.json
//
// "go run ./bot golden" prints what the program itself finds in the messages and names of its tests. bot.test.js compares it
// with scam.js and malware.js. It isn't in handbook.json, because that one goes to Cloudflare.
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/gifts"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

type entry struct {
	ID    string   `json:"id"` // the file in handbook/, without .md
	Title string   `json:"title"`
	Match []string `json:"match"`
	Links []string `json:"links,omitempty"`
	Why   string   `json:"why"` // the cause or the risk
	Fix   string   `json:"fix"`

	// Only for entries whose fix ran on a real app: the fix with a label below each step, and
	// the tests. The online MCP server shows them.
	Labeled string          `json:"labeled,omitempty"`
	Tests   []handbook.Test `json:"tests,omitempty"`

	// Only for security checks.
	Except []string `json:"except,omitempty"`

	// Lines that must be found and lines that must not, for the tests.
	Found   []string `json:"found"`
	Ignored []string `json:"ignored,omitempty"`
}

type oopsie struct {
	Topics []topic        `json:"topics"`
	Words  handbook.Words `json:"words"`

	// For the tests: everything that the app can do.
	Actions []string `json:"actions"`
}

type topic struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Asks   []string `json:"asks"`
	Urgent bool     `json:"urgent,omitempty"`
	First  bool     `json:"first,omitempty"`
	Small  bool     `json:"small,omitempty"`
	Do     []string `json:"do,omitempty"`
	Page   string   `json:"page,omitempty"`
	Answer string   `json:"answer"`
	InApp  string   `json:"inApp,omitempty"`
	Others []string `json:"others,omitempty"`
	Chat   bool     `json:"chat,omitempty"` // only for the chat, and not for AI tools
}

func topics(files fs.FS) (oopsie, error) {
	list, err := handbook.LoadTopics(files)
	if err != nil {
		return oopsie{}, err
	}
	out := oopsie{Actions: handbook.OopsieActions}
	for _, t := range list {
		out.Topics = append(out.Topics, topic{t.ID, t.Title, t.Asks, t.Urgent, t.First, t.Small, t.Do, t.Page, t.Answer, t.InApp, t.Others, t.OnlyInChat()})
	}
	out.Words, err = handbook.LoadWords(files)
	return out, err
}

func main() {
	run := export
	if len(os.Args) == 2 && os.Args[1] == "golden" {
		run = golden
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func export() error {
	files := os.DirFS(".")
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		return err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return err
	}
	var out struct {
		Errors []entry `json:"errors"`
		Checks []entry `json:"checks"`

		// What Oopsie knows, see match.js and chat.js.
		Oopsie oopsie `json:"oopsie"`

		// The signs of a scam and the names of malware, see scam.js and malware.js.
		Scam    scamData    `json:"scam"`
		Malware malwareData `json:"malware"`

		// What the program finds for the searches in internal/explain/testdata, for the tests.
		Similar map[string][]string `json:"similar"`

		// How to read the payments for the thank-you list, see payments.js.
		Payments gifts.Rules `json:"payments"`
	}
	out.Payments = gifts.TheRules()
	for _, e := range errs {
		out.Errors = append(out.Errors, entry{ID: "errors/" + e.ID, Title: e.Title, Match: texts(e.Patterns),
			Links: e.Links, Why: e.Cause, Fix: e.Fix, Labeled: labeled(e.Fix, e.Tests), Tests: e.Tests, Found: e.Examples})
	}
	for _, c := range checks {
		// A check for YAML has no patterns, because one line isn't enough for it. Oopsie still finds
		// its page by its words.
		out.Checks = append(out.Checks, entry{ID: c.ID, Title: c.Title, Match: append([]string{}, texts(c.Patterns)...),
			Links: c.Links, Why: c.Risk, Fix: c.Fix, Labeled: labeled(c.Fix, c.Tests), Tests: c.Tests,
			Except: texts(c.Except), Found: lines(c.Unsafe), Ignored: lines(c.Safe)})
	}
	if out.Oopsie, err = topics(files); err != nil {
		return err
	}
	if out.Scam, err = scams(files); err != nil {
		return err
	}
	if out.Malware, err = malware(files); err != nil {
		return err
	}
	if out.Similar, err = similar(errs); err != nil {
		return err
	}
	return write(out)
}

func write(out any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	return enc.Encode(out)
}

func labeled(fix string, tests []handbook.Test) string {
	if len(tests) == 0 {
		return ""
	}
	return handbook.WithLabels(fix, tests)
}

// lines leaves out the examples with several lines. Oopsie only knows the patterns, and they need
// one line at a time.
func lines(examples []string) []string {
	return slices.DeleteFunc(slices.Clone(examples), func(text string) bool { return strings.Contains(text, "\n") })
}

func similar(errs []handbook.Entry) (map[string][]string, error) {
	data, err := os.ReadFile("internal/explain/testdata/searches.json")
	if err != nil {
		return nil, err
	}
	var searches struct {
		Find    []struct{ Search string }
		Unknown []string
	}
	if err := json.Unmarshal(data, &searches); err != nil {
		return nil, err
	}
	all := searches.Unknown
	for _, s := range searches.Find {
		all = append(all, s.Search)
	}
	out := map[string][]string{}
	for _, search := range all {
		report, err := explain.Text(search, errs)
		if err != nil {
			return nil, err
		}
		out[search] = []string{}
		for _, e := range report.Similar {
			out[search] = append(out[search], "errors/"+e.ID)
		}
	}
	return out, nil
}

func texts[T fmt.Stringer](list []T) []string {
	var out []string
	for _, v := range list {
		out = append(out, v.String())
	}
	return out
}
