package scan

// Disks is missing for macOS: each .dmg that somebody opens looks like a new disk there.
func Disks() []Disk { return nil }

// AsksAboutDisks says whether this system can tell about new disks.
const AsksAboutDisks = false
