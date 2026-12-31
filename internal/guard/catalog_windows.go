package guard

import (
	"encoding/hex"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Many files of Windows have no signature inside. A catalog has their hashes, and one signature for all
// of them. These functions ask Windows for the catalogs that it has itself, so a catalog next to a
// download proves nothing.
var (
	acquireCatalogs = wintrust.NewProc("CryptCATAdminAcquireContext2")
	releaseCatalogs = wintrust.NewProc("CryptCATAdminReleaseContext")
	hashForCatalogs = wintrust.NewProc("CryptCATAdminCalcHashFromFileHandle2")
	catalogWithHash = wintrust.NewProc("CryptCATAdminEnumCatalogFromHash")
	releaseCatalog  = wintrust.NewProc("CryptCATAdminReleaseCatalogContext")
	catalogInfo     = wintrust.NewProc("CryptCATCatalogInfoFromContext")
)

// catalogFile is CATALOG_INFO of Windows.
type catalogFile struct {
	size uint32
	name [windows.MAX_PATH]uint16
}

// catalogMember is WINTRUST_CATALOG_INFO of Windows.
type catalogMember struct {
	size           uint32
	version        uint32
	catalogPath    *uint16
	memberTag      *uint16
	memberPath     *uint16
	memberFile     windows.Handle
	hash           *byte
	hashSize       uint32
	catalogContext uintptr
	admin          uintptr
}

// catalogSignature asks Windows whether one of its catalogs has this very file, and whether the
// signature of that catalog is right. found is false if no catalog has it.
func catalogSignature(program string) (maker string, found bool) {
	for _, p := range []*windows.LazyProc{acquireCatalogs, releaseCatalogs, hashForCatalogs, catalogWithHash, releaseCatalog, catalogInfo} {
		if p.Find() != nil {
			return "", false // before Windows 8
		}
	}
	file, err := os.Open(program)
	if err != nil {
		return "", false
	}
	defer file.Close()
	// A catalog has hashes of one kind, so each kind is asked for.
	for _, algorithm := range []string{"SHA256", "SHA1"} {
		if maker, found = inCatalog(file, program, algorithm); found {
			return maker, true
		}
	}
	return "", false
}

func inCatalog(file *os.File, program, algorithm string) (maker string, found bool) {
	name, err := windows.UTF16PtrFromString(algorithm)
	if err != nil {
		return "", false
	}
	var admin uintptr
	if ok, _, _ := acquireCatalogs.Call(uintptr(unsafe.Pointer(&admin)), 0, uintptr(unsafe.Pointer(name)), 0, 0); ok == 0 {
		return "", false
	}
	defer releaseCatalogs.Call(admin, 0)

	hash := make([]byte, 64)
	size := uint32(len(hash))
	if _, err := file.Seek(0, 0); err != nil {
		return "", false
	}
	if ok, _, _ := hashForCatalogs.Call(admin, file.Fd(), uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&hash[0])), 0); ok == 0 || size == 0 {
		return "", false
	}
	entry, _, _ := catalogWithHash.Call(admin, uintptr(unsafe.Pointer(&hash[0])), uintptr(size), 0, 0)
	if entry == 0 {
		return "", false
	}
	defer releaseCatalog.Call(admin, entry, 0)
	catalog := catalogFile{}
	catalog.size = uint32(unsafe.Sizeof(catalog))
	if ok, _, _ := catalogInfo.Call(entry, uintptr(unsafe.Pointer(&catalog)), 0); ok == 0 {
		return "", false
	}

	tag, err := windows.UTF16PtrFromString(strings.ToUpper(hex.EncodeToString(hash[:size])))
	if err != nil {
		return "", false
	}
	path, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return "", false
	}
	member := &catalogMember{catalogPath: &catalog.name[0], memberTag: tag, memberPath: path, memberFile: windows.Handle(file.Fd()),
		hash: &hash[0], hashSize: size, admin: admin}
	member.size = uint32(unsafe.Sizeof(*member))
	data := &windows.WinTrustData{
		Size:                            uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:                        windows.WTD_UI_NONE,
		RevocationChecks:                windows.WTD_REVOKE_NONE,
		UnionChoice:                     windows.WTD_CHOICE_CATALOG,
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
		ProvFlags:                       windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(member),
	}
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	if err == nil {
		maker = makerOf(data.StateData)
	}
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	return maker, err == nil
}
