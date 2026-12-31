package cli

import (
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
