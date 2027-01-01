package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// Disks gives the disks that the desktop opened for somebody. It reads only the list of Linux, and not the disks.
func Disks() []Disk {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return mounted(string(data), comesOut)
}

// comesOut looks up how a disk is connected. A large USB disk says that it is built in, so the way to it counts too.
func comesOut(device string) bool {
	folder, err := filepath.EvalSymlinks("/sys/dev/block/" + device) // like /sys/devices/…/usb1/…/block/sdb/sdb1
	if err != nil {
		return false
	}
	for _, of := range []string{folder, filepath.Dir(folder)} { // the part of a disk, and the disk
		if data, err := os.ReadFile(filepath.Join(of, "removable")); err == nil && strings.TrimSpace(string(data)) == "1" {
			return true
		}
	}
	return strings.Contains(folder, "/usb") || strings.Contains(folder, "/mmc_host/")
}

// AsksAboutDisks says whether this system can tell about new disks.
const AsksAboutDisks = true
