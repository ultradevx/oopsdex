package guard

import (
	"errors"

	"golang.org/x/sys/windows"
)

// isHeld says whether Windows doesn't let anybody delete this file because a program runs from it, or has loaded it like
// a DLL. Then nobody can write to it either.
func isHeld(file string) bool {
	h, err := openMore(file, windows.FILE_WRITE_DATA)
	if err != nil {
		return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
	}
	windows.CloseHandle(h)
	return false
}

// isWritten says whether a program has this file open to write to it. Windows opens a file for somebody who allows
// only readers next to them only if nobody writes.
func isWritten(file string) bool {
	name, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return false
	}
	f, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
	}
	windows.CloseHandle(f)
	return false
}
