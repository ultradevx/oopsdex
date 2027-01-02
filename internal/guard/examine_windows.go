package guard

import (
	"context"
	"errors"
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// blocked says whether the antivirus program doesn't let anybody open a file. Then Windows gives this
// error and not the content.
func blocked(err error) bool {
	return errors.Is(err, windows.ERROR_VIRUS_INFECTED) || errors.Is(err, windows.ERROR_VIRUS_DELETED)
}

// signer asks Windows who made a program or an installer.
func signer(_ context.Context, file string, kind Kind) (Signed, string) {
	switch kind {
	case KindWindowsProgram, KindWindowsLibrary, KindWindowsInstaller:
		return signature(file)
	}
	return Unknown, ""
}

func refused(context.Context, string, Kind) bool { return false }

// originOf reads the stream that a browser writes next to a file.
func originOf(file string) Origin {
	f, err := os.Open(file + ":Zone.Identifier")
	if err != nil {
		return Origin{}
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, 64<<10))
	return readZone(data)
}

var (
	wintrust       = windows.NewLazySystemDLL("wintrust.dll")
	providerData   = wintrust.NewProc("WTHelperProvDataFromStateData")
	providerSigner = wintrust.NewProc("WTHelperGetProvSignerFromChain")
	providerCert   = wintrust.NewProc("WTHelperGetProvCertFromChain")
)

// makerOf gives the name in the certificate of a signature that Windows just checked. state is what it
// remembers about that check.
func makerOf(state windows.Handle) string {
	for _, p := range []*windows.LazyProc{providerData, providerSigner, providerCert} {
		if p.Find() != nil {
			return ""
		}
	}
	data, _, _ := providerData.Call(uintptr(state))
	if data == 0 {
		return ""
	}
	signer, _, _ := providerSigner.Call(data, 0, 0, 0)
	if signer == 0 {
		return ""
	}
	found, _, _ := providerCert.Call(signer, 0)
	if found == 0 {
		return ""
	}
	// The start of CRYPT_PROVIDER_CERT. The memory belongs to Windows, so nothing moves it.
	cert := *(**struct {
		size    uint32
		context *windows.CertContext
	})(unsafe.Pointer(&found))
	if cert.context == nil {
		return ""
	}
	name := make([]uint16, 256)
	windows.CertGetNameString(cert.context, windows.CERT_NAME_SIMPLE_DISPLAY_TYPE, 0, nil, &name[0], uint32(len(name)))
	return windows.UTF16ToString(name)
}
