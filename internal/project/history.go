package project

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// History has every version of every file that the commits of a folder have, the oldest first.
type History struct {
	Versions []Version
	Commits  int  // of all branches and tags, also those that changed nothing in the folder
	Shallow  bool // older commits are missing here, like after "git clone --depth 1"
	root     string
}

// Version is what a commit put into a file.
type Version struct {
	Name   string // relative to the folder, with "/"
	ID     string // of the content in Git. Two versions with the same one are the same
	Commit string
	Date   string // when the commit was written, like 2025-03-04
	// OrOlder says that the commits before this one are missing, so one of them can have it too.
	OrOlder bool
}

// ReadHistory asks Git for the commits of all branches and tags. The files are the ones that
// ReadCode would read, if they were still there. The commit of a version is the first one that has
// it, but the same content can come again under another name, or after it was changed.
func ReadHistory(root string, exclude Exclude, reads func(name string) bool) (History, error) {
	h := History{root: root}
	if info, err := os.Stat(root); err != nil {
		return h, err
	} else if !info.IsDir() {
		return h, fmt.Errorf("%s isn't a folder", root)
	}
	about, err := h.ask("rev-parse", "--is-inside-work-tree", "--is-shallow-repository", "--show-prefix")
	if err != nil {
		return h, err
	}
	parts := strings.SplitN(about, "\n", 3)
	if len(parts) != 3 || parts[0] != "true" {
		return h, fmt.Errorf("%s has no files of a project. Use a folder of your project", root)
	}
	h.Shallow = parts[1] == "true"
	prefix := strings.TrimSuffix(parts[2], "\n") // the way from the main folder, like "app/"

	// Most options switch off a setting of the project that would change the output or, like
	// log.showSignature, start a program. A stash isn't asked for, because it stays on this computer.
	args := []string{"-c", "diff.relative=false", "log", "--branches", "--tags", "--remotes"}
	if _, err := h.ask("rev-parse", "--quiet", "--verify", "HEAD"); err == nil {
		args = append(args, "HEAD") // it can be on no branch. Without a commit, it would be an error
	}
	args = append(args, "--date-order", "--reverse", "--format=%x02%H %ad %P", "--date=short", "--no-show-signature",
		"--raw", "-z", "--no-abbrev", "--no-renames", "--root", "--no-ext-diff", "--no-textconv", "-O/dev/null", // Git knows this name on Windows too
		"-c", // for a merge, only the files that are different from both sides
		"--")
	err = h.run(args, nil, func(out *bufio.Reader) error { return h.read(out, prefix, exclude, reads) })
	return h, err
}

// commitMark is before the name of each commit. No line about a file starts with it.
const commitMark = "\x02"

// read reads the output of "git log --raw -z". After each commit, a changed file has two parts:
// ":100644 100755 <old id> <new id> M", and its name. For a merge, there is one more ":", mode and
// old id for each commit that it joins.
func (h *History) read(out *bufio.Reader, prefix string, exclude Exclude, reads func(name string) bool) error {
	names := map[string]string{} // the name from the main folder → from this one, or "" to leave it out
	seen := map[[2]string]bool{} // name and content
	var commit Version           // without a file
	for {
		part, err := out.ReadString(0)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		part = strings.Trim(part, "\n\x00")
		if part == "" {
			continue
		}
		if id, ok := strings.CutPrefix(part, commitMark); ok {
			about := strings.Fields(id) // the commit, its date and the commits before it
			if len(about) < 2 {
				return fmt.Errorf("git log printed something unknown: %q", part)
			}
			commit = Version{Commit: about[0], Date: about[1], OrOlder: h.Shallow && len(about) == 2}
			h.Commits++
			continue
		}
		about := strings.Fields(part)
		sides := len(part) - len(strings.TrimLeft(part, ":")) // 1, or how many commits a merge joins
		if sides == 0 || len(about) != 2*sides+3 {
			return fmt.Errorf("git log printed something unknown: %q", part)
		}
		name, err := out.ReadString(0)
		if err != nil {
			return fmt.Errorf("git log stopped too early: %w", err)
		}
		name = strings.TrimSuffix(name, "\x00")
		if mode := about[sides]; strings.TrimLeft(mode, ":") != "100644" && mode != "100755" {
			continue // deleted, a link or a submodule
		}
		own, ok := names[name]
		if !ok {
			if rest, inside := strings.CutPrefix(name, prefix); inside && IsOwn(rest, exclude) && reads(rest) {
				own = rest
			}
			names[name] = own
		}
		id := about[2*sides+1]
		if own == "" || seen[[2]string{own, id}] {
			continue
		}
		v := commit
		v.Name, v.ID = own, strings.Clone(id) // a copy, so that the rest of the line can be forgotten
		seen[[2]string{own, v.ID}] = true
		h.Versions = append(h.Versions, v)
	}
}

// Read calls content for each of the contents, in their order and with their place in the list.
// It leaves out what ReadCode leaves out too: files that are too big. missing are the ones that
// Git doesn't have.
func (h *History) Read(ids []string, content func(i int, text []byte)) (missing []int, err error) {
	// The sizes come first, because reading every version of a big video only for that takes long.
	var small []int
	err = h.run([]string{"cat-file", "--batch-check", "--buffer"}, ids, func(out *bufio.Reader) error {
		for i := range ids {
			size, ok, err := objectSize(out)
			switch {
			case err != nil:
				return err
			case !ok:
				missing = append(missing, i)
			case size <= MaxFile:
				small = append(small, i)
			}
		}
		return nil
	})
	if err != nil || len(small) == 0 {
		return missing, err
	}
	some := make([]string, len(small))
	for n, i := range small {
		some[n] = ids[i]
	}
	return missing, h.run([]string{"cat-file", "--batch", "--buffer"}, some, func(out *bufio.Reader) error {
		for _, i := range small {
			size, ok, err := objectSize(out)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("git has lost %s", ids[i])
			}
			text := make([]byte, size+1) // a line break comes after it
			if _, err := io.ReadFull(out, text); err != nil {
				return err
			}
			content(i, text[:size:size])
		}
		return nil
	})
}

// objectSize reads a line like "<id> blob <size>". ok is false for "<id> missing".
func objectSize(out *bufio.Reader) (size int64, ok bool, err error) {
	line, err := out.ReadString('\n')
	if err != nil {
		return 0, false, err
	}
	about := strings.Fields(line)
	if len(about) == 2 && about[1] == "missing" {
		return 0, false, nil
	}
	if len(about) == 3 {
		if size, err = strconv.ParseInt(about[2], 10, 64); err == nil && size >= 0 {
			return size, true, nil
		}
	}
	return 0, false, fmt.Errorf("git cat-file printed something unknown: %q", line)
}

// ask gives what a short command of Git prints.
func (h *History) ask(args ...string) (string, error) {
	var all []byte
	err := h.run(args, nil, func(out *bufio.Reader) (err error) {
		all, err = io.ReadAll(out)
		return err
	})
	return string(all), err
}

// run starts Git, gives it the lines, and lets read take the output at the same time. So the
// history can be much bigger than the memory.
func (h *History) run(args, lines []string, read func(out *bufio.Reader) error) error {
	cmd := gitCommand(h.root, args...)
	cmd.Env = append(cmd.Env, "GIT_NO_REPLACE_OBJECTS=1") // the commits as they are, for everybody
	var says bytes.Buffer
	cmd.Stderr = &says
	if len(lines) > 0 {
		cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return h.why(err, "")
	}
	wrong := read(bufio.NewReaderSize(pipe, 1<<16))
	pipe.Close() // also ends a Git that still wants to print something
	err = cmd.Wait()
	if says := strings.TrimSpace(says.String()); err != nil && says != "" {
		return h.why(err, says) // it says more than that the output stopped
	}
	if wrong != nil {
		return wrong
	}
	return h.why(err, "")
}

// why makes an error of Git clear.
func (h *History) why(err error, says string) error {
	lines := strings.Split(says, "\n")
	fatal := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "fatal: ") })
	first := lines[max(fatal, 0)]
	switch {
	case err == nil:
		return nil
	case errors.Is(err, exec.ErrNotFound):
		return errors.New("to read old commits, Oopsdex needs Git, but it isn't installed")
	case strings.Contains(first, "not a git repository"):
		return errors.New("this folder isn't in a Git repository, so there are no old commits. Without --history, Oopsdex checks the files as they are now")
	case strings.Contains(first, "promisor remote"), strings.Contains(first, "not allowed"):
		return errors.New("some files of old commits aren't on this computer, because the copy was made with git clone --filter. " +
			"This downloads them: git fetch --refetch --no-filter")
	case first != "":
		return fmt.Errorf("git says: %s", first)
	}
	return fmt.Errorf("git: %w", err)
}
