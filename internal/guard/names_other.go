//go:build !windows

package guard

import "net/netip"

// Names gives the names of addresses from the hosts file. It asks no server. why says what is missing.
func Names(addresses []netip.Addr) (names map[netip.Addr][]string, why string) {
	return namesFor(addresses, hostsNames()), "On this system, the names come only from the hosts file. Oopsdex asks no server for them."
}
