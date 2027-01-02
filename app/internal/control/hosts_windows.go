package control

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/ultradevx/oopsdex/internal/guard"
)

var (
	replaceFile = kernel32.NewProc("ReplaceFileW")
	forgetNames = windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache")
)

func (computer) Hosts() (string, error) {
	_, text, err := guard.Hosts()
	return text, err
}

// SetHosts writes the new file next to the old one, and lets Windows put it there in one step. So the file is never half
// there, and it keeps its rights. If somebody made it read-only, Windows says no, and it stays like it is.
func (computer) SetHosts(text string) error {
	file, old, err := guard.Hosts()
	if err != nil {
		return err
	}
	if strings.Contains(old, "\x00") {
		return errors.New("the hosts file isn't a normal text")
	}
	fresh := file + ".oopsdex"
	if err := os.Remove(fresh); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	out, err := os.OpenFile(fresh, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer os.Remove(fresh) // only if it is still there
	_, err = out.WriteString(text)
	if err = errors.Join(err, out.Sync(), out.Close()); err != nil {
		return err
	}
	if _, err := os.Lstat(file); errors.Is(err, fs.ErrNotExist) {
		err = os.Rename(fresh, file)
		forget()
		return err
	}
	to, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	from, err := windows.UTF16PtrFromString(fresh)
	if err != nil {
		return err
	}
	// https://learn.microsoft.com/windows/win32/api/winbase/nf-winbase-replacefilew
	if r, _, err := replaceFile.Call(uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(from)), 0, 0, 0, 0); r == 0 {
		return err
	}
	forget()
	return nil
}

// forget lets Windows look at the file again at once. It also does that by itself after a moment.
func forget() {
	if forgetNames.Find() == nil {
		forgetNames.Call()
	}
}
