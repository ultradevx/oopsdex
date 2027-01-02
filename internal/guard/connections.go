package guard

import (
	"net/netip"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Connection is an open TCP connection of a program on this computer to an address that isn't this
// computer itself. On Linux, it can also be UDP, if the program chose the other side.
type Connection struct {
	Program string         // its file, or "" if the system doesn't say it
	Name    string         // like "chrome.exe"
	PID     int            // the number of the running program
	Remote  netip.AddrPort // the other side
	Signed  Signed         // only looked up for a program in a folder of the user
	UDP     bool           // UDP has no real connection: the program chose the other side with connect
}

// Behind is how an entry in the unread list of Connections begins if the system doesn't say which
// program has a connection. The address comes after it. Only Linux gives such ones.
const Behind = "the program that talks to "

// PathOf is how an entry in the unread list begins if only an administrator sees the folder of a program. Its name comes
// after it. Only Windows gives such ones.
const PathOf = "the path of "

// outside says whether an address is not this computer itself.
func outside(to netip.AddrPort) bool {
	return to.Port() != 0 && !to.Addr().IsLoopback() && !to.Addr().IsUnspecified()
}

// usualUDP says whether UDP to an address is what nearly every computer does in its own network: it looks for printers
// and other devices, gets an address, or asks for the time. Multicast and broadcast go to the whole network. broadcasts
// are the broadcast addresses of the networks of this computer, like 192.168.1.255.
func usualUDP(to netip.AddrPort, broadcasts []netip.Addr) bool {
	switch to.Port() {
	case 5353, 1900, 5355, // devices: mDNS, SSDP and LLMNR
		67, 68, 546, 547, // an address: DHCP and DHCPv6
		123: // the time: NTP
		return true
	}
	all := netip.AddrFrom4([4]byte{255, 255, 255, 255})
	return to.Addr().IsMulticast() || to.Addr() == all || slices.Contains(broadcasts, to.Addr())
}

// Judge says why somebody should look at a program with an open connection. What it sends isn't
// known, so only the place of its file counts.
func (c Connection) Judge() []Finding {
	f := Finding{Connection: &c}
	switch place := placeOf(c.Program); {
	case place == placeTemporary:
		f.Why = "It runs from a folder for temporary files, and had an open connection. Installed programs are normally not in this folder, but malware often is."
		f.Do = "Is it something that you just built, like with `go run`, or an installer from the website of its maker? Then it is probably normal. " + scanFirst
	case place == placeDownloads:
		f.Why = "It runs from your downloads, and had an open connection. Installed programs are normally not in this folder."
		f.Do = doUnknown
	case place == placeUser && c.Signed == Unsigned:
		f.Why = "It had an open connection. Nobody signed it, so its maker isn't confirmed, and every program can put files into its folder. Many tools for developers and your own programs are like this too."
		f.Do = "Did you build it yourself, or get it from the website of its maker? Then it is probably normal. " + scanFirst
	default:
		return nil
	}
	return []Finding{f}
}

const scanFirst = "If you aren't sure, scan the file with your antivirus program first."

// ProgramFinding gives the finding for a program in an unusual place without looking for its
// connection, which can be closed already when somebody says that they know the program.
func ProgramFinding(file string) (Finding, bool) {
	if !filepath.IsAbs(file) || !OnThisComputer(file) || placeOf(file) == placeOther {
		return Finding{}, false
	}
	return Finding{Connection: &Connection{Program: file, Name: baseName(file)}}, true
}

// goRun is the folder of "go run" and "go test". It has another number each time.
var goRun = regexp.MustCompile(`([\\/]go-build)\d+([\\/])`)

// id is the same for each start of the same program.
func (c Connection) id() string {
	program := goRun.ReplaceAllString(c.Program, "$1$2")
	if strings.Contains(program, `\`) { // Windows doesn't care about capital letters
		program = strings.ToLower(program)
	}
	return program
}

// signatures remembers what the system said about a file. To ask takes long, and guard --watch would
// ask for the same files again and again.
var signatures = struct {
	sync.Mutex
	of map[fileVersion]Signed
}{of: map[fileVersion]Signed{}}

type fileVersion struct {
	name string
	size int64
	time time.Time
}

// signedOnce asks for the signature of a file, but not again until the file changes.
func signedOnce(program string, ask func(string) Signed) Signed {
	info, err := stat(program)
	if err != nil {
		return Unknown
	}
	file := fileVersion{program, info.Size(), info.ModTime()}
	signatures.Lock()
	defer signatures.Unlock()
	signed, ok := signatures.of[file]
	if !ok {
		if signed = ask(program); signed != Unknown {
			signatures.of[file] = signed
		}
	}
	return signed
}
