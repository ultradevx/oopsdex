//go:build !linux && !darwin && !windows

package guard

// Starts knows only Linux, macOS and Windows.
func Starts() (starts []Start, unread []string) { return nil, []string{"the programs of this system"} }
