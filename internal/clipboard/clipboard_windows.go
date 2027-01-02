package clipboard

import (
	"errors"
	"runtime"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	getClipboardData = user32.NewProc("GetClipboardData")

	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	globalLock   = kernel32.NewProc("GlobalLock")
	globalUnlock = kernel32.NewProc("GlobalUnlock")
	globalSize   = kernel32.NewProc("GlobalSize")
	copyMemory   = kernel32.NewProc("RtlMoveMemory")
)

const unicodeText = 13 // CF_UNICODETEXT

// Read returns the text in the clipboard. It asks Windows itself, because PowerShell needs a
// second to start.
func Read() (string, error) { return read(0) }

// read is Read, but it doesn't even copy a text with more than most bytes. 0 is for any length.
func read(most uintptr) (string, error) {
	// The thread that opens the clipboard must also close it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := open(); err != nil {
		return "", err
	}
	defer closeClipboard.Call()
	return text(most)
}

func open() error {
	for range 10 { // another program can have it open for a moment
		if ok, _, _ := openClipboard.Call(0); ok != 0 {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.New("another program uses the clipboard right now. Try again")
}

// text reads the clipboard that this thread has open.
func text(most uintptr) (string, error) {
	data, _, _ := getClipboardData.Call(unicodeText)
	if data == 0 {
		return "", ErrNoText // a picture, for example
	}
	text, _, _ := globalLock.Call(data)
	if text == 0 {
		return "", ErrNoText
	}
	defer globalUnlock.Call(data)
	size, _, _ := globalSize.Call(data)
	if most > 0 && size > most {
		return "", ErrNoText
	}
	units := make([]uint16, size/2)
	if len(units) == 0 {
		return "", ErrNoText
	}
	copyMemory.Call(uintptr(unsafe.Pointer(&units[0])), text, uintptr(len(units)*2))
	for i, unit := range units {
		if unit == 0 {
			units = units[:i]
			break
		}
	}
	if len(units) == 0 {
		return "", ErrNoText
	}
	return string(utf16.Decode(units)), nil
}
