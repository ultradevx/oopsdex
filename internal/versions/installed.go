package versions

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Here is the place of a version that is installed on this computer.
const Here = "installed on this computer"

// programs print their version.
var programs = []struct {
	product string
	names   []string // the first one that exists counts
	args    []string
	version *regexp.Regexp
}{
	{"PHP", []string{"php"}, []string{"--version"}, regexp.MustCompile(`^PHP (\d+\.\d+\.\d+)`)},
	{"Node.js", []string{"node"}, []string{"--version"}, regexp.MustCompile(`^v(\d+\.\d+\.\d+)`)},
	{"Python", []string{"python3", "python"}, []string{"--version"}, regexp.MustCompile(`^Python (\d+\.\d+\.\d+)`)},
	{"Go", []string{"go"}, []string{"version"}, regexp.MustCompile(`^go version go(\d+\.\d+(?:\.\d+)?)`)},
	{"Ruby", []string{"ruby"}, []string{"--version"}, regexp.MustCompile(`^ruby (\d+\.\d+\.\d+)`)},
	{"Rust", []string{"rustc"}, []string{"--version"}, regexp.MustCompile(`^rustc (\d+\.\d+\.\d+)`)},
}

// WithInstalled adds the installed versions of the languages that the project uses.
func WithInstalled(list []Version, languages []string) []Version {
	for _, p := range programs {
		if !slices.Contains(languages, p.product) {
			continue
		}
		for _, name := range p.names {
			path, err := exec.LookPath(name)
			if err != nil {
				continue // LookPath never returns a program from the current folder
			}
			ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, path, p.args...)
			// Not in the project: a file there could make the program do something else.
			cmd.Dir = os.TempDir()
			out, _ := cmd.Output()
			stop()
			if m := p.version.FindSubmatch(out); m != nil {
				list = with(list, Version{Product: p.product, Number: string(m[1]), Where: []string{Here}, System: fromSystem(path, runtime.GOOS)})
				break
			}
		}
	}
	return list
}

// fromSystem says whether a program belongs to Linux or macOS. Debian, for example, puts the
// fixes into its PHP 8.4.16 and still calls it 8.4.16, so its number says nothing.
func fromSystem(path, system string) bool {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	return system != "windows" && (strings.HasPrefix(path, "/usr/") && !strings.HasPrefix(path, "/usr/local/") || strings.HasPrefix(path, "/bin/"))
}
