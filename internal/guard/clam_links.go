//go:build !windows

package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// clamLinks is a folder of Oopsdex with links to files whose names ClamAV can't read from a list: ones with a line break,
// and very long paths. So they need no start of their own.
type clamLinks struct {
	folder string
	count  int
}

// fineName says whether ClamAV reads a path from a list as it is.
func fineName(name string) bool {
	return len(name) < clamLongest && !strings.ContainsFunc(name, unicode.IsControl)
}

// name gives the name for the list. ok is false if there is none.
func (l *clamLinks) name(file string) (name string, ok bool) {
	if fineName(file) {
		return file, true
	}
	if l.folder == "" {
		folder, err := os.MkdirTemp("", "oopsdex-")
		if err != nil {
			return "", false
		}
		l.folder = folder
	}
	l.count++
	name = filepath.Join(l.folder, fmt.Sprint(l.count))
	return name, fineName(name) && os.Symlink(file, name) == nil
}

func (l *clamLinks) remove() {
	if l.folder != "" {
		os.RemoveAll(l.folder) // this removes the links, and never what they lead to
	}
}
