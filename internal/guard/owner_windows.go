package guard

import (
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// owner is whose file it is. Windows has rights instead, see marks_windows.go.
type owner struct{ User, Group int }

func ownerOf(fs.FileInfo) *owner              { return nil }
func giveOwner(*os.Root, string, *owner) bool { return true }

// otherNames is how many other names a file has.
func otherNames(file string, _ fs.FileInfo) int {
	f, err := os.Open(file)
	if err != nil {
		return 0
	}
	defer f.Close()
	var about windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &about) != nil || about.NumberOfLinks < 2 {
		return 0
	}
	return int(about.NumberOfLinks) - 1
}

// finalPath says where a folder really is. Everybody can make a junction, which is a link to a folder, and Go doesn't
// follow it in EvalSymlinks. "" if Windows doesn't say it, like for a disk without a letter.
func finalPath(folder string) string {
	name, err := windows.UTF16PtrFromString(folder)
	if err != nil {
		return ""
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	path := make([]uint16, 1<<15) // no path is longer
	n, err := windows.GetFinalPathNameByHandle(h, &path[0], uint32(len(path)), 0)
	if err != nil || int(n) >= len(path) {
		return ""
	}
	return usualPath("windows", windows.UTF16ToString(path[:n]))
}

// inWindowsFolder asks the disk itself, because a path can have another name for the same folder.
func inWindowsFolder(file string) bool {
	windowsFolder, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return false
	}
	system, err := os.Stat(windowsFolder)
	if err != nil {
		return false
	}
	temp, errTemp := os.Stat(filepath.Join(windowsFolder, "Temp"))
	for folder := filepath.Dir(file); ; folder = filepath.Dir(folder) {
		info, err := os.Stat(folder)
		switch {
		case err == nil && errTemp == nil && os.SameFile(info, temp):
			return false
		case err == nil && os.SameFile(info, system):
			return true
		case folder == filepath.Dir(folder):
			return false
		}
	}
}
