package guard

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// isWritten says whether a program has this file open to write to it. Linux gives a lease to read a file only if
// nobody does. It is false if Linux can't say it.
func isWritten(file string) bool {
	f, err := os.OpenFile(file, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close() // this also ends the lease
	_, err = unix.FcntlInt(f.Fd(), unix.F_SETLEASE, unix.F_RDLCK)
	if err == nil {
		unix.FcntlInt(f.Fd(), unix.F_SETLEASE, unix.F_UNLCK)
	}
	return errors.Is(err, unix.EAGAIN)
}
