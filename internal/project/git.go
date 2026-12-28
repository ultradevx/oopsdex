package project

import (
	"os/exec"
	"path/filepath"
)

// Committed reports whether Git has a file of the project exactly as it is now, so that a
// change can be seen with "git diff" and undone. It is false for a file with changes, a new
// file, a file that Git ignores, and a project without Git, or if Git isn't installed. The
// name is relative to the project and uses "/".
func Committed(root, name string) bool {
	cmd := exec.Command("git", "--literal-pathspecs", "-C", root, "status", "--porcelain", "-z",
		"--ignored", "--untracked-files=all", "--", filepath.FromSlash(name))
	out, err := cmd.Output()
	return err == nil && len(out) == 0
}
