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

// rightMarks are attributes of Linux with more rights. They get their value last, because other changes take it away.
var rightMarks = []string{"system.posix_acl_access", "security.capability"}

// readMarks reads what belongs to a file, but isn't its content: where it came from, and on macOS also things like
// its icon. An error means that some of it would get lost.
func readMarks(file string) (map[string][]byte, error) {
	names, err := attributeOf(func(b []byte) (int, error) { return unix.Listxattr(file, b) })
	if errors.Is(err, unix.ENOTSUP) {
		return nil, nil // this disk has no such things
	} else if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	size := 0
	for name := range strings.SplitSeq(string(names), "\x00") {
		// The others on Linux belong to the system.
		if name == "" || runtime.GOOS == "linux" && !strings.HasPrefix(name, "user.") && !slices.Contains(rightMarks, name) {
			continue
		}
		value, err := attributeOf(func(b []byte) (int, error) { return unix.Getxattr(file, name, b) })
		if errors.Is(err, unix.ENODATA) || errors.Is(err, unix.ERANGE) {
			return nil, ErrFileChanged
		} else if err != nil {
			return nil, fmt.Errorf("%w (%s)", ErrTooMuch, name)
		}
		if size += len(value); size > mostMarks {
			return nil, ErrTooMuch
		}
		out[name] = value
	}
	return out, nil
}

// attributeOf asks first how much there is.
func attributeOf(ask func(b []byte) (int, error)) ([]byte, error) {
	n, err := ask(nil)
	if err != nil || n == 0 {
		return []byte{}, err
	}
	if n > mostMarks {
		return nil, ErrTooMuch
	}
	b := make([]byte, n)
	n, err = ask(b)
	return b[:max(n, 0)], err
}

// writeMarks writes them again, and gives the names that aren't possible. An error is only for the ones about where it
// came from: without them, the system wouldn't warn about the file any more.
func writeMarks(file string, marks map[string][]byte) (missing []string, failed error) {
	for name, value := range marks {
		if slices.Contains(rightMarks, name) {
			continue
		}
		if err := unix.Setxattr(file, name, value, 0); err != nil && slices.Contains(originMarks, name) {
			failed = errors.Join(failed, fmt.Errorf("the mark that says where the file came from: %w", err))
		} else if err != nil {
			missing = append(missing, name)
		}
	}
	return missing, failed
}

// writeRights says what isn't possible.
func writeRights(file string, marks map[string][]byte) (lost []string) {
	for _, name := range rightMarks {
		if value, has := marks[name]; has && unix.Setxattr(file, name, value, 0) != nil {
			lost = []string{lostRights}
		}
	}
	return lost
}

// holdBasics is only for Windows.
func holdBasics(string, map[string][]byte) (give func(string) []string, done func()) {
	return func(string) []string { return nil }, func() {}
}
