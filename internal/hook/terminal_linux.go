package hook

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"
)

// openTerminal opens a new terminal: control is the side of the program that shows it, and tty
// the side of the programs that run in it.
func openTerminal() (control, tty *os.File, err error) {
	control, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var number, locked uint32
	if err = ioctl(control, syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&locked))); err == nil {
		err = ioctl(control, syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number)))
	}
	if err == nil {
		tty, err = os.OpenFile("/dev/pts/"+strconv.Itoa(int(number)), os.O_RDWR|syscall.O_NOCTTY, 0)
	}
	if err != nil {
		control.Close()
		return nil, nil, err
	}
	return control, tty, nil
}
