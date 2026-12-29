package dashboard

import (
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

// clipboard returns the text that the user copied, or nothing. Windows Terminal pastes by
// itself. The older console window doesn't while keys arrive one by one: there, Ctrl+V is
// a key like the others.
func clipboard() string {
	// The thread that opens the clipboard must also close it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	opened := false
	for range 10 { // another program can have it open for a moment
		if ok, _, _ := openClipboard.Call(0); ok != 0 {
			opened = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !opened {
		return ""
	}
	defer closeClipboard.Call()

	data, _, _ := getClipboardData.Call(unicodeText)
	if data == 0 {
		return "" // a picture, for example
	}
	text, _, _ := globalLock.Call(data)
	if text == 0 {
		return ""
	}
	defer globalUnlock.Call(data)
	size, _, _ := globalSize.Call(data)
	units := make([]uint16, min(size/2, maxPaste))
	if len(units) == 0 {
		return ""
	}
	copyMemory.Call(uintptr(unsafe.Pointer(&units[0])), text, uintptr(len(units)*2))
	for i, unit := range units {
		if unit == 0 {
			units = units[:i]
			break
		}
	}
	return string(utf16.Decode(units))
}
