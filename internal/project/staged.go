package project

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Staged are the files of a folder that are staged for the next commit.
type Staged struct {
	List []StagedFile // sorted by name, without deleted files, links and submodules
	root string
}

// StagedFile is a new or changed file in the next commit.
type StagedFile struct {
	Name string // relative to the folder, with "/"
	id   string // of its content in Git
}

// StagedFiles asks Git what is staged in a folder. A file with a new name is a new file.
func StagedFiles(root string) (Staged, error) {
	staged := Staged{root: root}
	if info, err := os.Stat(root); err != nil {
		return staged, err
	} else if !info.IsDir() {
		return staged, fmt.Errorf("%s isn't a folder", root)
	}
	inside, err := gitOutput(root, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return staged, err
	}
	if strings.TrimSpace(string(inside)) != "true" {
		return staged, fmt.Errorf("%s has no files that can be staged. Use a folder of your project", root)
	}
	// Each file has two parts: ":100644 100755 <old id> <new id> M", and its name.
	out, err := gitOutput(root, "diff", "--cached", "--raw", "-z", "--no-abbrev", "--relative", "--no-renames", "--diff-filter=ACMT")
	if err != nil {
		return staged, err
	}
	parts := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := 0; i+1 < len(parts); i += 2 {
		about := strings.Fields(parts[i])
		if len(about) != 5 {
			return staged, fmt.Errorf("git diff printed something unknown: %q", parts[i])
		}
		if mode := about[1]; mode == "100644" || mode == "100755" {
			staged.List = append(staged.List, StagedFile{Name: parts[i+1], id: about[3]})
		}
	}
	slices.SortFunc(staged.List, func(a, b StagedFile) int { return strings.Compare(a.Name, b.Name) })
	return staged, nil
}

// ReadCode is like the function ReadCode, but reads the staged content of the staged files. A
// file on disk can already have other changes.
func (s Staged) ReadCode(exclude Exclude, reads func(name string) bool, line func(Line)) (Code, error) {
	var code Code
	var list []StagedFile
	for _, f := range s.List {
		if IsOwn(f.Name, exclude) && reads(f.Name) {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		return code, nil
	}

	// One Git for all files, because starting one for each takes long.
	cmd := gitCommand(s.root, "cat-file", "--batch")
	ask, err := cmd.StdinPipe()
	if err != nil {
		return code, err
	}
	answer, err := cmd.StdoutPipe()
	if err != nil {
		return code, err
	}
	if err := cmd.Start(); err != nil {
		return code, gitError(err, nil)
	}
	defer func() { // closing both also ends a Git that still wants to print something
		ask.Close()
		answer.Close()
		cmd.Wait()
	}()
	answers := bufio.NewReader(answer)
	for _, f := range list {
		// The answer is "<id> blob <size>", the content and a line break.
		fmt.Fprintln(ask, f.id)
		first, err := answers.ReadString('\n')
		if err != nil {
			return code, fmt.Errorf("git cat-file stopped at %s: %w", f.Name, err)
		}
		about := strings.Fields(first)
		if len(about) != 3 {
			code.Unread = append(code.Unread, f.Name) // "<id> missing"
			continue
		}
		size, err := strconv.ParseInt(about[2], 10, 64)
		if err != nil {
			return code, fmt.Errorf("git cat-file printed something unknown: %q", first)
		}
		if size > MaxFile {
			if _, err := io.CopyN(io.Discard, answers, size+1); err != nil {
				return code, err
			}
			continue
		}
		data := make([]byte, size+1)
		if _, err := io.ReadFull(answers, data); err != nil {
			return code, err
		}
		if text := bytes.NewReader(data[:size]); isText(text) {
			reads(f.Name) // the caller remembers what it asked for the current file
			code.read(f.Name, text, line)
		}
	}
	return code, nil
}

// IsOwn reports whether ReadCode would come to a file on its way through the folder.
func IsOwn(name string, exclude Exclude) bool {
	for i, c := range name {
		if c != '/' {
			continue
		}
		if dir := path.Base(name[:i]); SkipDir(dir) || IsTestDir(dir) || exclude.Has(name[:i], true) {
			return false
		}
	}
	return !IsTestFile(path.Base(name)) && !IsGenerated(name) && !exclude.Has(name, false)
}

func gitOutput(root string, args ...string) ([]byte, error) {
	var says bytes.Buffer
	cmd := gitCommand(root, args...)
	cmd.Stderr = &says
	out, err := cmd.Output()
	if err != nil {
		return nil, gitError(err, says.Bytes())
	}
	return out, nil
}

func gitError(err error, says []byte) error {
	first, _, _ := strings.Cut(strings.TrimSpace(string(says)), "\n")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return errors.New("to know what is staged, Oopsdex needs Git, but it isn't installed")
	case strings.Contains(first, "not a git repository"):
		return errors.New("this folder isn't in a Git repository, so nothing can be staged. Without --staged, Oopsdex checks all files")
	case first != "":
		return fmt.Errorf("git says: %s", first)
	}
	return fmt.Errorf("git: %w", err)
}

// gitCommand starts Git in a folder. The settings of a project can name a program that Git
// starts, like core.fsmonitor. A project from the internet can bring them, so they are off.
func gitCommand(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"-C", root, "-c", "core.fsmonitor=false", "-c", "core.pager=cat"}, args...)...)
	cmd.Env = append(gitEnv(os.Environ(), root), "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0",
		// For a missing object, Git would start the core.sshCommand of the project. Older versions only
		// know the second one of these.
		"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=none")
	return cmd
}

// gitEnv makes the settings right that Git gives to a hook. Their paths start at the current
// folder, and with only GIT_DIR, Git takes any folder for the main one. GIT_INDEX_FILE stays: it
// says what is in this commit, for example with "git commit -a", and it always starts at the main
// folder of the repository.
func gitEnv(env []string, root string) []string {
	if filepath.Clean(root) == "." {
		return env
	}
	hasTree := slices.ContainsFunc(env, func(v string) bool { return strings.HasPrefix(v, "GIT_WORK_TREE=") })
	var out []string
	for _, v := range env {
		name, value, _ := strings.Cut(v, "=")
		switch name {
		case "GIT_DIR":
			if !hasTree {
				continue
			}
			v = name + "=" + absolute(value)
		case "GIT_WORK_TREE":
			v = name + "=" + absolute(value)
		}
		out = append(out, v)
	}
	return out
}

func absolute(name string) string {
	if full, err := filepath.Abs(name); err == nil {
		return full
	}
	return name
}
