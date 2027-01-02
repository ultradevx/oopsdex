package clipboard

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	setClipboardData = user32.NewProc("SetClipboardData")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
)

const moveable = 0x2 // GMEM_MOVEABLE, which the clipboard needs

// Write copies a text. Without an error, the clipboard has it.
func Write(text string) error {
	units, err := syscall.UTF16FromString(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n"))
	if err != nil {
		return errors.New("the text has a zero in it")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := open(); err != nil {
		return err
	}
	defer closeClipboard.Call()

	size := uintptr(len(units) * 2)
	data, _, err := globalAlloc.Call(moveable, size)
	if data == 0 {
		return fmt.Errorf("GlobalAlloc: %w", err)
	}
	to, _, err := globalLock.Call(data)
	if to == 0 {
		globalFree.Call(data)
		return fmt.Errorf("GlobalLock: %w", err)
	}
	copyMemory.Call(to, uintptr(unsafe.Pointer(&units[0])), size)
	globalUnlock.Call(data)
	if ok, _, err := emptyClipboard.Call(); ok == 0 {
		globalFree.Call(data)
		return fmt.Errorf("EmptyClipboard: %w", err)
	}
	if ok, _, err := setClipboardData.Call(unicodeText, data); ok == 0 {
		globalFree.Call(data) // only after an error: otherwise it belongs to Windows now
		return fmt.Errorf("SetClipboardData: %w", err)
	}
	return nil
}
