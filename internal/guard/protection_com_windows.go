package guard

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The Security Center of Windows knows every antivirus program, not only the one of Microsoft, and it answers
// without an administrator. It speaks COM: an object is a pointer to a list of functions, in a fixed order.
// https://learn.microsoft.com/en-us/windows/win32/api/iwscapi/

const (
	wscFirewall  = 1
	wscAntivirus = 4
)

var (
	wscapi         = windows.NewLazySystemDLL("wscapi.dll")
	wscHealth      = wscapi.NewProc("WscGetSecurityProviderHealth")
	ole32          = windows.NewLazySystemDLL("ole32.dll")
	createInstance = ole32.NewProc("CoCreateInstance")
	freeText       = windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysFreeString")
	shellItem      = windows.NewLazySystemDLL("shell32.dll").NewProc("SHCreateItemFromParsingName")
	propertyKey    = windows.NewLazySystemDLL("propsys.dll").NewProc("PSGetPropertyKeyFromName")

	productListClass = windows.GUID{Data1: 0x17072F7B, Data2: 0x9ABE, Data3: 0x4A74, Data4: [8]byte{0xA2, 0x61, 0x1E, 0xB7, 0x6B, 0x55, 0x10, 0x7A}}
	productList      = windows.GUID{Data1: 0x722A338C, Data2: 0x6E8E, Data3: 0x4E72, Data4: [8]byte{0xAC, 0x27, 0x14, 0x17, 0xFB, 0x0C, 0x81, 0xC2}}
	shellItem2       = windows.GUID{Data1: 0x7E9FB0D3, Data2: 0x919F, Data3: 0x4307, Data4: [8]byte{0xAB, 0x2E, 0x9B, 0x18, 0x60, 0x31, 0x0C, 0x93}}
)

// The places of the functions that Oopsdex uses. Every object starts with the three of IUnknown, and those of
// the Security Center have four more, from IDispatch.
const (
	comRelease = 2

	listInitialize = 7
	listCount      = 8
	listItem       = 9

	productName       = 7
	productState      = 8
	productSignatures = 9

	itemGetInt32 = 16
)

type comObject struct{ functions *[32]uintptr }

// call runs one function of the object. The line below keeps every pointer in args where it is, as long as
// Windows uses it.
//
//go:uintptrescapes
func (o *comObject) call(function int, args ...uintptr) (ok bool) {
	result, _, _ := syscall.SyscallN(o.functions[function], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return int32(result) == 0
}

// withCOM runs do on one thread that is ready for COM.
func withCOM(do func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// 1 means that the thread was ready before. It has to be closed too.
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && err != syscall.Errno(1) {
		return
	}
	defer windows.CoUninitialize()
	do()
}

func there(procs ...*windows.LazyProc) bool {
	for _, p := range procs {
		if p.Find() != nil {
			return false
		}
	}
	return true
}

// securityHealth asks the Security Center. Without its service, it would always say that everything is bad,
// so then its answer doesn't count.
func securityHealth(kind uint32) winHealth {
	if !there(wscHealth) {
		return winSilent
	}
	health := int32(-1)
	result, _, _ := wscHealth.Call(uintptr(kind), uintptr(unsafe.Pointer(&health)))
	switch {
	case int32(result) != 0:
		return winSilent
	case health == 0:
		return winGood
	case health == 2, health == 3: // bad, or turned off for some time
		return winPoor
	}
	return winSilent
}

// securityProducts gives the programs of one kind that are registered in the Security Center. The firewall of
// Windows itself isn't in its list, but Microsoft Defender is.
func securityProducts(kind uint32) (products []winProduct) {
	if !there(createInstance, freeText) {
		return nil
	}
	withCOM(func() {
		var list *comObject
		const inThisProcess = 1
		result, _, _ := createInstance.Call(uintptr(unsafe.Pointer(&productListClass)), 0, inThisProcess,
			uintptr(unsafe.Pointer(&productList)), uintptr(unsafe.Pointer(&list)))
		if int32(result) != 0 || list == nil {
			return
		}
		defer list.call(comRelease)
		var count int32
		if !list.call(listInitialize, uintptr(kind)) || !list.call(listCount, uintptr(unsafe.Pointer(&count))) {
			return
		}
		for i := range min(count, 20) {
			var product *comObject
			if !list.call(listItem, uintptr(i), uintptr(unsafe.Pointer(&product))) || product == nil {
				continue
			}
			if p, ok := readProduct(product); ok {
				products = append(products, p)
			}
			product.call(comRelease)
		}
	})
	return products
}

func readProduct(product *comObject) (p winProduct, ok bool) {
	var name *uint16
	if product.call(productName, uintptr(unsafe.Pointer(&name))) && name != nil {
		p.name = windows.UTF16PtrToString(name)
		freeText.Call(uintptr(unsafe.Pointer(name)))
	}
	if !product.call(productState, uintptr(unsafe.Pointer(&p.state))) {
		return p, false
	}
	signatures := int32(0)
	const upToDate = 1
	p.fresh = product.call(productSignatures, uintptr(unsafe.Pointer(&signatures))) && signatures == upToDate
	return p, true
}

// driveProtection asks for what the Explorer knows about a drive like C:\. Everything else about BitLocker
// needs an administrator.
func driveProtection(drive string) (protection int32, known bool) {
	if !there(shellItem, propertyKey) {
		return 0, false
	}
	path, err := windows.UTF16PtrFromString(drive)
	if err != nil {
		return 0, false
	}
	name, err := windows.UTF16PtrFromString("System.Volume.BitLockerProtection")
	if err != nil {
		return 0, false
	}
	withCOM(func() {
		var key struct {
			format windows.GUID
			id     uint32
		}
		if result, _, _ := propertyKey.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&key))); int32(result) != 0 {
			return
		}
		var item *comObject
		result, _, _ := shellItem.Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&shellItem2)), uintptr(unsafe.Pointer(&item)))
		if int32(result) != 0 || item == nil {
			return
		}
		defer item.call(comRelease)
		known = item.call(itemGetInt32, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&protection)))
	})
	return protection, known
}
