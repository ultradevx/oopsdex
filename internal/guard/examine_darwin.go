package guard

import (
	"context"
	"os/exec"
	"strings"
	"unicode"

	"golang.org/x/sys/unix"
)

func blocked(error) bool { return false }

// signer asks macOS who made a program, an app, a disk image or an installer.
func signer(ctx context.Context, file string, kind Kind) (Signed, string) {
	switch kind {
	case KindMacProgram, KindMacApp, KindMacImage:
		return codesigned(ctx, file)
	case KindMacInstaller:
		if strings.ContainsFunc(file, unicode.IsControl) {
			return Unknown, "" // pkgutil prints the name, so it could look like an answer
		}
		out, _ := exec.CommandContext(ctx, "pkgutil", "--check-signature", file).Output()
		return readPkgutil(out)
	}
	return Unknown, ""
}

func codesigned(ctx context.Context, file string) (Signed, string) {
	// Everybody can sign a program without a certificate, or with one that they made themselves. So the
	// certificate must be from Apple.
	if exec.CommandContext(ctx, "codesign", "--verify", "-R=anchor apple generic", file).Run() != nil {
		return Unsigned, ""
	}
	if strings.ContainsFunc(file, unicode.IsControl) {
		return Valid, "" // codesign prints the path, so it could look like a maker
	}
	about, _ := exec.CommandContext(ctx, "codesign", "-dvv", file).CombinedOutput()
	return readCodesign(about)
}

// refused asks macOS whether it would let somebody start an app or an installer. It has no answer for a
// program of the terminal, and for a disk image, the app in it counts.
func refused(ctx context.Context, file string, kind Kind) bool {
	what := map[Kind]string{KindMacApp: "execute", KindMacInstaller: "install"}[kind]
	if what == "" {
		return false
	}
	const no = 3
	_, code, err := ask(ctx, "spctl", "--assess", "--type", what, file)
	return err == nil && code == no
}

// originOf reads what a browser writes to a file.
func originOf(file string) Origin {
	return readMacOrigin(attribute(file, "com.apple.quarantine"), attribute(file, "com.apple.metadata:kMDItemWhereFroms"))
}

func attribute(file, name string) []byte {
	b := make([]byte, 64<<10)
	n, err := unix.Getxattr(file, name, b)
	if err != nil {
		return nil
	}
	return b[:n]
}
