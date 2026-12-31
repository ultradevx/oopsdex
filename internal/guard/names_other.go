//go:build !windows

package guard

import (
	"net/netip"

	"github.com/ultradevx/oopsdex/internal/project"
)

// Names gives the names of addresses from the hosts file. It asks no server. why says what is missing.
func Names(addresses []netip.Addr) (names map[netip.Addr][]string, why string) {
	var records []nameRecord
	if hosts, err := project.ReadFile("/etc/hosts", 1<<20); err == nil {
		records = parseHosts(string(hosts))
	}
	return namesFor(addresses, records), "On this system, the names come only from the hosts file. Oopsdex asks no server for them."
}
