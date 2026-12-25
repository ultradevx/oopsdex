package explain

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// followed returns what Follow shows, like "a 1" for the first time that the error a is
// there, and a dot for each time it waits. Before each wait, the app adds one of the texts.
func followed(t *testing.T, old string, added ...string) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	var got []string
	entries := []handbook.Entry{entry(t, "a", "first problem"), entry(t, "b", "second problem")}
	err := Follow(path, entries, func() bool {
		if len(added) == 0 {
			return false
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		f.WriteString(added[0])
		added = added[1:]
		got = append(got, ".")
		return true
	}, func(f Finding) { got = append(got, fmt.Sprintf("%s %d", f.Entry.ID, f.Count)) })
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestFollow(t *testing.T) {
	const a, b = "a first problem\n", "a second problem\n"
	pause := make([]string, quiet) // nothing new
	dots := make([]string, quiet)
	for i := range dots {
		dots[i] = "."
	}
	join := func(parts ...[]string) (all []string) {
		for _, p := range parts {
			all = append(all, p...)
		}
		return all
	}
	for name, tt := range map[string]struct {
		old   string
		added []string
		want  []string
	}{
		"old errors aren't shown":    {a, []string{"fine\n", b}, []string{".", ".", "b 1"}},
		"in the order of the log":    {"", []string{b + a}, []string{".", "b 1", "a 1"}},
		"two errors on one line":     {"", []string{"second problem, first problem\n"}, []string{".", "a 1", "b 1"}},
		"one error on several lines": {"", join([]string{a + "in x.php\n" + a}, pause, pause), join([]string{".", "a 1"}, dots, dots)},
		"the same error later":       {"", join([]string{a}, pause, []string{a}), join([]string{".", "a 1"}, dots, []string{".", "a 2"})},
		"many times, shown together": {"", join([]string{a, a, a, a}, pause), join([]string{".", "a 1"}, dots[1:], []string{"a 4", ".", ".", ".", "."})},
		"the last ones, at the end":  {"", []string{a, a, a}, []string{".", "a 1", ".", ".", "a 3"}},
	} {
		if got := followed(t, tt.old, tt.added...); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, tt.want)
		}
	}
}
