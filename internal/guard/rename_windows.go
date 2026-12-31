package guard

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// renameSystem needs no special order: without MOVEFILE_REPLACE_EXISTING, Windows never overwrites a file.
func renameSystem(place *os.Root, from, to string) error {
	old, err := windows.UTF16PtrFromString(filepath.Join(place.Name(), from))
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(filepath.Join(place.Name(), to))
	if err != nil {
		return err
	}
	was, errWas := windows.GetFileAttributes(old)
	if err := windows.MoveFileEx(old, name, windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return err
	}
	// MoveFileEx also marks the file as new for the next backup. But nothing in it is new.
	if now, err := windows.GetFileAttributes(name); errWas == nil && err == nil && now != was {
		windows.SetFileAttributes(name, was)
	}
	return nil
}
