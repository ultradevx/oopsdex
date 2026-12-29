// Command handbook prints the errors of the handbook as JSON, for the search in the browser
// extension. The search is bot/search.js, the same one as on the website.
// Usage: go run ./editors/browser/handbook > handbook.json
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

type item struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Match []string `json:"match"`
	Found []string `json:"found"`
	Why   string   `json:"why"`
	Fix   string   `json:"fix"`
	Links []string `json:"links"`
}

func main() {
	if err := write(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func write(to io.Writer) error {
	entries, err := handbook.LoadErrors(os.DirFS("."))
	if err != nil {
		return err
	}
	var out struct {
		Errors []item `json:"errors"`
		Checks []item `json:"checks"` // the search wants this list, but here it is only about errors
	}
	out.Checks = []item{}
	for _, e := range entries {
		i := item{ID: "errors/" + e.ID, Title: e.Title, Found: e.Examples, Why: e.Cause, Fix: e.Fix, Links: append([]string{}, e.Links...)}
		for _, pattern := range e.Patterns {
			i.Match = append(i.Match, pattern.String())
		}
		out.Errors = append(out.Errors, i)
	}
	return json.NewEncoder(to).Encode(out)
}
