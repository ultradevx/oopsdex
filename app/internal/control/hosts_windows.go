package control

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/ultradevx/oopsdex/internal/guard"
)

var forgetNames = windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache")

func (computer) Hosts() (string, error) {
	_, text, err := guard.Hosts()
	return text, err
}

// SetHosts writes into the file that is there, and never puts a new one in its place: Windows gives the person who makes a
// new file in this folder all rights for it. Then each program of that person could change it, and Windows wouldn't ask.
// If somebody made the file read-only, Windows says no, and it stays like it is.
func (computer) SetHosts(text string) error {
	path, old, err := guard.Hosts()
	if err != nil {
		return err
	}
	if strings.Contains(old, "\x00") {
		return errors.New("the hosts file isn't a normal text")
	}
	var file *os.File
	err = whenFree(func() error { file, err = os.OpenFile(path, os.O_RDWR, 0); return err })
	if errors.Is(err, fs.ErrNotExist) {
		file, err = newHosts(path)
	}
	if err != nil {
		return err
	}
	if err = write(file, text); err != nil {
		err = errors.Join(err, write(file, old))
	}
	err = errors.Join(err, file.Close())
	if forgetNames.Find() == nil {
		forgetNames.Call() // Windows also does that by itself, after a moment
	}
	return err
}

// whenFree tries something again for some seconds while another program has the file open. Windows itself reads it after each
// change, and so does an antivirus program.
func whenFree(do func() error) (err error) {
	for range 30 {
		if err = do(); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return err
}

func write(file *os.File, text string) error {
	if _, err := file.WriteAt([]byte(text), 0); err != nil {
		return err
	}
	return errors.Join(file.Truncate(int64(len(text))), file.Sync())
}

// newHosts makes the file with the rights that Windows gives it: only the system and administrators can change it.
func newHosts(path string) (*os.File, error) {
	sd, err := windows.SecurityDescriptorFromString("O:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;0x1200a9;;;BU)(A;;0x1200a9;;;AC)(A;;0x1200a9;;;S-1-15-2-2)")
	if err != nil {
		return nil, err
	}
	rights := &windows.SecurityAttributes{SecurityDescriptor: sd}
	rights.Length = uint32(unsafe.Sizeof(*rights))
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ, rights, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}
