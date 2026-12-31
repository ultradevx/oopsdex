package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// gitTime is how long Git may take. A pipe with the name of one of its files would stop it
// forever.
const gitTime = 30 * time.Second

// Committed reports whether Git has a file of the project exactly as it is now, so that a
// change can be seen with "git diff" and undone. It is false for a file with changes, a new
// file, a file that Git ignores, and a project without Git, or if Git isn't installed. The
// name is relative to the project and uses "/".
func Committed(root, name string) bool {
	folder, err := filepath.Abs(filepath.Dir(filepath.Join(root, filepath.FromSlash(name))))
	if err != nil {
		return false
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()

	compare, err := newComparison(ctx, folder)
	if err != nil {
		return false
	}
	defer compare.close()
	out, err := compare.git("status", "--porcelain", "-z", "--ignored", "--untracked-files=all",
		"--ignore-submodules=all", "--", filepath.Base(filepath.FromSlash(name)))
	return err == nil && len(out) == 0
}

// Tracked returns which of the files are in Git. A file can be there although .gitignore has its
// name: somebody added it by force, or before the line was there. Without Git, there are none.
// The names are relative to the project and use "/".
func Tracked(root string, names []string) map[string]bool {
	tracked := map[string]bool{}
	folder, err := filepath.Abs(root)
	if err != nil || len(names) == 0 {
		return tracked
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()
	compare, err := newComparison(ctx, folder)
	if err != nil {
		return tracked
	}
	defer compare.close()
	for some := range slices.Chunk(names, 200) { // a command can't have any length
		out, err := compare.git(append([]string{"ls-files", "-z", "--"}, some...)...)
		if err != nil {
			return tracked
		}
		for _, name := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
			tracked[name] = true
		}
	}
	return tracked
}

// comparison compares the files of a folder with what Git has.
//
// The settings in the .git folder can name programs that Git starts, for example as
// core.fsmonitor or as a filter. A project from the internet can bring them. So Git compares
// from an empty folder of our own, with its own settings: it only borrows the objects and the
// index of the project, which have no programs in them.
type comparison struct {
	ctx         context.Context
	folder, own string
	env, args   []string
}

func newComparison(ctx context.Context, folder string) (comparison, error) {
	c := comparison{ctx: ctx, folder: folder}
	// These two only read settings and where HEAD is. They start no program.
	out, err := git(ctx, folder, nil, "rev-parse", "--show-toplevel", "--git-path", "index", "--git-path", "objects", "HEAD")
	found := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil {
		return c, err
	}
	if len(found) != 4 {
		return c, fmt.Errorf("git rev-parse printed something unknown: %q", out)
	}
	top, index, objects, head := found[0], inFolder(folder, found[1]), inFolder(folder, found[2]), found[3]
	settings, _ := git(ctx, folder, nil, "config", "-z", "--get-regexp", harmless) // it fails if there are none

	if c.own, err = os.MkdirTemp("", "oopsdex-*"); err != nil {
		return c, err
	}
	config := ""
	if len(head) == 64 {
		config = "[core]\nrepositoryformatversion = 1\n[extensions]\nobjectformat = sha256\n"
	}
	if err := errors.Join(
		os.Mkdir(filepath.Join(c.own, "refs"), 0o700),
		os.WriteFile(filepath.Join(c.own, "HEAD"), []byte(head+"\n"), 0o600),
		os.WriteFile(filepath.Join(c.own, "config"), []byte(config), 0o600)); err != nil {
		c.close()
		return c, err
	}
	for _, setting := range strings.Split(strings.TrimSuffix(string(settings), "\x00"), "\x00") {
		if setting != "" {
			c.args = append(c.args, "-c", strings.Replace(setting, "\n", "=", 1))
		}
	}
	c.env = []string{"GIT_DIR=" + c.own, "GIT_WORK_TREE=" + top, "GIT_INDEX_FILE=" + index, "GIT_OBJECT_DIRECTORY=" + objects}
	return c, nil
}

func (c comparison) git(args ...string) ([]byte, error) {
	return git(c.ctx, c.folder, c.env, append(slices.Clone(c.args), args...)...)
}

func (c comparison) close() { os.RemoveAll(c.own) }

// harmless are the settings of a project that decide how Git compares a file, and that can't
// start anything. On Windows and macOS, "git init" writes some of them.
const harmless = `^core\.(filemode|symlinks|ignorecase|precomposeunicode|longpaths|autocrlf|eol)$`

// places says to Git where a repository is. In a hook, they are about another one than the
// one of the file.
var places = regexp.MustCompile(`^GIT_(DIR|WORK_TREE|INDEX_FILE|OBJECT_DIRECTORY|COMMON_DIR|PREFIX|NAMESPACE)=`)

func git(ctx context.Context, folder string, env []string, args ...string) ([]byte, error) {
	// The user's own settings still count. Their core.fsmonitor would start a program that
	// goes on watching our empty folder.
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", folder, "--no-pager", "--literal-pathspecs", "-c", "core.fsmonitor="}, args...)...)
	hideWindow(cmd)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), places.MatchString),
		"GIT_OPTIONAL_LOCKS=0", // it changes nothing in the project, not even the index
		"GIT_NO_LAZY_FETCH=1",  // it asks no server for missing objects
		"GIT_ALLOC_LIMIT=500m") // one of its files can be a link to /dev/zero, which never ends
	cmd.Env = append(cmd.Env, env...)
	return cmd.Output()
}

func inFolder(folder, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(folder, name)
}
