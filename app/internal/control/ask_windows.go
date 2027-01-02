package control

import (
	"errors"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

// The arguments of the second process. See main.go.
const (
	Argument = "--control="     // and a Request
	Answer   = "--control-yes=" // and the name of a try
)

// NewAsker starts program again, and Windows asks for the rights of an administrator.
func NewAsker(program string) Asker {
	return Asker{
		Change: func(request string) (func() Code, error) { return elevate(program, Argument+request) },
		Yes:    func(try string) (func() Code, error) { return elevate(program, Answer+try) },
		No:     func(try string) { signal(eventName("no", try)) },
	}
}

// executeInfo is SHELLEXECUTEINFOW: https://learn.microsoft.com/windows/win32/api/shellapi/ns-shellapi-shellexecuteinfow
type executeInfo struct {
	size, mask                 uint32
	window                     uintptr
	verb, file, params, folder *uint16
	show                       int32
	instance, list             uintptr
	class                      *uint16
	classKey                   uintptr
	hotKey                     uint32
	icon                       uintptr
	process                    windows.Handle
}

var (
	shellExecute = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	foreground   = user32.NewProc("GetForegroundWindow")
	onlySystem   = kernel32.NewProc("SetDefaultDllDirectories")
)

func elevate(program, arg string) (wait func() Code, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err == nil || err == syscall.Errno(1) {
		defer windows.CoUninitialize()
	}
	file, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return nil, err
	}
	params, err := windows.UTF16PtrFromString(windows.EscapeArg(arg))
	if err != nil {
		return nil, err
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	folder, _ := windows.UTF16PtrFromString(system)
	verb, _ := windows.UTF16PtrFromString("runas")
	const keepProcess, noAsync, noErrorWindow = 0x40, 0x100, 0x400
	window, _, _ := foreground.Call()
	info := executeInfo{mask: keepProcess | noAsync | noErrorWindow, window: window, verb: verb, file: file, params: params, folder: folder, show: windows.SW_SHOWNORMAL}
	info.size = uint32(unsafe.Sizeof(info))
	if r, _, err := shellExecute.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return nil, ErrNo
		}
		return nil, err
	}
	if info.process == 0 {
		return nil, errors.New("Windows doesn't say how it went")
	}
	return func() Code {
		defer windows.CloseHandle(info.process)
		var code uint32
		if _, err := windows.WaitForSingleObject(info.process, windows.INFINITE); err != nil || windows.GetExitCodeProcess(info.process, &code) != nil {
			return NotKnown
		}
		return Code(code)
	}, nil
}

// ---- The second process ----

// Second does the work of the second process, and gives its exit code. ok is false if the argument isn't for it.
func Second(program, arg string) (code int, ok bool) {
	request, isChange := cut(arg, Argument)
	try, isAnswer := cut(arg, Answer)
	if !isChange && !isAnswer {
		return 0, false
	}
	const system32 = 0x800
	onlySystem.Call(system32) // a file next to Oopsdex.exe never gets these rights too
	if isAnswer {
		return int(answer(try)), true
	}
	return int(Apply(computer{program: program, second: true}, request, waitForAnswer)), true
}

func cut(arg, start string) (string, bool) {
	if len(arg) < len(start) || arg[:len(start)] != start {
		return "", false
	}
	return arg[len(start):], true
}

const (
	patience = 3 * time.Minute // for somebody who has to find the password
	arrives  = 15 * time.Second
)

func eventName(what, try string) string { return `Local\Oopsdex-` + what + "-" + try }

// waitForAnswer waits until a process with the rights of an administrator says yes. Only such a process can do that: the
// others may not touch this event. The user who sits here can say no.
func waitForAnswer(try, by, desk string) bool {
	who := by
	if who == "" {
		who = "BA" // every administrator
	}
	yes, err := newEvent(eventName("yes", try), "D:P(A;;0x1F0003;;;SY)(A;;0x0002;;;"+who+")S:(ML;;NW;;;HI)")
	if err != nil {
		return false
	}
	defer windows.CloseHandle(yes)
	no, err := newEvent(eventName("no", try), "D:P(A;;0x1F0003;;;SY)(A;;0x0002;;;BA)(A;;0x0002;;;"+desk+")S:(ML;;NW;;;ME)")
	if err != nil {
		return false
	}
	defer windows.CloseHandle(no)
	which, err := windows.WaitForMultipleObjects([]windows.Handle{yes, no}, false, uint32(patience.Milliseconds()))
	return err == nil && which == windows.WAIT_OBJECT_0
}

// newEvent makes an event with these rights. If there is one with this name already, somebody else made it.
func newEvent(name, rights string) (windows.Handle, error) {
	sd, err := windows.SecurityDescriptorFromString(rights)
	if err != nil {
		return 0, err
	}
	attributes := &windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(*attributes))
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	event, err := windows.CreateEvent(attributes, 1, 0, text)
	if err != nil {
		if event != 0 {
			windows.CloseHandle(event)
		}
		return 0, err
	}
	return event, nil
}

func signal(name string) error {
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, text)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	return windows.SetEvent(event)
}

// answer says yes to a try. It only runs after somebody has typed a password that worked.
func answer(try string) Code {
	if !validTry(try) {
		return NotUnderstood
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		return NotElevated
	}
	for end := time.Now().Add(arrives); ; time.Sleep(100 * time.Millisecond) {
		err := signal(eventName("yes", try))
		switch {
		case err == nil:
			return Done
		case errors.Is(err, windows.ERROR_ACCESS_DENIED):
			return WrongUser
		case time.Now().After(end):
			return NotTried
		}
	}
}

// ---- What needs no rights ----

// NewPaths reads and writes the PATH of this user.
func NewPaths(program string) Paths {
	return Paths{Read: readPath, Write: writePath, Own: filepath.Join(filepath.Dir(program), "bin")}
}

func readPath() (p UserPath, err error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return p, nil
	} else if err != nil {
		return p, err
	}
	defer key.Close()
	text, kind, err := key.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		return p, nil
	}
	return UserPath{There: err == nil, Plain: kind == registry.SZ, Text: text}, err
}

func writePath(p UserPath) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, "Environment", registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	switch {
	case !p.There:
		if err = key.DeleteValue("Path"); errors.Is(err, registry.ErrNotExist) {
			err = nil
		}
	case p.Plain:
		err = key.SetStringValue("Path", p.Text)
	default:
		err = key.SetExpandStringValue("Path", p.Text)
	}
	if err == nil {
		remove.TellPath()
	}
	return err
}

// OpenWindows opens a window of Windows: https://learn.microsoft.com/windows/apps/develop/launch/launch-settings
func OpenWindows(page string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	what := map[string]string{
		OwnPassword: "ms-settings:signinoptions",
		Accounts:    "ms-settings:otherusers",
		Unknown:     "ms-settings:windowsdefender",
		Passwords:   filepath.Join(system, "netplwiz.exe"), // it is there in every Windows, also in Home
		Variables:   filepath.Join(system, "rundll32.exe"),
	}[page]
	if what == "" {
		return errors.New("nobody knows this window")
	}
	file, err := windows.UTF16PtrFromString(what)
	if err != nil {
		return err
	}
	var with *uint16
	if page == Variables { // the same as the button in the settings of the system
		with, _ = windows.UTF16PtrFromString(filepath.Join(system, "sysdm.cpl") + ",EditEnvironmentVariables")
	}
	verb, _ := windows.UTF16PtrFromString("open")
	err = windows.ShellExecute(0, verb, file, with, nil, windows.SW_SHOWNORMAL)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return nil // somebody said no
	}
	return err
}
