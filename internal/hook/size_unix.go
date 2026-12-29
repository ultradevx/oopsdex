//go:build linux || darwin

package hook

import (
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/term"
)

// copySize gives the terminal of the shell the size of the real one.
func copySize(control *os.File) {
	if columns, rows, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
		setSize(control, rows, columns)
	}
}

func setSize(control *os.File, rows, columns int) error {
	size := struct{ rows, columns, x, y uint16 }{rows: uint16(rows), columns: uint16(columns)}
	return ioctl(control, syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size)))
}
