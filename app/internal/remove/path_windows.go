package remove

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// UserPath adds a folder to the PATH of this user, or takes it away. The installer can't do that itself: it can't read
// a PATH that is longer than 1023 letters, and would cut it off.
func UserPath(folder string, on bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) && !on {
		return nil
	} else if err != nil {
		return err
	}
	defer key.Close()
	was, kind, err := key.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		was, kind = "", registry.EXPAND_SZ
	} else if err != nil {
		return err
	}
	now := WithoutFolder(was, folder)
	if on {
		now = WithFolder(was, folder)
	}
	switch {
	case now == was:
		return nil
	case now == "":
		err = key.DeleteValue("Path")
	case kind == registry.SZ:
		err = key.SetStringValue("Path", now)
	default:
		err = key.SetExpandStringValue("Path", now)
	}
	if err == nil {
		TellPath()
	}
	return err
}

// TellPath lets new terminals see it. Without it, that would need a new login.
func TellPath() {
	const broadcast, settingChange, abortIfHung = 0xffff, 0x1a, 2
	what, _ := windows.UTF16PtrFromString("Environment")
	windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(broadcast, settingChange, 0, uintptr(unsafe.Pointer(what)), abortIfHung, 2000, 0)
}
