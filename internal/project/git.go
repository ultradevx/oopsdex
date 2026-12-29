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

	own, err := ownRepository(ctx, folder)
	if err != nil {
		return false
	}
	defer own.close()
	out, err := git(ctx, folder, own.env, append(own.args, "status", "--porcelain", "-z", "--ignored", "--untracked-files=all",
		"--ignore-submodules=all", "--", filepath.Base(filepath.FromSlash(name)))...)
	return err == nil && len(out) == 0
}

// ownGit is a .git folder of our own that borrows the objects and the index of a
// project, so that Git can read its files without the project's settings.
type ownGit struct {
	env, args []string
	folder    string
}

func (r ownGit) close() { os.RemoveAll(r.folder) }

func ownRepository(ctx context.Context, folder string) (ownGit, error) {
	// These two only read settings and where HEAD is. They start no program.
	out, err := git(ctx, folder, nil, "rev-parse", "--show-toplevel", "--git-path", "index", "--git-path", "objects", "HEAD")
	found := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(found) != 4 {
		return ownGit{}, errNoRepository
	}
	top, index, objects, head := found[0], inFolder(folder, found[1]), inFolder(folder, found[2]), found[3]
	settings, _ := git(ctx, folder, nil, "config", "-z", "--get-regexp", harmless) // it fails if there are none

	own, err := os.MkdirTemp("", "oopsdex-*")
	if err != nil {
		return ownGit{}, err
	}
	config := ""
	if len(head) == 64 {
		config = "[core]\nrepositoryformatversion = 1\n[extensions]\nobjectformat = sha256\n"
	}
	if os.Mkdir(filepath.Join(own, "refs"), 0o700) != nil ||
		os.WriteFile(filepath.Join(own, "HEAD"), []byte(head+"\n"), 0o600) != nil ||
		os.WriteFile(filepath.Join(own, "config"), []byte(config), 0o600) != nil {
		os.RemoveAll(own)
		return ownGit{}, errNoRepository
	}
	var args []string
	for _, setting := range strings.Split(strings.TrimSuffix(string(settings), "\x00"), "\x00") {
		if setting != "" {
			args = append(args, "-c", strings.Replace(setting, "\n", "=", 1))
		}
	}
	env := []string{"GIT_DIR=" + own, "GIT_WORK_TREE=" + top, "GIT_INDEX_FILE=" + index, "GIT_OBJECT_DIRECTORY=" + objects}
	return ownGit{env: env, args: args, folder: own}, nil
}

var errNoRepository = errors.New("can't read the Git repository")

// ChangedSince gives what changed in a folder since HEAD left ref: the output of
// "git diff --unified=0" with names from this folder, and the new files that Git doesn't
// know yet, each ended by a zero byte.
func ChangedSince(root, ref string) (diff, untracked []byte, err error) {
	// A name like "--output=x" would be an option for Git.
	if ref == "" || strings.HasPrefix(ref, "-") {
		return nil, nil, fmt.Errorf("--since needs the name of a branch, tag or commit, not %q", ref)
	}
	folder, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()

	// These only read settings and history. They start no program.
	if _, err := git(ctx, folder, nil, "rev-parse", "--is-inside-work-tree"); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, nil, errors.New("--since needs Git, which isn't installed")
		}
		return nil, nil, fmt.Errorf("--since needs a Git repository, and %s isn't in one", root)
	}
	commit, err := git(ctx, folder, nil, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return nil, nil, fmt.Errorf("Git doesn't know %q. In CI, fetch it first, or use a name like origin/main", ref)
	}
	base, err := git(ctx, folder, nil, "merge-base", strings.TrimSpace(string(commit)), "HEAD")
	if err != nil {
		return nil, nil, fmt.Errorf("Git can't find where this branch left %q. A shallow clone has too little history: fetch all of it", ref)
	}

	// Comparing reads the files on the disk, and a filter in the project's settings would
	// then start a program. So Git compares from our own repository.
	own, err := ownRepository(ctx, folder)
	if err != nil {
		return nil, nil, err
	}
	defer own.close()
	diff, err = git(ctx, folder, own.env, append(own.args, "-c", "core.quotePath=false", "diff", "--unified=0", "--no-color",
		"--no-ext-diff", "--no-textconv", "--find-renames", "--ignore-submodules=all", "--relative",
		"--src-prefix=a/", "--dst-prefix=b/", strings.TrimSpace(string(base)), "--")...)
	if err != nil {
		return nil, nil, fmt.Errorf("git diff failed: %w", err)
	}
	untracked, err = git(ctx, folder, nil, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, nil, fmt.Errorf("git ls-files failed: %w", err)
	}
	return diff, untracked, nil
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
