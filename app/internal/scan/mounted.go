package scan

import (
	"path"
	"strings"
)

// mounted reads /proc/self/mountinfo. It isn't in disks_linux.go, so that its tests run on every system. A desktop opens
// a stick below /media or /run/media. A folder of another computer has no device, so it isn't in the list.
// comesOut says whether somebody can take a device like 8:17 out: a desktop also opens built-in disks there.
func mounted(list string, comesOut func(device string) bool) (out []Disk) {
	signs := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for line := range strings.Lines(list) {
		// 36 35 8:17 / /media/sara/STICK rw,nosuid shared:1 - vfat /dev/sdb1 rw
		before, after, ok := strings.Cut(line, " - ")
		fields, source := strings.Fields(before), strings.Fields(after)
		if !ok || len(fields) < 5 || len(source) < 2 || fields[3] != "/" {
			continue
		}
		place := signs.Replace(fields[4])
		if (strings.HasPrefix(place, "/media/") || strings.HasPrefix(place, "/run/media/")) && strings.HasPrefix(source[1], "/dev/") && !strings.HasPrefix(source[1], "/dev/loop") && comesOut(fields[2]) {
			out = append(out, Disk{place, path.Base(place)})
		}
	}
	return out
}
