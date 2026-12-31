package guard

import (
	"encoding/json"
	"net/netip"
	"slices"
	"strings"
)

// nameRecord is one answer that the computer still knows: a name that somebody asked for, and an
// address that it led to.
type nameRecord struct {
	Name    string
	Address netip.Addr
}

// namesFor gives the names that belong to the addresses in the list, in the order of the alphabet. Names
// of other addresses are left out, because they say which websites somebody visited.
func namesFor(addresses []netip.Addr, records []nameRecord) map[netip.Addr][]string {
	wanted := map[netip.Addr]netip.Addr{} // without "::ffff:" → as asked
	for _, a := range addresses {
		wanted[a.Unmap()] = a
	}
	out := map[netip.Addr][]string{}
	for _, r := range records {
		address, ok := wanted[r.Address.Unmap()]
		name := strings.ToLower(strings.TrimSuffix(r.Name, "."))
		if !ok || !isHostName(name) || slices.Contains(out[address], name) {
			continue
		}
		out[address] = append(out[address], name)
	}
	for _, names := range out {
		slices.Sort(names)
	}
	return out
}

// isHostName says whether a text can be shown as a name. Anybody can put a name into the cache, so it
// must not have spaces or signs that control a terminal.
func isHostName(name string) bool {
	if name == "" || len(name) > 253 || name == "localhost" || strings.HasSuffix(name, ".arpa") {
		return false
	}
	return !strings.ContainsFunc(name, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '.' || r == '_')
	})
}

// hostsNames gives the names in the hosts file of this computer. If nobody can read it, or if it is on
// another computer, there are none.
func hostsNames() []nameRecord {
	file, err := hostsFile()
	if err != nil {
		return nil
	}
	text, err := readHosts(file)
	if err != nil {
		return nil
	}
	return parseHosts(text)
}

// parseHosts reads a hosts file: an address, then its names.
func parseHosts(text string) []nameRecord {
	var out []nameRecord
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		address, err := netip.ParseAddr(fields[0])
		if err != nil || address.IsUnspecified() || address.IsLoopback() {
			continue // like the lines that block a website
		}
		for _, name := range fields[1:] {
			out = append(out, nameRecord{name, address})
		}
	}
	return out
}

// parseDNSCache reads what Get-DnsClientCache of Windows knows, as JSON. Entry is the name that was
// asked for, also when the answer came from another name. Data is an address, or for a few kinds of
// records a name, which is left out.
func parseDNSCache(data []byte) ([]nameRecord, error) {
	type entry struct{ Entry, Data string }
	var list []entry
	text := strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff"))
	switch {
	case text == "":
		return nil, nil // an empty cache
	case strings.HasPrefix(text, "{"): // PowerShell gives a single one without a list
		text = "[" + text + "]"
	}
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		return nil, err
	}
	var out []nameRecord
	for _, e := range list {
		if address, err := netip.ParseAddr(e.Data); err == nil {
			out = append(out, nameRecord{e.Entry, address})
		}
	}
	return out, nil
}
