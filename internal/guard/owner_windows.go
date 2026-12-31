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
