package guard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// zoneMark is the stream where Windows keeps where a file came from.
	zoneMark = "Zone.Identifier"

	// These are no streams, because a stream can't have such a name.
	rightsMark     = "/rights"     // whose file it is, and who may do what with it
	createdMark    = "/created"    // when somebody made it
	attributesMark = "/attributes" // whether it is hidden, for example
)

// keptAttributes are the ones that belong to the file itself. Oopsdex can give all of them back, except the last one.
const keptAttributes = windows.FILE_ATTRIBUTE_READONLY | windows.FILE_ATTRIBUTE_HIDDEN | windows.FILE_ATTRIBUTE_SYSTEM | windows.FILE_ATTRIBUTE_ARCHIVE |
	windows.FILE_ATTRIBUTE_TEMPORARY | windows.FILE_ATTRIBUTE_NOT_CONTENT_INDEXED | windows.FILE_ATTRIBUTE_ENCRYPTED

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
	out[rightsMark] = []byte(rightsOf(file))
	created, attributes, err := basicsOf(file)
	if err != nil {
		return nil, err
	}
	out[createdMark], out[attributesMark] = []byte(created), []byte(attributes)
	return out, nil
}

// basicsOf gives when somebody made a file, and its attributes.
func basicsOf(file string) (created, attributes string, err error) {
	info, err := os.Lstat(file)
	if err != nil {
		return "", "", err
	}
	about, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return "", "", errors.ErrUnsupported
	}
	return time.Unix(0, about.CreationTime.Nanoseconds()).UTC().Format(time.RFC3339Nano), strconv.FormatUint(uint64(about.FileAttributes&keptAttributes), 10), nil
}

// rightsOf gives whose file it is, and who may do what with it. The label is a part of that: a program with a low one
// can change less. "" if Windows doesn't say it.
func rightsOf(file string) string {
	const usual = windows.OWNER_SECURITY_INFORMATION | windows.GROUP_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION
	for _, what := range []windows.SECURITY_INFORMATION{usual | windows.LABEL_SECURITY_INFORMATION, usual} {
		if about, err := windows.GetNamedSecurityInfo(file, windows.SE_FILE_OBJECT, what); err == nil {
			return about.String()
		}
	}
	return ""
}

// writeMarks writes them again, and gives the names that aren't possible. An error is only for the one about where it
// came from: without it, Windows wouldn't warn about the file any more.
func writeMarks(file string, marks map[string][]byte) (missing []string, failed error) {
	for name, data := range marks {
		if strings.HasPrefix(name, "/") {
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

// writeRights gives a file its owner and its rights back, and says what isn't possible. It changes nothing if the
// folder gave the file the same rights as before. That is the usual case.
func writeRights(file string, marks map[string][]byte) (lost []string) {
	was, has := marks[rightsMark]
	if !has || rightsOf(file) == string(was) {
		return lost
	}
	before, err := windows.SecurityDescriptorFromString(string(was))
	if len(was) == 0 || err != nil {
		return append(lost, lostRights)
	}
	want := before.String()
	giveRights(file, before)
	text := rightsOf(file)
	if text == want {
		return lost
	}
	now, err := windows.SecurityDescriptorFromString(text)
	if text == "" || err != nil {
		return append(lost, lostRights)
	}
	a, _, errA := before.Owner()
	b, _, errB := now.Owner()
	if errA != nil || errB != nil || a == nil || b == nil || !a.Equals(b) {
		lost = append(lost, lostOwner)
	}
	if _, rest, _ := strings.Cut(want, "G:"); !strings.HasSuffix(text, "G:"+rest) { // what comes after the owner
		lost = append(lost, lostRights)
	}
	return lost
}

// giveRights writes the rights exactly as they were, also the ones that came from the folder. SetNamedSecurityInfo would
// take these from the folder of today. All of it needs one handle, because each change can take away the right for the next one.
func giveRights(file string, before *windows.SECURITY_DESCRIPTOR) {
	h, err := openMore(file, windows.READ_CONTROL|windows.WRITE_DAC|windows.WRITE_OWNER)
	if err != nil {
		if h, err = openMore(file, windows.READ_CONTROL|windows.WRITE_DAC); err != nil {
			return
		}
	}
	defer windows.CloseHandle(h)
	parts := []windows.SECURITY_INFORMATION{windows.GROUP_SECURITY_INFORMATION, windows.DACL_SECURITY_INFORMATION, windows.OWNER_SECURITY_INFORMATION}
	if control, _, err := before.Control(); err == nil {
		if control&windows.SE_DACL_AUTO_INHERITED != 0 {
			before.SetControl(windows.SE_DACL_AUTO_INHERIT_REQ, windows.SE_DACL_AUTO_INHERIT_REQ) // without it, Windows leaves that sign out
		}
		if control&windows.SE_SACL_PRESENT != 0 {
			parts = append(parts, windows.LABEL_SECURITY_INFORMATION)
			if control&windows.SE_SACL_AUTO_INHERITED != 0 {
				before.SetControl(windows.SE_SACL_AUTO_INHERIT_REQ, windows.SE_SACL_AUTO_INHERIT_REQ)
			}
		}
	}
	for _, part := range parts {
		windows.SetKernelObjectSecurity(h, part, before) // writeRights looks at what is there afterwards
	}
}

// holdBasics opens a file to give it its attributes back, and the time when somebody made it. After the file has its
// rights and its name, somebody has to call give, which says what isn't possible. Before that, it would be too early: new
// rights set the sign that a backup needs the file, and Windows gives a new name the time of the last file with this name,
// if that one was there some seconds ago. But later is too late to open the file, because its rights can forbid it.
// Nobody can write marks any more after give, if the file is read-only.
func holdBasics(file string, marks map[string][]byte) (give func(file string) (lost []string), done func()) {
	created, attributes := string(marks[createdMark]), string(marks[attributesMark])
	if created == "" {
		return func(string) []string { return nil }, func() {}
	}
	h, errOpen := openMore(file, windows.FILE_WRITE_ATTRIBUTES)
	give = func(file string) (lost []string) {
		at, errTime := time.Parse(time.RFC3339Nano, created)
		flags, errFlags := strconv.ParseUint(attributes, 10, 32)
		if errOpen == nil && errTime == nil && errFlags == nil {
			if flags &^= windows.FILE_ATTRIBUTE_ENCRYPTED; flags == 0 {
				flags = windows.FILE_ATTRIBUTE_NORMAL // this means none. A zero changes nothing
			}
			t := windows.NsecToFiletime(at.UnixNano())
			about := struct { // FILE_BASIC_INFO
				created, accessed, written, changed int64 // a zero changes nothing
				attributes                          uint32
			}{attributes: uint32(flags)}
			about.created = int64(t.HighDateTime)<<32 | int64(t.LowDateTime)
			windows.SetFileInformationByHandle(h, windows.FileBasicInfo, (*byte)(unsafe.Pointer(&about)), uint32(unsafe.Sizeof(about)))
		}
		nowCreated, nowAttributes, err := basicsOf(file)
		if err != nil || nowCreated != created {
			lost = append(lost, "it looks as if somebody made it at another time")
		}
		if err != nil || nowAttributes != attributes {
			lost = append(lost, "it isn't hidden or encrypted in the same way as before")
		}
		return lost
	}
	return give, func() {
		if errOpen == nil {
			windows.CloseHandle(h)
		}
	}
}

// openMore opens a file for a change of what isn't its content.
func openMore(file string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return windows.InvalidHandle, err
	}
	return windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
}
