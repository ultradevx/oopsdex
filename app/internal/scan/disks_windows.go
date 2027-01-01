package scan

import "golang.org/x/sys/windows"

// Disks gives the disks that somebody can take out. A large USB disk isn't in the list, because Windows says that it is
// built in.
func Disks() (list []Disk) {
	letters, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	for n := 2; n < 26; n++ { // without A: and B:, which are for floppy disks, and make a noise
		if letters&(1<<n) == 0 {
			continue
		}
		place := string(rune('A'+n)) + `:\`
		root, err := windows.UTF16PtrFromString(place)
		if err != nil || windows.GetDriveType(root) != windows.DRIVE_REMOVABLE {
			continue
		}
		var name [windows.MAX_PATH + 1]uint16
		if windows.GetVolumeInformation(root, &name[0], uint32(len(name)), nil, nil, nil, nil, 0) != nil {
			continue // there is no card in the reader. Go turns the windows off that Windows would show about that
		}
		list = append(list, Disk{place, windows.UTF16ToString(name[:])})
	}
	return list
}

// AsksAboutDisks says whether this system can tell about new disks.
const AsksAboutDisks = true
