package guard

import "strings"

// readCodesign reads what "codesign -dvv" prints about a program whose signature is right. The first
// authority is the maker. A program that is only signed for this computer has none, so it counts as unsigned.
func readCodesign(about []byte) (Signed, string) {
	for line := range strings.Lines(string(about)) {
		if maker, ok := strings.CutPrefix(line, "Authority="); ok {
			return Valid, certificateOwner(maker)
		}
	}
	return Unsigned, ""
}

// readPkgutil reads what "pkgutil --check-signature" prints about an installer.
func readPkgutil(out []byte) (Signed, string) {
	signed := Unknown
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		if status, ok := strings.CutPrefix(line, "Status: "); ok {
			signed = Unsigned
			if strings.HasPrefix(status, "signed ") && !strings.Contains(status, "untrusted") && !strings.Contains(status, "expired") {
				signed = Valid
			}
		}
		if maker, ok := strings.CutPrefix(line, "1. "); ok && signed == Valid {
			return Valid, certificateOwner(maker)
		}
	}
	return signed, ""
}

// certificateOwner gives the name in a certificate of Apple, like "Developer ID Application: Example
// GmbH (ABCDE12345)".
func certificateOwner(certificate string) string {
	certificate = strings.TrimSpace(certificate)
	if _, name, ok := strings.Cut(certificate, ": "); ok {
		return name
	}
	return certificate
}
