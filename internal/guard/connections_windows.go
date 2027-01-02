package guard

import (
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	getExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")
	getExtendedUDPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedUdpTable")
)

// Connections gives the open connections of the programs on this computer. unread has the programs
// whose path only an administrator sees, like some parts of Windows. Their connections are in the
// list.
func Connections() (list []Connection, unread []string) {
	for _, family := range []uint32{windows.AF_INET, windows.AF_INET6} {
		table, err := askTable(getExtendedTCPTable, family, tcpConnections)
		if err != nil {
			unread = append(unread, "the open connections: "+err.Error())
			continue
		}
		list = append(list, readTCPTable(table, family == windows.AF_INET6)...)
	}
	programs := newProgramList()
	for i, c := range list {
		one := programs.of(c.PID)
		list[i].Program, list[i].Name, list[i].Signed = one.Program, one.Name, one.Signed
	}
	// A program without a name ended in the meantime, and its connection with it.
	return slices.DeleteFunc(list, func(c Connection) bool { return c.Name == "" }), append(unread, programs.unread...)
}

// Listeners gives the programs on this computer that wait for a connection. unread is like for Connections.
func Listeners() (list []Listener, unread []string) {
	for _, family := range []uint32{windows.AF_INET, windows.AF_INET6} {
		table, err := askTable(getExtendedTCPTable, family, tcpListeners)
		if err != nil {
			unread = append(unread, "the programs that wait for a connection: "+err.Error())
			continue
		}
		list = append(list, readTCPWaiting(table, family == windows.AF_INET6)...)
	}
	return withPrograms(list, unread)
}

// UDPListeners gives the programs on this computer that wait for messages with UDP, like a DNS server or a game. It leaves
// out the ports that a program has only for a moment, like a browser. unread is like for Connections.
func UDPListeners() (list []Listener, unread []string) {
	for _, family := range []uint32{windows.AF_INET, windows.AF_INET6} {
		table, err := askTable(getExtendedUDPTable, family, udpPorts)
		if err != nil {
			unread = append(unread, "the programs that wait for UDP messages: "+err.Error())
			continue
		}
		list = append(list, readUDPWaiting(table, family == windows.AF_INET6)...)
	}
	return withPrograms(list, unread)
}

// withPrograms adds the program to each port. A program without a name ended in the meantime.
func withPrograms(list []Listener, unread []string) ([]Listener, []string) {
	programs := newProgramList()
	for i, l := range list {
		one := programs.of(l.PID)
		list[i].Program, list[i].Name = one.Program, one.Name
	}
	return slices.DeleteFunc(list, func(l Listener) bool { return l.Name == "" }), append(unread, programs.unread...)
}

// programList finds the program of a number, and asks Windows only once for each.
type programList struct {
	names  map[int]string
	about  map[int]Connection
	unread []string // the programs whose path only an administrator sees
}

func newProgramList() *programList { return &programList{about: map[int]Connection{}} }

func (l *programList) of(pid int) Connection {
	if one, ok := l.about[pid]; ok {
		return one
	}
	if l.names == nil {
		l.names = programNames()
	}
	one := Connection{Name: l.names[pid]}
	program, err := programPath(uint32(pid))
	const kernel = 4 // the number of Windows itself, which has no file
	switch {
	case err == nil:
		one.Program, one.Name = program, baseName(program)
		if placeOf(program) == placeUser {
			one.Signed = signedOnce(program, signed)
		}
	case err == windows.ERROR_ACCESS_DENIED && pid != kernel:
		if path := PathOf + one.Name; !slices.Contains(l.unread, path) {
			l.unread = append(l.unread, path)
		}
	}
	l.about[pid] = one
	return one
}

// What askTable can ask for.
const (
	tcpListeners   = 3 // TCP_TABLE_OWNER_PID_LISTENER
	tcpConnections = 4 // TCP_TABLE_OWNER_PID_CONNECTIONS
	udpPorts       = 2 // UDP_TABLE_OWNER_MODULE, because only it says whether the program asked for the port
)

// askTable asks Windows for what is open with IPv4 or IPv6, together with the programs. get is GetExtendedTcpTable or
// GetExtendedUdpTable.
func askTable(get *windows.LazyProc, family uint32, what uintptr) ([]byte, error) {
	size := uint32(16 << 10)
	var err error
	for range 10 { // a new connection can make the table larger between two calls
		table := make([]byte, size)
		code, _, _ := get.Call(uintptr(unsafe.Pointer(&table[0])), uintptr(unsafe.Pointer(&size)), 0, uintptr(family), what, 0)
		if code == 0 {
			return table, nil
		}
		if err = windows.Errno(code); err != windows.ERROR_INSUFFICIENT_BUFFER {
			break
		}
	}
	return nil, err
}

// programNames gives the name of each running program. For this, nobody has to be an administrator.
func programNames() map[int]string {
	names := map[int]string{}
	list, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return names
	}
	defer windows.CloseHandle(list)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err = windows.Process32First(list, &p); err == nil; err = windows.Process32Next(list, &p) {
		names[int(p.ProcessID)] = windows.UTF16ToString(p.ExeFile[:])
	}
	return names
}

func programPath(pid uint32) (string, error) {
	program, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(program)
	name := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(name))
	if err := windows.QueryFullProcessImageName(program, 0, &name[0], &size); err != nil {
		return "", err
	}
	return windows.UTF16ToString(name[:size]), nil
}
