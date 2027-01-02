package remove

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Trash moves a file into the trash of a Linux desktop. data is the folder ~/.local/share. A file on another disk
// stays: its trash is somewhere else, and the desktop knows better where.
// https://specifications.freedesktop.org/trash-spec/latest/
func Trash(data, file string) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New(file + " isn't a normal file")
	}
	notes, files := filepath.Join(data, "Trash", "info"), filepath.Join(data, "Trash", "files")
	for _, folder := range []string{notes, files} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return err
		}
	}
	base := filepath.Base(file)
	end := filepath.Ext(base)
	name := base
	for n := 2; n < 1000; n++ {
		// The note comes first, and nobody else can take its name after that.
		note := filepath.Join(notes, name+".trashinfo")
		f, err := os.OpenFile(note, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, fs.ErrExist) {
			name = fmt.Sprintf("%s.%d%s", strings.TrimSuffix(base, end), n, end)
			continue
		} else if err != nil {
			return err
		}
		_, err = fmt.Fprintf(f, "[Trash Info]\nPath=%s\nDeletionDate=%s\n", (&url.URL{Path: file}).EscapedPath(), time.Now().Format("2006-01-02T15:04:05"))
		err = errors.Join(err, f.Close())
		if err == nil {
			if _, there := os.Lstat(filepath.Join(files, name)); there == nil {
				err = fs.ErrExist
			} else {
				err = os.Rename(file, filepath.Join(files, name))
			}
		}
		if err != nil {
			os.Remove(note)
		}
		return err
	}
	return errors.New("the trash is full of files with this name")
}
