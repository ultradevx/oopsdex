// Package paths checks when GitHub builds the app.
package paths

import (
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const repository = "github.com/ultradevx/oopsdex/"

// TestPaths checks that app.yml starts for each package of this repository that is in the app, on every system. Without
// that, a change there could break the app, and nobody sees it before the next release.
func TestPaths(t *testing.T) {
	data, err := os.ReadFile("../../../.github/workflows/app.yml")
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	// On Windows, Git can end each line with \r\n.
	for _, m := range regexp.MustCompile(`(?m)^      - "([^"]+)"\r?$`).FindAllStringSubmatch(string(data), -1) {
		paths = append(paths, m[1])
	}
	embeds, err := os.ReadFile("../../../handbook/handbook.go")
	if err != nil {
		t.Fatal(err)
	}
	_, folders, _ := strings.Cut(string(embeds), "//go:embed ")
	folders, _, _ = strings.Cut(folders, "\n")
	want := []string{"app/**", "handbook/*.go"}
	for _, folder := range strings.Fields(folders) {
		if folder == "errors" {
			continue // newcomers add one each day, and the other tests read them too. So they don't need four computers
		}
		want = append(want, "handbook/"+folder+"/**")
	}
	for _, system := range []string{"windows", "darwin", "linux"} {
		cmd := exec.Command("go", "list", "-e", "-deps", "../../...") // -e, because this system can't build all of them
		cmd.Env = append(os.Environ(), "GOOS="+system, "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", system, err)
		}
		found := 0
		for _, name := range strings.Fields(string(out)) {
			if name, ok := strings.CutPrefix(name, repository+"internal/"); ok {
				want, found = append(want, "internal/"+strings.Split(name, "/")[0]+"/**"), found+1
			}
		}
		if found == 0 {
			t.Errorf("go list found nothing of this repository for %s", system)
		}
	}
	slices.Sort(want)
	for _, one := range slices.Compact(want) {
		if !slices.Contains(paths, one) {
			t.Errorf("app.yml doesn't start for %q, but the app needs it", one)
		}
	}
}
