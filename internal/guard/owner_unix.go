//go:build !windows

package guard

import (
	"io/fs"
	"os"
	"syscall"
)

// owner is whose file it is. nil on Windows.
type owner struct {
	User  int `json:"user"`
	Group int `json:"group"`
}

func ownerOf(info fs.FileInfo) *owner {
	if about, ok := info.Sys().(*syscall.Stat_t); ok {
		return &owner{int(about.Uid), int(about.Gid)}
	}
	return nil
}

// giveOwner gives a file its owner back, and says whether it has the right one now.
func giveOwner(place *os.Root, name string, o *owner) bool {
	info, err := place.Lstat(name)
	if o == nil || err != nil {
		return o == nil
	}
	if now := ownerOf(info); now != nil && *now == *o {
		return true
	}
	return place.Lchown(name, o.User, o.Group) == nil
}

// otherNames is how many other names a file has.
func otherNames(_ string, info fs.FileInfo) int {
	if about, ok := info.Sys().(*syscall.Stat_t); ok && about.Nlink > 1 {
		return int(about.Nlink) - 1
	}
	return 0
}

func inWindowsFolder(string) bool { return false }

// isHeld is only for Windows. The others delete a file also if a program has it open.
func isHeld(string) bool { return false }

// finalPath is only for Windows. For the others, realFile follows all links.
func finalPath(string) string { return "" }
