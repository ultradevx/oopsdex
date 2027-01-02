package guard

import (
	"slices"
	"strings"
)

// readCodesign reads what "codesign -dvv" prints about a program whose signature is right. The first
// authority is the maker. A program that is only signed for this computer has none, so it counts as unsigned.
//
// Before the signature, it prints the path and the identifier. Both can have line breaks in them, and whoever
// signs a program chooses the identifier. So only what comes after the last "Signature size=" counts.
func readCodesign(about []byte) (Signed, string) {
	lines := strings.Split(strings.ReplaceAll(string(about), "\r\n", "\n"), "\n")
	if slices.Contains(lines, "Signature=adhoc") {
		return Unsigned, ""
	}
	start := len(lines)
	for i, line := range lines {
		if strings.HasPrefix(line, "Signature size=") {
			start = i
		}
	}
	for _, line := range lines[start:] {
		if maker, ok := strings.CutPrefix(line, "Authority="); ok {
			return Valid, certificateOwner(maker)
		}
	}
	return Unsigned, ""
}

// goodPackages are how pkgutil describes an installer whose maker is confirmed. All others are not: the
// signature can be from an unknown certificate, or from one that Apple took back.
var goodPackages = []string{
	"signed by a developer certificate issued by Apple for distribution",
	"signed by a certificate trusted by ",
	"signed Apple Software",
}

// readPkgutil reads what "pkgutil --check-signature" prints about an installer.
func readPkgutil(out []byte) (Signed, string) {
	signed, maker := Unknown, ""
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		if status, ok := strings.CutPrefix(line, "Status: "); ok {
			if signed != Unknown {
				return Unsigned, "" // it prints only one. The other is in a name, to look like it
			}
			signed = Unsigned
			if slices.ContainsFunc(goodPackages, func(good string) bool { return strings.HasPrefix(status, good) }) {
				signed = Valid
			}
		}
		if name, ok := strings.CutPrefix(line, "1. "); ok && signed == Valid && maker == "" {
			maker = certificateOwner(name)
		}
	}
	return signed, maker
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
