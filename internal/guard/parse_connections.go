package guard

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// socket is an open connection in the list of Linux, or a program that waits for one.
type socket struct {
	inode  string         // the number that connects it with a program
	remote netip.AddrPort // the other side. For a program that waits, the address where it waits
}

// readProcNet reads /proc/net/tcp or /proc/net/tcp6. /proc/net/udp and /proc/net/udp6 have the same columns, and a
// UDP socket whose program chose the other side has the same state as an open TCP connection.
func readProcNet(data []byte) (sockets []socket) {
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		const established = "01"
		if len(f) < 10 || f[3] != established || f[9] == "0" { // 0: no program has accepted it yet
			continue
		}
		if remote, ok := procAddress(f[2]); ok && outside(remote) {
			sockets = append(sockets, socket{f[9], remote})
		}
	}
	return sockets
}

// readProcWaiting reads the same lists, and gives the programs that wait for a connection.
func readProcWaiting(data []byte) (sockets []socket) {
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		const waits = "0A"
		if len(f) < 10 || f[3] != waits {
			continue
		}
		if at, ok := procAddress(f[1]); ok && at.Port() != 0 {
			sockets = append(sockets, socket{f[9], at})
		}
	}
	return sockets
}

// procAddress reads an address like 0100007F:1F90. Linux writes each four bytes as one number, so
// their order depends on the processor.
func procAddress(text string) (netip.AddrPort, bool) {
	address, port, _ := strings.Cut(text, ":")
	b, err := hex.DecodeString(address)
	if err != nil || len(b) != 4 && len(b) != 16 {
		return netip.AddrPort{}, false
	}
	for four := range slices.Chunk(b, 4) {
		binary.NativeEndian.PutUint32(four, binary.BigEndian.Uint32(four))
	}
	number, err := strconv.ParseUint(port, 16, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	addr, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(addr.Unmap(), uint16(number)), true
}

// readBroadcasts reads /proc/net/fib_trie, where Linux lists the addresses of its networks, and gives the broadcast
// addresses, like 192.168.1.255 for 192.168.1.0/24. Each address is on a line with |--, and the lines right after it
// say what it is.
func readBroadcasts(data []byte) (list []netip.Addr) {
	var address netip.Addr
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		switch {
		case len(f) == 2 && f[0] == "|--":
			address, _ = netip.ParseAddr(f[1])
		case len(f) >= 3 && f[0] == "/32" && f[2] == "BROADCAST" && address.IsValid() && !slices.Contains(list, address):
			list = append(list, address)
		}
	}
	return list
}

// inAppImage says whether a program is in an AppImage that is running: Linux shows the content of
// this one file as a folder like /tmp/.mount_EditorAbCdEf. A normal folder with such a name doesn't
// count. mounts is /proc/self/mounts.
func inAppImage(program string, mounts []byte) bool {
	if !strings.HasPrefix(program, "/tmp/.mount_") {
		return false
	}
	for line := range strings.Lines(string(mounts)) {
		f := strings.Fields(line)
		if len(f) > 2 && strings.HasPrefix(f[2], "fuse") && strings.HasPrefix(f[1], "/tmp/.mount_") && strings.HasPrefix(program, f[1]+"/") {
			return true
		}
	}
	return false
}

// readLsof reads what "lsof -F pcn" prints: a line with p and the number of a program, one with c and
// its name, and then one with n for each connection.
func readLsof(data []byte) (list []Connection) {
	var c Connection
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		switch text := line[1:]; line[0] {
		case 'p':
			c = Connection{}
			c.PID, _ = strconv.Atoi(text)
		case 'c':
			c.Name = text
		case 'n':
			_, to, _ := strings.Cut(text, "->")
			remote, err := netip.ParseAddrPort(to)
			if err != nil {
				continue
			}
			c.Remote = netip.AddrPortFrom(remote.Addr().Unmap(), remote.Port())
			if outside(c.Remote) {
				list = append(list, c)
			}
		}
	}
	return list
}

// readLsofWaiting reads the same for programs that wait for a connection. Their lines are like "n*:3000",
// "n127.0.0.1:5432" or "n[::1]:5432". For "*", lsof doesn't say here whether it is IPv4 or IPv6.
func readLsofWaiting(data []byte) (list []Listener) {
	var l Listener
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		switch text := line[1:]; line[0] {
		case 'p':
			l = Listener{}
			l.PID, _ = strconv.Atoi(text)
		case 'c':
			l.Name = text
		case 'n':
			if port, ok := strings.CutPrefix(text, "*:"); ok {
				text = "0.0.0.0:" + port
			}
			at, err := netip.ParseAddrPort(text)
			if err != nil || at.Port() == 0 {
				continue
			}
			l.At = netip.AddrPortFrom(at.Addr().Unmap(), at.Port())
			list = append(list, l)
		}
	}
	return list
}

// readLsofPrograms reads what "lsof -d txt -F pfn" prints: the files with the code of each program.
// The first one is the program itself, the others are its libraries.
func readLsofPrograms(data []byte) map[int]string {
	programs := map[int]string{}
	pid := 0
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n/") && programs[pid] == "":
			programs[pid] = line[1:]
		}
	}
	return programs
}

// tcpRow is one line in the table of Windows. state is one of the two below, or another one.
type tcpRow struct {
	state      uint32
	at, remote netip.AddrPort // the two sides: this computer, and the other one
	pid        int
}

const (
	windowsWaits       = 2
	windowsEstablished = 5
)

// readTCPRows reads the table that Windows gives for the TCP connections of all programs: the number of rows, and then
// the rows. ipv6 says which of the two kinds of rows it has.
func readTCPRows(table []byte, ipv6 bool) (rows []tcpRow) {
	// Where the parts of a row are. Each of them has four bytes, except an IPv6 address.
	size, long, state, at, atPort, remote, remotePort, pid := 24, 4, 0, 4, 8, 12, 16, 20
	if ipv6 {
		size, long, state, at, atPort, remote, remotePort, pid = 56, 16, 48, 0, 20, 24, 44, 52
	}
	if len(table) < 4 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(table))
	for row := range slices.Chunk(table[4:], size) {
		if count--; count < 0 || len(row) < size {
			break
		}
		side := func(address, port int) netip.AddrPort {
			addr, _ := netip.AddrFromSlice(bytes.Clone(row[address : address+long]))
			return netip.AddrPortFrom(addr.Unmap(), binary.BigEndian.Uint16(row[port:]))
		}
		rows = append(rows, tcpRow{binary.LittleEndian.Uint32(row[state:]), side(at, atPort), side(remote, remotePort), int(binary.LittleEndian.Uint32(row[pid:]))})
	}
	return rows
}

// readTCPTable gives the open connections in such a table.
func readTCPTable(table []byte, ipv6 bool) (list []Connection) {
	for _, r := range readTCPRows(table, ipv6) {
		if r.state == windowsEstablished && outside(r.remote) {
			list = append(list, Connection{PID: r.pid, Remote: r.remote})
		}
	}
	return list
}

// readTCPWaiting gives the programs in such a table that wait for a connection.
func readTCPWaiting(table []byte, ipv6 bool) (list []Listener) {
	for _, r := range readTCPRows(table, ipv6) {
		if r.state == windowsWaits && r.at.Port() != 0 {
			list = append(list, Listener{PID: r.pid, At: r.at})
		}
	}
	return list
}

// readUDPWaiting reads the table that Windows gives for the UDP ports of all programs, with UDP_TABLE_OWNER_MODULE: the
// number of rows, and then the rows. ipv6 says which of the two kinds of rows it has. It keeps only the ports that a
// program asked for. For the others, Windows took any free port, because the program only asks something, like a browser.
func readUDPWaiting(table []byte, ipv6 bool) (list []Listener) {
	// Where the parts of a row are. The rows start at 8, because they have numbers with eight bytes.
	size, long, port, pid, flags := 160, 4, 4, 8, 24
	if ipv6 {
		size, long, port, pid, flags = 176, 16, 20, 24, 40
	}
	if len(table) < 8 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(table))
	for row := range slices.Chunk(table[8:], size) {
		if count--; count < 0 || len(row) < size {
			break
		}
		const asked = 1 // SpecificPortBind: the program asked for this port
		addr, _ := netip.AddrFromSlice(bytes.Clone(row[:long]))
		at := netip.AddrPortFrom(addr.Unmap(), binary.BigEndian.Uint16(row[port:]))
		if binary.LittleEndian.Uint32(row[flags:])&asked != 0 && at.Port() != 0 {
			list = append(list, Listener{PID: int(binary.LittleEndian.Uint32(row[pid:])), At: at, UDP: true})
		}
	}
	return list
}
