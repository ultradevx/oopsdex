package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// running gives the running programs. unread has the ones whose path only an administrator sees.
func running() (list []process, unread []string) {
	names := programNames()
	if len(names) == 0 {
		return nil, []string{"the running programs"}
	}
	for pid, name := range names {
		file, err := programPath(uint32(pid))
		switch {
		case err == nil:
			list = append(list, process{pid: pid, file: file})
		case errors.Is(err, windows.ERROR_ACCESS_DENIED) && pid > 4 && !slices.Contains(unread, name): // up to 4, it is Windows itself
			unread = append(unread, name)
		}
	}
	slices.SortFunc(list, func(a, b process) int { return a.pid - b.pid })
	slices.Sort(unread)
	return list, unread
}

func disksNow() disks { return disks{drive: farDrive} }

// farDrive says whether a path is on another computer. Already to look at such a path would send that computer
// the name of the user, and a proof that it knows the password.
func farDrive(path string) Reason {
	path = strings.ReplaceAll(path, "/", `\`)
	if rest, ok := strings.CutPrefix(path, `\\?\`); ok {
		if len(rest) >= 4 && strings.EqualFold(rest[:4], `UNC\`) {
			return ReasonNetwork
		}
		path = rest
	}
	if strings.HasPrefix(path, `\\`) {
		return ReasonNetwork
	}
	drive := filepath.VolumeName(path)
	if len(drive) != 2 {
		return ""
	}
	root, err := windows.UTF16PtrFromString(drive + `\`)
	if err == nil && windows.GetDriveType(root) == windows.DRIVE_REMOTE {
		return ReasonNetwork
	}
	return ""
}

// cloudOnly says whether the content of a file is only in OneDrive or in another cloud. To read it would download it.
func cloudOnly(info fs.FileInfo) bool {
	const offline, recallOnOpen, recallOnRead = 0x1000, 0x40000, 0x400000
	about, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && about.FileAttributes&(offline|recallOnOpen|recallOnRead) != 0
}

// arrived is when a file was made in this folder. A copy keeps the time of its last change, but not this one.
func arrived(info fs.FileInfo) time.Time {
	if about, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, about.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}

// userFolders asks Windows for the folder for downloads and the desktop. Often, OneDrive has the desktop.
func userFolders() (downloads, desktop string) {
	folder := func(id *windows.KNOWNFOLDERID, usual string) string {
		if name, err := windows.KnownFolderPath(id, 0); err == nil && filepath.IsAbs(name) {
			return name
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, usual)
	}
	return folder(windows.FOLDERID_Downloads, "Downloads"), folder(windows.FOLDERID_Desktop, "Desktop")
}
