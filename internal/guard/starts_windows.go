package guard

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// runKeys are the places in the registry for programs that start when somebody logs in. off is where Windows remembers
// the ones that somebody turned off, below approvedKey. For RunOnce, it has no such place.
var runKeys = []struct {
	root registry.Key
	name string
	path string
	off  string
}{
	{registry.CURRENT_USER, "HKCU", `Software\Microsoft\Windows\CurrentVersion\Run`, "Run"},
	{registry.CURRENT_USER, "HKCU", `Software\Microsoft\Windows\CurrentVersion\RunOnce`, ""},
	{registry.LOCAL_MACHINE, "HKLM", `Software\Microsoft\Windows\CurrentVersion\Run`, "Run"},
	{registry.LOCAL_MACHINE, "HKLM", `Software\Microsoft\Windows\CurrentVersion\RunOnce`, ""},
	{registry.LOCAL_MACHINE, "HKLM", `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`, "Run32"},
}

// Starts gives the programs that Windows starts by itself: from the registry, from the startup
// folders, from the task scheduler, and from the places in morePlaces. unread has the places that need an administrator.
func Starts() (starts []Start, unread []string) {
	for _, k := range runKeys {
		from := k.name + `\` + k.path
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			if err != registry.ErrNotExist {
				unread = append(unread, from)
			}
			continue
		}
		off := turnedOffIn(k.root, k.off)
		names, _ := key.ReadValueNames(-1)
		for _, name := range names {
			command, _, err := key.GetStringValue(name)
			if err != nil || command == "" {
				continue
			}
			if full, err := registry.ExpandString(command); err == nil {
				command = full
			}
			starts = append(starts, Start{Name: name, Command: command, Program: programOf(command), Script: scriptOf(windowsCommand(command)), From: from, Off: off[strings.ToLower(name)]})
		}
		key.Close()
	}
	for _, place := range []struct {
		folder string
		root   registry.Key
	}{{os.Getenv("APPDATA"), registry.CURRENT_USER}, {os.Getenv("PROGRAMDATA"), registry.LOCAL_MACHINE}} {
		folder := filepath.Join(place.folder, `Microsoft\Windows\Start Menu\Programs\Startup`)
		files, err := os.ReadDir(folder)
		if err != nil && !os.IsNotExist(err) {
			unread = append(unread, folder)
		}
		off := turnedOffIn(place.root, "StartupFolder")
		for _, f := range files {
			if name := f.Name(); !f.IsDir() && !strings.EqualFold(name, "desktop.ini") {
				file := filepath.Join(folder, name)
				starts = append(starts, Start{Name: name, Command: file, Program: file, From: folder, Off: off[strings.ToLower(name)]})
			}
		}
	}
	hidden := func(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
	if out, err := output(hidden, "schtasks", "/query", "/xml", "ONE"); err == nil {
		for _, s := range readTasks(out) {
			if full, err := registry.ExpandString(s.Command); err == nil {
				s.Command = full
			}
			if full, err := registry.ExpandString(s.Program); err == nil {
				s.Program = full
			}
			if full, err := registry.ExpandString(s.Script); err == nil { // like %TEMP%
				s.Script = full
			}
			starts = append(starts, s)
		}
	} else {
		unread = append(unread, "Task Scheduler")
	}
	more, closed := morePlaces()
	starts, unread = append(starts, more...), append(unread, closed...)
	for i := range starts {
		// Only here it matters, and to ask for all of them takes long.
		if (starts[i].takesPlace() || placeOf(starts[i].Program) == placeUser) && !strings.EqualFold(filepath.Ext(starts[i].Program), ".lnk") {
			starts[i].Signed = signedOnce(starts[i].Program, signed)
		}
	}
	return starts, unread
}

// turnedOffIn gives the names, in small letters, that somebody turned off in one of these places. It only reads.
func turnedOffIn(root registry.Key, place string) map[string]bool {
	if place == "" {
		return nil
	}
	key, err := registry.OpenKey(root, approvedKey+place, registry.QUERY_VALUE)
	if err != nil {
		return nil // nobody ever turned something off here
	}
	defer key.Close()
	off := map[string]bool{}
	names, _ := key.ReadValueNames(-1)
	for _, name := range names {
		if data, _, err := key.GetBinaryValue(name); err == nil && TurnedOff(data) {
			off[strings.ToLower(name)] = true
		}
	}
	return off
}

func signed(program string) Signed {
	s, _ := signature(program)
	return s
}

// signature asks Windows whether the signature in a program is right, and who made it. It doesn't use
// the network.
func signature(program string) (signed Signed, maker string) {
	if info, err := stat(program); err != nil || info.IsDir() {
		return Unknown, ""
	}
	name, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return Unknown, ""
	}
	data := &windows.WinTrustData{
		Size:             uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:         windows.WTD_UI_NONE,
		RevocationChecks: windows.WTD_REVOKE_NONE,
		UnionChoice:      windows.WTD_CHOICE_FILE,
		StateAction:      windows.WTD_STATEACTION_VERIFY,
		ProvFlags:        windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&windows.WinTrustFileInfo{
			Size:     uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})),
			FilePath: name,
		}),
	}
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	if err == nil {
		maker = makerOf(data.StateData)
	}
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	switch {
	case err == nil:
		return Valid, maker
	case errors.Is(err, windows.Errno(windows.TRUST_E_NOSIGNATURE)):
		// Only a file without a signature inside is looked up. A broken one stays broken.
		if maker, found := catalogSignature(program); found {
			return Valid, maker
		}
	}
	return Unsigned, ""
}
