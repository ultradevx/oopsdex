package guard

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// morePlaces gives the programs of the places that few programs use: services, events of WMI, and entries
// that put a program in the place of another one. It only reads, and needs no administrator.
func morePlaces() (starts []Start, unread []string) {
	folder, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		folder = `C:\Windows`
	}
	r := &regReader{paths: winPaths{folder, isFile}}
	starts = slices.Concat(r.services(), r.instead(), r.after(), r.login(), r.appInit(), r.objects())
	events, closed := wmiStarts(r.paths)
	return append(starts, events...), append(r.unread, closed...)
}

type regReader struct {
	paths  winPaths
	unread []string
}

var regRoots = map[string]registry.Key{"HKLM": registry.LOCAL_MACHINE, "HKCU": registry.CURRENT_USER}

// open opens a key like HKLM\SOFTWARE\…, and remembers one that needs an administrator.
func (r *regReader) open(name string) (registry.Key, bool) {
	root, path, _ := strings.Cut(name, `\`)
	key, err := registry.OpenKey(regRoots[root], path, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		if !gone(err) {
			r.unread = append(r.unread, name)
		}
		return 0, false
	}
	return key, true
}

func gone(err error) bool {
	return errors.Is(err, registry.ErrNotExist) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) || errors.Is(err, windows.ERROR_KEY_DELETED)
}

// each calls f for each key in a key.
func (r *regReader) each(name string, f func(name string, key registry.Key)) {
	key, ok := r.open(name)
	if !ok {
		return
	}
	defer key.Close()
	names, err := key.ReadSubKeyNames(-1)
	if err != nil {
		r.unread = append(r.unread, name)
	}
	for _, n := range names { // from the open key, because a whole path takes longer
		one, err := registry.OpenKey(key, n, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			if !gone(err) {
				r.unread = append(r.unread, name+`\`+n)
			}
			continue
		}
		f(n, one)
		one.Close()
	}
}

// text reads a text, also one with names of variables like %SystemRoot%.
func text(key registry.Key, name string) string {
	value, _, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}
	return expanded(value)
}

func expanded(value string) string {
	if full, err := registry.ExpandString(value); err == nil {
		return full
	}
	return value
}

func regNumber(key registry.Key, name string) uint64 {
	n, _, err := key.GetIntegerValue(name)
	if errors.Is(err, registry.ErrUnexpectedType) {
		n, _ = strconv.ParseUint(text(key, name), 0, 64)
	}
	return n
}

func (r *regReader) services() []Start {
	var list []service
	r.each(servicesKey, func(name string, key registry.Key) {
		s := service{Name: name, Image: text(key, "ImagePath"), Type: regNumber(key, "Type"), Start: regNumber(key, "Start")}
		if s.Type&serviceProgram != 0 && s.Start != serviceOff && strings.Contains(strings.ToLower(s.Image), "svchost") {
			parameters, err := registry.OpenKey(key, "Parameters", registry.QUERY_VALUE)
			switch {
			case err == nil:
				s.DLL = text(parameters, "ServiceDll")
				parameters.Close()
			case !gone(err):
				s.NoDLL = true
				r.unread = append(r.unread, servicesKey+`\`+name+`\Parameters`)
			}
			if s.DLL == "" {
				s.DLL = text(key, "ServiceDll")
			}
		}
		list = append(list, s)
	})
	return readServices(list, r.paths)
}

func (r *regReader) instead() (out []Start) {
	r.each(imageKey, func(name string, key registry.Key) {
		if command := text(key, "Debugger"); command != "" {
			out = append(out, readInstead(name, name, command, r.paths))
		}
		// With UseFilter, there is a key for each path of the program.
		if regNumber(key, "UseFilter") == 0 {
			return
		}
		r.each(imageKey+`\`+name, func(filter string, key registry.Key) {
			if command := text(key, "Debugger"); command != "" {
				of := text(key, "FilterFullPath")
				if of == "" {
					of = name
				}
				out = append(out, readInstead(name+`\`+filter, of, command, r.paths))
			}
		})
	})
	return out
}

func (r *regReader) after() (out []Start) {
	const switchedOn = 0x200 // FLG_MONITOR_SILENT_PROCESS_EXIT
	r.each(exitKey, func(name string, key registry.Key) {
		command := text(key, "MonitorProcess")
		if command == "" {
			return
		}
		if options, ok := r.open(imageKey + `\` + name); ok {
			defer options.Close()
			if regNumber(options, "GlobalFlag")&switchedOn != 0 {
				out = append(out, readAfter(name, command, r.paths))
			}
		}
	})
	return out
}

func (r *regReader) login() (out []Start) {
	for _, root := range []string{"HKLM", "HKCU"} {
		if key, ok := r.open(root + `\` + loginKey); ok {
			for _, value := range []string{"Shell", "Userinit"} {
				out = append(out, readLogin(root, value, text(key, value), r.paths)...)
			}
			key.Close()
		}
	}
	return out
}

func (r *regReader) appInit() (out []Start) {
	secure := false
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\SecureBoot\State`, registry.QUERY_VALUE); err == nil {
		secure = regNumber(key, "UEFISecureBootEnabled") == 1
		key.Close()
	}
	for _, name := range []string{`HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows`, `HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows NT\CurrentVersion\Windows`} {
		if key, ok := r.open(name); ok {
			if regNumber(key, "LoadAppInit_DLLs") != 0 {
				out = append(out, readAppInit(name, text(key, "AppInit_DLLs"), secure, r.paths)...)
			}
			key.Close()
		}
	}
	return out
}

func (r *regReader) objects() (out []Start) {
	for _, classes := range []string{`Software\Classes\CLSID`, `Software\Classes\WOW6432Node\CLSID`} {
		all, err := registry.OpenKey(registry.LOCAL_MACHINE, classes, registry.QUERY_VALUE)
		if err != nil {
			if !gone(err) {
				r.unread = append(r.unread, `HKLM\`+classes)
			}
			continue
		}
		r.each(`HKCU\`+classes, func(id string, key registry.Key) {
			for _, server := range []string{"InprocServer32", "LocalServer32"} {
				user := objectIn(key, server)
				if user.Server == "" {
					continue
				}
				// Some computers have thousands of these, and nearly all are the same as for the computer.
				computer := objectIn(all, id+`\`+server)
				if computer == user {
					continue
				}
				user, computer = user.expanded(), computer.expanded()
				if s, ok := readObject(`HKCU\`+classes+`\`+id+`\`+server, id, user, computer, r.paths); ok {
					out = append(out, s)
				}
			}
		})
		all.Close()
	}
	return out
}

func objectIn(key registry.Key, server string) object {
	k, err := registry.OpenKey(key, server, registry.QUERY_VALUE)
	if err != nil {
		return object{}
	}
	defer k.Close()
	var o object
	o.Server, _, _ = k.GetStringValue("")
	if strings.Contains(strings.ToLower(o.Server), "mscoree") {
		o.CodeBase, _, _ = k.GetStringValue("CodeBase")
	}
	return o
}

func (o object) expanded() object {
	return object{Server: expanded(o.Server), CodeBase: expanded(o.CodeBase)}
}

var (
	catalogOpen    = wintrust.NewProc("CryptCATAdminAcquireContext2")
	catalogHash    = wintrust.NewProc("CryptCATAdminCalcHashFromFileHandle2")
	catalogFind    = wintrust.NewProc("CryptCATAdminEnumCatalogFromHash")
	catalogDone    = wintrust.NewProc("CryptCATAdminReleaseCatalogContext")
	catalogRelease = wintrust.NewProc("CryptCATAdminReleaseContext")
)

// inCatalog says whether Windows has the file in one of its lists of signed files. Many programs of Windows,
// like cmd.exe, have their signature there and not in the file. Only an administrator can add a list.
func inCatalog(program string) bool {
	for _, p := range []*windows.LazyProc{catalogOpen, catalogHash, catalogFind, catalogDone, catalogRelease} {
		if p.Find() != nil {
			return false
		}
	}
	f, err := os.Open(program)
	if err != nil {
		return false
	}
	defer f.Close()
	for _, algorithm := range []string{"SHA256", "SHA1"} {
		name, _ := windows.UTF16PtrFromString(algorithm)
		var admin windows.Handle
		if ok, _, _ := catalogOpen.Call(uintptr(unsafe.Pointer(&admin)), 0, uintptr(unsafe.Pointer(name)), 0, 0); ok == 0 {
			continue
		}
		hash := make([]byte, 64)
		size := uint32(len(hash))
		found := uintptr(0)
		if ok, _, _ := catalogHash.Call(uintptr(admin), f.Fd(), uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&hash[0])), 0); ok != 0 {
			if found, _, _ = catalogFind.Call(uintptr(admin), uintptr(unsafe.Pointer(&hash[0])), uintptr(size), 0, 0); found != 0 {
				catalogDone.Call(uintptr(admin), found, 0)
			}
		}
		catalogRelease.Call(uintptr(admin), 0)
		if found != 0 {
			return true
		}
	}
	return false
}
