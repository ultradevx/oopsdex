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
	return windows.MoveFileEx(old, name, windows.MOVEFILE_WRITE_THROUGH)
}
