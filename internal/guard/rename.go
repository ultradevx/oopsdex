package guard

import (
	"errors"
	"os"
)

// renameNew gives a file in a folder another name, but never the name of another file.
func renameNew(place *os.Root, from, to string) error {
	err := renameSystem(place, from, to)
	if !errors.Is(err, errors.ErrUnsupported) {
		return err
	}
	return renameSlowly(place, from, to)
}

// renameSlowly is for a disk that can't do that in one step. An empty file takes the name first, so nobody else can.
func renameSlowly(place *os.Root, from, to string) error {
	if _, err := place.Lstat(from); err != nil {
		return err
	}
	f, err := place.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	if err := place.Rename(from, to); err != nil {
		if info, there := place.Lstat(to); there == nil && info.Mode().IsRegular() && info.Size() == 0 {
			place.Remove(to)
		}
		return err
	}
	return nil
}
