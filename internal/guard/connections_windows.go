package guard

import (
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

// Connections gives the open connections of the programs on this computer. unread has the programs
// whose path only an administrator sees, like some parts of Windows. Their connections are in the
// list.
func Connections() (list []Connection, unread []string) {
	for _, family := range []uint32{windows.AF_INET, windows.AF_INET6} {
		table, err := tcpTable(family)
		if err != nil {
			unread = append(unread, "the open connections: "+err.Error())
			continue
		}
		list = append(list, readTCPTable(table, family == windows.AF_INET6)...)
	}
	if len(list) == 0 {
		return nil, unread
	}
	names := programNames()
	about := map[int]Connection{}
	for i, c := range list {
		one, ok := about[c.PID]
		if !ok {
			one.Name = names[c.PID]
			program, err := programPath(uint32(c.PID))
			const kernel = 4 // the number of Windows itself, which has no file
			switch {
			case err == nil:
				one.Program, one.Name = program, baseName(program)
				if placeOf(program) == placeUser {
					one.Signed = signedOnce(program, signed)
				}
			case err == windows.ERROR_ACCESS_DENIED && c.PID != kernel:
				if path := "the path of " + one.Name; !slices.Contains(unread, path) {
					unread = append(unread, path)
				}
			}
			about[c.PID] = one
		}
		list[i].Program, list[i].Name, list[i].Signed = one.Program, one.Name, one.Signed
	}
	// A program without a name ended in the meantime, and its connection with it.
	return slices.DeleteFunc(list, func(c Connection) bool { return c.Name == "" }), unread
}

// tcpTable asks Windows for the connections with IPv4 or IPv6, together with their programs.
func tcpTable(family uint32) ([]byte, error) {
	const connectionsWithPID = 4 // TCP_TABLE_OWNER_PID_CONNECTIONS
	size := uint32(16 << 10)
	var err error
	for range 10 { // a new connection can make the table larger between two calls
		table := make([]byte, size)
		code, _, _ := getExtendedTCPTable.Call(uintptr(unsafe.Pointer(&table[0])), uintptr(unsafe.Pointer(&size)), 0, uintptr(family), connectionsWithPID, 0)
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
