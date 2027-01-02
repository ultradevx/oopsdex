package guard

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// WMI has no functions for Go, so this calls its COM objects directly. The command Get-CimInstance of
// PowerShell gives the same, but it takes about a second, and --watch asks every 30 seconds.

// wmiPatience is how long Oopsdex waits for an answer. The service can hang, or start only now.
const wmiPatience = 10 * time.Second

// wmiStarts gives what the events of WMI start.
func wmiStarts(p winPaths) (starts []Start, unread []string) {
	type answer struct {
		starts []Start
		unread []string
	}
	done := make(chan answer, 1)
	namespaces := []string{`root\subscription`, `root\default`}
	go func() {
		var a answer
		// COM belongs to a thread.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err == nil || errors.Is(err, syscall.Errno(1)) { // 1: it was on already
			defer windows.CoUninitialize()
		}
		administrator := windows.GetCurrentProcessToken().IsElevated()
		for _, namespace := range namespaces {
			found, all, err := wmiNamespace(namespace, p)
			if place := unreadConsumers(namespace, all, administrator, err); place != "" {
				a.unread = append(a.unread, place)
			}
			a.starts = append(a.starts, found...)
		}
		done <- a
	}()
	select {
	case a := <-done:
		return a.starts, a.unread
	case <-time.After(wmiPatience):
		for _, namespace := range namespaces {
			unread = append(unread, unreadConsumers(namespace, 0, false, errSlow))
		}
		return nil, unread
	}
}

// wmiNamespace reads one namespace. all counts also the consumers that start nothing.
func wmiNamespace(namespace string, p winPaths) (starts []Start, all int, err error) {
	services, err := wmiConnect(namespace)
	if err != nil {
		return nil, 0, err
	}
	defer services.release()
	var consumers []consumer
	err = services.each("__EventConsumer", func(o *wmiObject) {
		all++
		consumers = append(consumers, consumer{Class: o.text("__CLASS"), Name: o.text("Name"), Template: o.text("CommandLineTemplate"), Program: o.text("ExecutablePath"),
			Script: o.text("ScriptText"), File: o.text("ScriptFileName")})
	})
	if err != nil {
		return nil, all, err
	}
	var filters []filter
	var bindings []binding
	err = errors.Join(
		services.each("__EventFilter", func(o *wmiObject) { filters = append(filters, filter{o.text("Name"), o.text("Query")}) }),
		services.each("__FilterToConsumerBinding", func(o *wmiObject) {
			bindings = append(bindings, binding{o.text("Consumer"), o.text("Filter")})
		}))
	return readConsumers(namespace, consumers, filters, bindings, p), all, err
}

// wmiObject is a comObject whose answer is more than yes or no: the end of a list is no error, and a slow answer is one.
type wmiObject comObject

// The places of the functions in that list, from the file wbemcli.h of Windows.
const (
	locatorConnectServer  = 3
	servicesInstances     = 18 // CreateInstanceEnum
	enumNext              = 4
	objectGet             = 4
	wmiForwardOnly        = 0x20
	wmiReturnImmediately  = 0x10
	wmiMaxWait            = 0x80
	wmiNoMore             = 1
	wmiTimedOut           = 0x40004
	authenticationDefault = 0xffffffff
	authenticationCall    = 3 // RPC_C_AUTHN_LEVEL_CALL
	impersonate           = 3 // RPC_C_IMP_LEVEL_IMPERSONATE
	inThisProcess         = 1 // CLSCTX_INPROC_SERVER
)

// call calls a function. args can point to variables, and Go must not move these before the call is over.
//
//go:uintptrescapes
func (o *wmiObject) call(function int, args ...uintptr) uint32 {
	result, _, _ := syscall.SyscallN(o.functions[function], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return uint32(result)
}

func (o *wmiObject) release() { o.call(comRelease) }

func failed(result uint32) bool { return int32(result) < 0 }

var (
	oleaut32     = windows.NewLazySystemDLL("oleaut32.dll")
	proxyBlanket = ole32.NewProc("CoSetProxyBlanket")
	newString    = oleaut32.NewProc("SysAllocString")
	clearVariant = oleaut32.NewProc("VariantClear")

	wbemLocator  = windows.GUID{Data1: 0x4590f811, Data2: 0x1d3a, Data3: 0x11d0, Data4: [8]byte{0x89, 0x1f, 0x00, 0xaa, 0x00, 0x4b, 0x2e, 0x24}}
	iWbemLocator = windows.GUID{Data1: 0xdc12a687, Data2: 0x737f, Data3: 0x11cf, Data4: [8]byte{0x88, 0x4d, 0x00, 0xaa, 0x00, 0x4b, 0x2e, 0x24}}
)

// comString makes a text for COM. free gives its memory back.
func comString(text string) (s uintptr, free func()) {
	wide, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0, func() {}
	}
	s, _, _ = newString.Call(uintptr(unsafe.Pointer(wide)))
	return s, func() { freeText.Call(s) }
}

func wmiConnect(namespace string) (*wmiObject, error) {
	var locator, services *wmiObject
	if result, _, _ := createInstance.Call(uintptr(unsafe.Pointer(&wbemLocator)), 0, inThisProcess, uintptr(unsafe.Pointer(&iWbemLocator)), uintptr(unsafe.Pointer(&locator))); failed(uint32(result)) || locator == nil {
		return nil, fmt.Errorf("WMI: %#x", uint32(result))
	}
	defer locator.release()
	name, free := comString(namespace)
	defer free()
	if result := locator.call(locatorConnectServer, name, 0, 0, 0, wmiMaxWait, 0, 0, uintptr(unsafe.Pointer(&services))); failed(result) || services == nil {
		return nil, fmt.Errorf("WMI: %#x", result)
	}
	allowProxy(services)
	return services, nil
}

// allowProxy lets WMI check who asks. Without it, it can refuse the answer.
func allowProxy(o *wmiObject) {
	proxyBlanket.Call(uintptr(unsafe.Pointer(o)), authenticationDefault, authenticationDefault, 0, authenticationCall, impersonate, 0, 0)
}

// each calls f for each object of a class, and of the classes that belong to it.
func (o *wmiObject) each(class string, f func(*wmiObject)) error {
	name, free := comString(class)
	defer free()
	var list *wmiObject
	if result := o.call(servicesInstances, name, wmiForwardOnly|wmiReturnImmediately, 0, uintptr(unsafe.Pointer(&list))); failed(result) || list == nil {
		return fmt.Errorf("WMI: %#x", result)
	}
	defer list.release()
	allowProxy(list)
	for {
		var one *wmiObject
		var count uint32
		result := list.call(enumNext, uintptr(wmiPatience.Milliseconds()), 1, uintptr(unsafe.Pointer(&one)), uintptr(unsafe.Pointer(&count)))
		switch {
		case failed(result):
			return fmt.Errorf("WMI: %#x", result)
		case result == wmiTimedOut:
			return errSlow
		case count == 0 || one == nil: // wmiNoMore
			return nil
		}
		f(one)
		one.release()
	}
}

// text reads a value with a text. "" if the object has no such value.
func (o *wmiObject) text(name string) string {
	const isString = 8 // VT_BSTR
	wide, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var value struct {
		kind uint16
		_    [3]uint16
		text *uint16
		_    uintptr
	}
	if failed(o.call(objectGet, uintptr(unsafe.Pointer(wide)), 0, uintptr(unsafe.Pointer(&value)), 0, 0)) {
		return ""
	}
	defer clearVariant.Call(uintptr(unsafe.Pointer(&value)))
	if value.kind != isString || value.text == nil {
		return ""
	}
	return windows.UTF16PtrToString(value.text)
}
