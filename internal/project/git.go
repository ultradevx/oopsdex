package project

import (
	"context"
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
//
// The settings in the .git folder can name programs that Git starts, for example as
// core.fsmonitor or as a filter. A project from the internet can bring them. So Git compares
// the file from an empty folder of our own, with its own settings: it only borrows the objects
// and the index of the project, which have no programs in them.
func Committed(root, name string) bool {
	folder, err := filepath.Abs(filepath.Dir(filepath.Join(root, filepath.FromSlash(name))))
	if err != nil {
		return false
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()

	// These two only read settings and where HEAD is. They start no program.
	out, err := git(ctx, folder, nil, "rev-parse", "--show-toplevel", "--git-path", "index", "--git-path", "objects", "HEAD")
	found := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(found) != 4 {
		return false
	}
	top, index, objects, head := found[0], inFolder(folder, found[1]), inFolder(folder, found[2]), found[3]
	settings, _ := git(ctx, folder, nil, "config", "-z", "--get-regexp", harmless) // it fails if there are none

	own, err := os.MkdirTemp("", "oopsdex-*")
	if err != nil {
		return false
	}
	defer os.RemoveAll(own)
	config := ""
	if len(head) == 64 {
		config = "[core]\nrepositoryformatversion = 1\n[extensions]\nobjectformat = sha256\n"
	}
	if os.Mkdir(filepath.Join(own, "refs"), 0o700) != nil ||
		os.WriteFile(filepath.Join(own, "HEAD"), []byte(head+"\n"), 0o600) != nil ||
		os.WriteFile(filepath.Join(own, "config"), []byte(config), 0o600) != nil {
		return false
	}
	var args []string
	for _, setting := range strings.Split(strings.TrimSuffix(string(settings), "\x00"), "\x00") {
		if setting != "" {
			args = append(args, "-c", strings.Replace(setting, "\n", "=", 1))
		}
	}
	env := []string{"GIT_DIR=" + own, "GIT_WORK_TREE=" + top, "GIT_INDEX_FILE=" + index, "GIT_OBJECT_DIRECTORY=" + objects}
	out, err = git(ctx, folder, env, append(args, "status", "--porcelain", "-z", "--ignored", "--untracked-files=all",
		"--ignore-submodules=all", "--", filepath.Base(filepath.FromSlash(name)))...)
	return err == nil && len(out) == 0
}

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
