package guard

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Connections gives the open connections of the programs on this computer, with TCP and UDP. unread has the ones
// whose program can't be found, mostly because it belongs to another user.
func Connections() (list []Connection, unread []string) {
	tcp, unread := procSockets(readProcNet, "/proc/net/tcp", "/proc/net/tcp6")
	udp, missing := procSockets(readProcNet, "/proc/net/udp", "/proc/net/udp6")
	if len(udp) > 0 {
		trie, _ := os.ReadFile("/proc/net/fib_trie")
		broadcasts := readBroadcasts(trie)
		udp = slices.DeleteFunc(udp, func(s socket) bool { return usualUDP(s.remote, broadcasts) })
	}
	sockets := append(tcp, udp...)
	programs := programsOf(sockets)
	for i, s := range sockets {
		c, ok := programs[s.inode]
		c.Remote, c.UDP = s.remote, i >= len(tcp)
		if !ok {
			program := Behind + c.Remote.String()
			if c.UDP {
				program += " (UDP)"
			}
			if !slices.Contains(unread, program) {
				unread = append(unread, program)
			}
			continue
		}
		list = append(list, c)
	}
	return list, append(unread, missing...)
}

// Listeners gives the programs on this computer that wait for a connection. If a program belongs to another user, only
// its port is known.
func Listeners() (list []Listener, unread []string) {
	sockets, unread := procSockets(readProcWaiting, "/proc/net/tcp", "/proc/net/tcp6")
	programs := programsOf(sockets)
	for _, s := range sockets {
		c := programs[s.inode]
		list = append(list, Listener{Program: c.Program, Name: c.Name, PID: c.PID, At: s.remote})
	}
	return list, unread
}

// procSockets reads the lists of Linux. The second one is for IPv6.
func procSockets(read func([]byte) []socket, files ...string) (sockets []socket, unread []string) {
	for i, file := range files {
		data, err := os.ReadFile(file)
		if err != nil && !(os.IsNotExist(err) && i == 1) { // some computers have no IPv6
			unread = append(unread, file)
		}
		sockets = append(sockets, read(data)...)
	}
	return sockets, unread
}

// programsOf gives the program of each socket, without the other side of its connection.
func programsOf(sockets []socket) map[string]Connection {
	programs := map[string]Connection{}
	if len(sockets) == 0 {
		return programs
	}
	mounts, _ := os.ReadFile("/proc/self/mounts")
	about := map[int]Connection{}
	for inode, pid := range socketOwners(sockets) {
		c, ok := about[pid]
		if !ok {
			c = Connection{PID: pid, Program: programFile(pid, mounts)}
			if c.Name = baseName(c.Program); c.Program == "" {
				name, _ := os.ReadFile(procFile(pid, "comm"))
				c.Name = strings.TrimSpace(string(name))
			}
			about[pid] = c
		}
		programs[inode] = c
	}
	return programs
}

func procFile(pid int, name string) string { return filepath.Join("/proc", strconv.Itoa(pid), name) }

// socketOwners finds the program of each socket in the lists of open files, which Linux only shows
// for the programs of the same user. If several have the same one, the oldest number counts: the
// others are copies that it started.
func socketOwners(sockets []socket) map[string]int {
	missing := map[string]bool{}
	for _, s := range sockets {
		missing[s.inode] = true
	}
	var pids []int
	folders, _ := os.ReadDir("/proc")
	for _, f := range folders {
		if pid, err := strconv.Atoi(f.Name()); err == nil {
			pids = append(pids, pid)
		}
	}
	slices.Sort(pids)
	owners := map[string]int{}
	for _, pid := range pids {
		if len(missing) == 0 {
			break
		}
		files, _ := os.ReadDir(procFile(pid, "fd"))
		for _, f := range files {
			target, _ := os.Readlink(filepath.Join(procFile(pid, "fd"), f.Name()))
			inode, ok := strings.CutPrefix(target, "socket:[")
			if inode = strings.TrimSuffix(inode, "]"); ok && missing[inode] {
				owners[inode] = pid
				delete(missing, inode)
			}
		}
	}
	return owners
}

// programFile finds the file of a running program. For an AppImage, it is the file that somebody
// downloaded, and not the folder in /tmp with another name at each start.
func programFile(pid int, mounts []byte) string {
	program, _ := os.Readlink(procFile(pid, "exe"))
	program = strings.TrimSuffix(program, " (deleted)")
	if inAppImage(program, mounts) {
		settings, _ := os.ReadFile(procFile(pid, "environ"))
		for s := range bytes.SplitSeq(settings, []byte{0}) {
			if file, ok := strings.CutPrefix(string(s), "APPIMAGE="); ok && filepath.IsAbs(file) {
				if _, err := os.Stat(file); err == nil {
					return file
				}
			}
		}
	}
	return program
}
