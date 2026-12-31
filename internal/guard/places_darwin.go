package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// running gives the running programs. unread says whose programs it can't see.
func running() (list []process, unread []string) {
	out, err := lsof("-nP", "-d", "txt", "-F", "pfn")
	programs := readLsofPrograms(out)
	if len(programs) == 0 && err != nil {
		return nil, []string{"the running programs"}
	}
	for pid, file := range programs {
		list = append(list, process{pid: pid, file: file})
	}
	slices.SortFunc(list, func(a, b process) int { return a.pid - b.pid })
	if os.Geteuid() != 0 {
		unread = append(unread, "the programs of other users, and the ones that macOS runs as an administrator")
	}
	return list, unread
}

// disksNow asks macOS for its list. To ask about a folder itself could take for ever, if the other computer is off.
func disksNow() disks {
	out := disks{at: map[string]Reason{}}
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return out
	}
	list := make([]unix.Statfs_t, n+10)
	if n, err = unix.Getfsstat(list, unix.MNT_NOWAIT); err != nil {
		return out
	}
	for _, d := range list[:n] {
		folder := unix.ByteSliceToString(d.Mntonname[:])
		switch kind := unix.ByteSliceToString(d.Fstypename[:]); {
		case kind == "devfs" || kind == "autofs":
			out.at[folder] = ReasonSpecial
		case d.Flags&unix.MNT_LOCAL == 0:
			out.at[folder] = ReasonNetwork
		}
	}
	return out
}

// cloudOnly says whether the content of a file is only in iCloud or in another cloud. To read it would download it.
func cloudOnly(info fs.FileInfo) bool {
	const dataless = 0x40000000 // SF_DATALESS
	about, ok := info.Sys().(*syscall.Stat_t)
	return ok && about.Flags&dataless != 0
}

// arrived is when a file got its place or its rights. A program can't set it back, like the time of the last change.
func arrived(info fs.FileInfo) time.Time {
	if about, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(about.Ctimespec.Sec, about.Ctimespec.Nsec)
	}
	return info.ModTime()
}

// userFolders gives the folder for downloads and the desktop. The Finder translates only what it shows.
func userFolders() (downloads, desktop string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", ""
	}
	return filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop")
}
