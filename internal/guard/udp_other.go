//go:build !windows

package guard

// UDPListeners knows only Windows yet. On the other systems, the programs that wait for UDP messages aren't in the list.
func UDPListeners() (list []Listener, unread []string) {
	return nil, nil
}
