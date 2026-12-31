package guard

import (
	"context"

	"golang.org/x/sys/unix"
)

// blocked, signer and refused have no answer on Linux: it has no signatures of programs.
func blocked(error) bool                                    { return false }
func signer(context.Context, string, Kind) (Signed, string) { return Unknown, "" }
func refused(context.Context, string, Kind) bool            { return false }

// originOf reads what some programs write to a file, like "curl --xattr".
func originOf(file string) Origin {
	o := Origin{URL: webAddress(string(attribute(file, "user.xdg.origin.url"))), Page: webAddress(string(attribute(file, "user.xdg.referrer.url")))}
	o.Internet = o.URL != ""
	return o
}

func attribute(file, name string) []byte {
	b := make([]byte, 64<<10)
	n, err := unix.Getxattr(file, name, b)
	if err != nil {
		return nil
	}
	return b[:n]
}
