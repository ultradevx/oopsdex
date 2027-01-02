// Package handbook has the signs of malware, the guides, the malware with a name, the security checks and
// the errors for the desktop app in app/. That is a module of its own, so it can't get the files from main.go.
package handbook

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed errors guard guides malware oopsie scam security
var files embed.FS

// Files has the same names as in the repository, like "handbook/guard/start/hidden-command.md".
var Files fs.FS = inRepository{}

type inRepository struct{}

func (inRepository) Open(name string) (fs.File, error) {
	inside, ok := strings.CutPrefix(name, "handbook/")
	if !ok {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return files.Open(inside)
}
