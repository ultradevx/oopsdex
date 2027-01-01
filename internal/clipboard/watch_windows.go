package clipboard

import (
	"context"
	"encoding/binary"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// CanWatch says whether this system tells a program that somebody copied something.
const CanWatch = true

var (
	emptyClipboard  = user32.NewProc("EmptyClipboard")
	addListener     = user32.NewProc("AddClipboardFormatListener")
	removeListener  = user32.NewProc("RemoveClipboardFormatListener")
	registerFormat  = user32.NewProc("RegisterClipboardFormatW")
	hasFormat       = user32.NewProc("IsClipboardFormatAvailable")
	registerClass   = user32.NewProc("RegisterClassExW")
	createWindow    = user32.NewProc("CreateWindowExW")
	destroyWindow   = user32.NewProc("DestroyWindow")
	defaultWindow   = user32.NewProc("DefWindowProcW")
	getMessage      = user32.NewProc("GetMessageW")
	dispatchMessage = user32.NewProc("DispatchMessageW")
	postMessage     = user32.NewProc("PostMessageW")
	postQuit        = user32.NewProc("PostQuitMessage")
	moduleHandle    = kernel32.NewProc("GetModuleHandleW")
)

const (
	onlyMessages    = ^uintptr(2) // HWND_MESSAGE, which is -3: a window that nobody can see
	messageClose    = 0x0010      // WM_CLOSE
	messageDestroy  = 0x0002      // WM_DESTROY
	messageChanged  = 0x031D      // WM_CLIPBOARDUPDATE
	maxWatchedBytes = 1 << 17     // a longer text is no command
)

// windowClass is WNDCLASSEXW.
type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}

// message is MSG.
type message struct {
	window         uintptr
	id             uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

// The window can't have a Go function of its own, because Windows only has room for some of them. So there is one
// for the whole program, and one Watch at a time.
var (
	watching sync.Mutex
	changed  func()
	class    = sync.OnceValues(func() (uintptr, error) {
		instance, _, _ := moduleHandle.Call(0)
		name, _ := syscall.UTF16PtrFromString("OopsdexClipboard")
		c := windowClass{instance: instance, name: name, proc: syscall.NewCallback(handle)}
		c.size = uint32(unsafe.Sizeof(c))
		atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&c)))
		if atom == 0 {
			return 0, fmt.Errorf("RegisterClassEx: %w", err)
		}
		return atom, nil
	})
)

func handle(window uintptr, id uint32, wparam, lparam uintptr) uintptr {
	switch id {
	case messageChanged:
		changed()
		return 0
	case messageClose:
		destroyWindow.Call(window)
		return 0
	case messageDestroy:
		removeListener.Call(window)
		postQuit.Call(0)
		return 0
	}
	answer, _, _ := defaultWindow.Call(window, uintptr(id), wparam, lparam)
	return answer
}

// Watch calls copied with each text that somebody copies, until ctx ends. Before it reads anything, it asks wanted. It
// leaves out what a program marked as private, like a password manager does, and what is too long for a command.
func Watch(ctx context.Context, wanted func() bool, copied func(text string)) error {
	watching.Lock()
	defer watching.Unlock()
	// A window belongs to the thread that made it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	atom, err := class()
	if err != nil {
		return err
	}
	changed = func() {
		if ctx.Err() != nil || !wanted() || private() {
			return
		}
		if text, err := read(maxWatchedBytes); err == nil {
			copied(text)
		}
	}
	instance, _, _ := moduleHandle.Call(0)
	window, _, err := createWindow.Call(0, atom, 0, 0, 0, 0, 0, 0, onlyMessages, 0, instance, 0)
	if window == 0 {
		return fmt.Errorf("CreateWindowEx: %w", err)
	}
	if ok, _, err := addListener.Call(window); ok == 0 {
		destroyWindow.Call(window)
		return fmt.Errorf("AddClipboardFormatListener: %w", err)
	}
	defer context.AfterFunc(ctx, func() { postMessage.Call(window, messageClose, 0, 0) })()

	for {
		var m message
		more, _, err := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		switch int32(more) {
		case 0: // the window is closed
			return nil
		case -1:
			return fmt.Errorf("GetMessage: %w", err)
		}
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Private formats: what is there when a program doesn't want others to read or keep a text. See
// https://learn.microsoft.com/en-us/windows/win32/dataxchg/clipboard-formats#cloud-clipboard-and-clipboard-history-formats.
// The second one is from KeePass, and others use it too.
var (
	neverRead = []string{"ExcludeClipboardContentFromMonitorProcessing", "Clipboard Viewer Ignore"}
	keepOut   = "CanIncludeInClipboardHistory" // with the number 0
)

func format(name string) uintptr {
	text, _ := syscall.UTF16PtrFromString(name)
	id, _, _ := registerFormat.Call(uintptr(unsafe.Pointer(text))) // the same number for every program
	return id
}

func private() bool {
	has := func(name string) bool {
		ok, _, _ := hasFormat.Call(format(name))
		return ok != 0
	}
	for _, name := range neverRead {
		if has(name) {
			return true
		}
	}
	return has(keepOut) && number(keepOut) == 0
}

// number reads a format that only has a number. If it can't, it gives 0.
func number(name string) uint32 {
	if open() != nil {
		return 0
	}
	defer closeClipboard.Call()
	data, _, _ := getClipboardData.Call(format(name))
	if data == 0 {
		return 0
	}
	at, _, _ := globalLock.Call(data)
	if at == 0 {
		return 0
	}
	defer globalUnlock.Call(data)
	if size, _, _ := globalSize.Call(data); size < 4 {
		return 0
	}
	var b [4]byte
	copyMemory.Call(uintptr(unsafe.Pointer(&b[0])), at, 4)
	return binary.LittleEndian.Uint32(b[:])
}

// Empty takes this text out of the clipboard. If there is something else now, it stays.
func Empty(old string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := open(); err != nil {
		return err
	}
	defer closeClipboard.Call()
	if now, err := text(maxWatchedBytes); err != nil || now != old {
		return nil
	}
	if ok, _, err := emptyClipboard.Call(); ok == 0 {
		return fmt.Errorf("EmptyClipboard: %w", err)
	}
	return nil
}
