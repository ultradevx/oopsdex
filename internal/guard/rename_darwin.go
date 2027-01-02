package guard

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func renameSystem(place *os.Root, from, to string) error {
	f, err := place.Open(".")
	if err != nil {
		return err
	}
	defer f.Close()
	folder := int(f.Fd())
	err = unix.RenameatxNp(folder, from, folder, to, unix.RENAME_EXCL)
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOSYS) {
		return errors.ErrUnsupported
	}
	return err
}
