package hook

import (
	"bytes"
	"os"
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
	var name [128]byte
	if err = ioctl(control, syscall.TIOCPTYGRANT, 0); err == nil {
		err = ioctl(control, syscall.TIOCPTYUNLK, 0)
	}
	if err == nil {
		err = ioctl(control, syscall.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name)))
	}
	if err == nil {
		tty, err = os.OpenFile(string(name[:bytes.IndexByte(name[:], 0)]), os.O_RDWR|syscall.O_NOCTTY, 0)
	}
	if err != nil {
		control.Close()
		return nil, nil, err
	}
	return control, tty, nil
}
