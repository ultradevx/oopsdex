//go:build linux || darwin

package guard

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

// originMarks are the attributes that say where a file came from.
var originMarks = []string{"com.apple.quarantine", "user.xdg.origin.url", "user.xdg.referrer.url"}

// readMarks reads what browsers and other programs wrote to a file, like where it came from.
func readMarks(file string) map[string][]byte {
	names := make([]byte, 64<<10)
	n, err := unix.Listxattr(file, names)
	if err != nil {
		return nil
	}
	out := map[string][]byte{}
	for name := range strings.SplitSeq(string(names[:n]), "\x00") {
		// The others on Linux belong to the system.
		if name == "" || runtime.GOOS == "linux" && !strings.HasPrefix(name, "user.") {
			continue
		}
		if value := attribute(file, name); value != nil {
			out[name] = value
		}
	}
	return out
}

// writeMarks writes them again. An error is only for the ones about where it came from: without them, the system
// wouldn't warn about the file any more.
func writeMarks(file string, marks map[string][]byte) error {
	var failed error
	for name, value := range marks {
		if err := unix.Setxattr(file, name, value, 0); err != nil && slices.Contains(originMarks, name) {
			failed = errors.Join(failed, fmt.Errorf("the mark that says where the file came from: %w", err))
		}
	}
	return failed
}
