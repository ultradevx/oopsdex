package scan

import "os"

// Disks gives the disks that the desktop opened for somebody. It reads only the list of Linux, and not the disks.
func Disks() []Disk {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return mounted(string(data))
}

// AsksAboutDisks says whether this system can tell about new disks.
const AsksAboutDisks = true
