package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestExplainOneWord(t *testing.T) {
	entries := []handbook.Entry(nil)
	for word, want := range map[string]string{
		"nothinglikethis":          "and no entry about it",
		"storage/logs/laravel.log": "there is no file called",
		"laravel.log":              "put all of it in quotes",
	} {
		_, err := explainInput(word, true, entries, strings.NewReader(""), &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", word, err, want)
		}
	}
}

// With the real entries, because most words are only similar to one: that isn't an error either.
func TestExplainOneWordOfTheHandbook(t *testing.T) {
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"ECONNREFUSED", "ENOENT", "E0382", "EADDRINUSE"} {
		s, err := explainInput(word, true, entries, strings.NewReader(""), &strings.Builder{})
		if err != nil || len(s.report.Findings)+len(s.report.Similar) == 0 {
			t.Errorf("%s: it finds nothing: %v", word, err)
		}
	}
	s, err := explainInput("java.lang.NullPointerException", true, entries, strings.NewReader(""), &strings.Builder{})
	if err != nil || len(s.report.Findings) == 0 {
		t.Errorf("a known error with a dot: %v", err)
	}
	for word, want := range map[string]string{
		"nothinglikethis":          "and no entry about it",
		"storage/logs/laravel.log": "put all of it in quotes",
		"laravel.log":              "put all of it in quotes",
		"error.log":                "put all of it in quotes",
	} {
		_, err := explainInput(word, true, entries, strings.NewReader(""), &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", word, err, want)
		}
	}
}
