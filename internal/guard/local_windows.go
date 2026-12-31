package guard

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

// networkDrive says whether a path is on a drive like Z: that is a folder of another computer.
func networkDrive(file string) bool {
	drive := filepath.VolumeName(file)
	if drive == "" {
		return false
	}
	root, err := windows.UTF16PtrFromString(drive + `\`)
	return err == nil && windows.GetDriveType(root) == windows.DRIVE_REMOTE
}
