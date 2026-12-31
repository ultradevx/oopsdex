package guard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// zoneMark is the stream where Windows keeps where a file came from.
	zoneMark = "Zone.Identifier"
	// rightsMark is no stream, because these can't have such a name. It has who may do what with the file.
	rightsMark = "/rights"
)

var (
	kernel32    = windows.NewLazySystemDLL("kernel32.dll")
	firstStream = kernel32.NewProc("FindFirstStreamW")
	nextStream  = kernel32.NewProc("FindNextStreamW")
)

// streams gives the names of the other contents of a file, like "Zone.Identifier".
func streams(file string) (out []string, err error) {
	name, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return nil, err
	}
	var found struct { // WIN32_FIND_STREAM_DATA
		size int64
		name [windows.MAX_PATH + 36]uint16
	}
	const standard, end, noStreams = 0, syscall.Errno(38), syscall.Errno(87)
	h, _, err := firstStream.Call(uintptr(unsafe.Pointer(name)), standard, uintptr(unsafe.Pointer(&found)), 0)
	if windows.Handle(h) == windows.InvalidHandle {
		if errors.Is(err, end) || errors.Is(err, noStreams) { // a disk like a USB stick has none
			return nil, nil
		}
		return nil, err
	}
	defer windows.FindClose(windows.Handle(h))
	for {
		stream := strings.TrimPrefix(windows.UTF16ToString(found.name[:]), ":")
		if stream, ok := strings.CutSuffix(stream, ":$DATA"); ok && stream != "" { // the one without a name is the file itself
			out = append(out, stream)
		}
		if ok, _, err := nextStream.Call(h, uintptr(unsafe.Pointer(&found))); ok == 0 {
			if errors.Is(err, end) {
				return out, nil
			}
			return nil, err
		}
	}
}

// readMarks reads what belongs to a file, but isn't its content. An error means that some of it would get lost.
func readMarks(file string) (map[string][]byte, error) {
	names, err := streams(file)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	size := 0
	for _, name := range names {
		f, err := os.Open(file + ":" + name)
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(f, mostMarks+1))
		f.Close()
		if err != nil {
			return nil, err
		}
		if size += len(data); size > mostMarks {
			return nil, ErrTooMuch
		}
		out[name] = data
	}
	if rights := rightsOf(file); rights != "" {
		out[rightsMark] = []byte(rights)
	}
	return out, nil
}

// rightsOf gives who may do what with a file. "" if Windows doesn't say it.
func rightsOf(file string) string {
	about, err := windows.GetNamedSecurityInfo(file, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return ""
	}
	return about.String()
}

// writeMarks writes them again, and gives the names that aren't possible. An error is only for the one about where it
// came from: without it, Windows wouldn't warn about the file any more.
func writeMarks(file string, marks map[string][]byte) (missing []string, failed error) {
	for name, data := range marks {
		if name == rightsMark {
			continue
		}
		if err := os.WriteFile(file+":"+name, data, 0o600); err != nil && name == zoneMark {
			failed = fmt.Errorf("the mark that says where the file came from: %w", err)
		} else if err != nil {
			missing = append(missing, name)
		}
	}
	return missing, failed
}

// writeRights changes nothing if the folder gave the file the same rights as before. That is the usual case.
func writeRights(file string, marks map[string][]byte) (ok bool) {
	was := string(marks[rightsMark])
	if was == "" || rightsOf(file) == was {
		return true
	}
	about, err := windows.SecurityDescriptorFromString(was)
	if err != nil {
		return false
	}
	list, _, err := about.DACL()
	if err != nil {
		return false
	}
	what := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if control, _, err := about.Control(); err == nil && control&windows.SE_DACL_PROTECTED != 0 {
		what |= windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	return windows.SetNamedSecurityInfo(file, windows.SE_FILE_OBJECT, what, nil, nil, list, nil) == nil
}
