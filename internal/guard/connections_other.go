//go:build !linux && !darwin && !windows

package guard

// Connections knows only Linux, macOS and Windows.
func Connections() (list []Connection, unread []string) {
	return nil, []string{"the open connections of this system"}
}

// Listeners knows only Linux, macOS and Windows.
func Listeners() (list []Listener, unread []string) {
	return nil, []string{"the programs that wait for a connection on this system"}
}
