package scan

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var powerStatus = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

// onBattery says whether this computer runs on its battery. If Windows doesn't say it, it doesn't.
func onBattery() bool {
	// SYSTEM_POWER_STATUS. The first byte is 0 on a battery, 1 with a cable, and 255 if nobody knows it.
	var status struct {
		cable, battery, percent, saver byte
		left, full                     uint32
	}
	ok, _, _ := powerStatus.Call(uintptr(unsafe.Pointer(&status)))
	return ok != 0 && status.cable == 0
}
