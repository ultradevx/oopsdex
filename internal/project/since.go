package project

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Changes are the lines of a folder that are new or changed since a branch left another.
type Changes struct {
	whole map[string]bool     // files of which every line counts
	lines map[string][][2]int // the first and the last line of each changed part
}

// hunk is a line of "git diff" like "@@ -3,0 +4,2 @@", with where the new lines are.
var hunk = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

// Since asks Git which lines of the folder changed since HEAD left ref. Changes that aren't
// committed count too, and so do new files that Git doesn't know yet.
func Since(root, ref string) (Changes, error) {
	c := Changes{whole: map[string]bool{}, lines: map[string][][2]int{}}
	// A name like "--output=x" would be an option for Git.
	if ref == "" || strings.HasPrefix(ref, "-") {
		return c, fmt.Errorf("--since needs the name of a branch, tag or commit, not %q", ref)
	}
	folder, err := filepath.Abs(root)
	if err != nil {
		return c, err
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()

	// These four only look at names, commits and the list of files. They start no program.
	ask := func(args ...string) (string, error) {
		out, err := git(ctx, folder, nil, args...)
		return string(out), err
	}
	if inside, err := ask("rev-parse", "--is-inside-work-tree"); errors.Is(err, exec.ErrNotFound) {
		return c, errors.New("--since needs Git, which isn't installed")
	} else if err != nil || strings.TrimSpace(inside) != "true" {
		return c, fmt.Errorf("--since needs a Git repository, and %s isn't in one", root)
	}
	commit, err := ask("rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return c, fmt.Errorf("Git doesn't know %q. In CI, fetch it first, or use a name like origin/main", ref)
	}
	base, err := ask("merge-base", strings.TrimSpace(commit), "HEAD")
	if err != nil {
		return c, fmt.Errorf("Git can't find where this branch left %q. A shallow clone has too little history: fetch all of it", ref)
	}
	untracked, err := ask("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return c, whyDiff(ctx, err)
	}
	for _, name := range strings.Split(untracked, "\x00") {
		if name != "" {
			c.whole[name] = true
		}
	}

	compare, err := newComparison(ctx, folder)
	if err != nil {
		return c, whyDiff(ctx, err)
	}
	defer compare.close()
	// --relative gives only the files of this folder, named from here.
	diff, err := compare.git("-c", "core.quotePath=false", "diff", "--unified=0", "--inter-hunk-context=0", "--no-color",
		"--no-ext-diff", "--no-textconv", "--find-renames", "--ignore-submodules=all", "--relative", "--src-prefix=a/",
		"--dst-prefix=b/", strings.TrimSpace(base), "--")
	if err != nil {
		return c, whyDiff(ctx, err)
	}
	c.read(string(diff))
	return c, nil
}

// whyDiff says why Git couldn't compare the files.
func whyDiff(ctx context.Context, err error) error {
	var exit *exec.ExitError
	if ctx.Err() == nil && errors.As(err, &exit) {
		if first, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n"); first != "" {
			return fmt.Errorf("--since couldn't compare the files. Git says: %s", first)
		}
	}
	return fmt.Errorf("--since couldn't compare the files with Git: %w", cmp.Or(ctx.Err(), err))
}

// read takes the changed lines from the output of "git diff --unified=0".
func (c *Changes) read(diff string) {
	file, renamed, inHeader := "", "", false
	for _, line := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file, renamed, inHeader = "", "", true
		case inHeader && strings.HasPrefix(line, "rename to "):
			renamed = plainName(line[len("rename to "):])
		case inHeader && strings.HasPrefix(line, "+++ "):
			file = diffName(line[len("+++ "):])
		case inHeader && strings.HasPrefix(line, "Binary files "):
			// Git shows no lines, for example for UTF-16, so every line counts.
			c.whole[cmp.Or(renamed, binaryName(line))] = true
		case strings.HasPrefix(line, "@@ "):
			inHeader = false // from here, a line that starts with "+++" is code
			m := hunk.FindStringSubmatch(line)
			if m == nil || file == "" {
				continue
			}
			first, _ := strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			if count > 0 {
				c.lines[file] = append(c.lines[file], [2]int{first, first + count - 1})
			}
		}
	}
}

// diffName is the name of a file as "git diff" writes it, like "b/src/app.py". Git puts
// names with unusual signs in quotes, and a tab after names with spaces.
func diffName(name string) string {
	name, ok := strings.CutPrefix(plainName(name), "b/")
	if !ok {
		return "" // /dev/null: the file was deleted
	}
	return name
}

func plainName(name string) string {
	name = strings.TrimRight(name, "\t\r")
	if strings.HasPrefix(name, `"`) {
		if plain, err := strconv.Unquote(name); err == nil {
			return plain
		}
	}
	return name
}

// binaryName is the name in a line like "Binary files a/x.py and b/x.py differ". A name can
// have an "and" too, but without a new name, both halves are as long.
func binaryName(line string) string {
	both := strings.TrimSuffix(strings.TrimPrefix(line, "Binary files "), " differ")
	if name, ok := strings.CutPrefix(both, "/dev/null and "); ok {
		return diffName(name)
	}
	return diffName(both[min(len(both), (len(both)+len(" and "))/2):])
}

// Has says if this line of a file is new or changed.
func (c Changes) Has(file string, line int) bool {
	file = filepath.ToSlash(file)
	return c.whole[file] || slices.ContainsFunc(c.lines[file], func(part [2]int) bool {
		return line >= part[0] && line <= part[1]
	})
}
