package guard

import (
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Connection is an open TCP connection of a program on this computer to an address that isn't this
// computer itself.
type Connection struct {
	Program string         // its file, or "" if the system doesn't say it
	Name    string         // like "chrome.exe"
	PID     int            // the number of the running program
	Remote  netip.AddrPort // the other side
	Signed  Signed         // only looked up for a program in a folder of the user
}

// outside says whether an address is not this computer itself.
func outside(to netip.AddrPort) bool {
	return to.Port() != 0 && !to.Addr().IsLoopback() && !to.Addr().IsUnspecified()
}

// Judge says why somebody should look at a program with an open connection. What it sends isn't
// known, so only the place of its file counts.
func (c Connection) Judge() []Finding {
	f := Finding{Connection: &c}
	switch place := placeOf(c.Program); {
	case place == placeTemporary:
		f.Why = "It runs from a folder for temporary files, and has an open connection. Installed programs are somewhere else, but malware is often there."
		f.Do = "Is it an installer, an update, or something that you just built, like with `go run`? Then that is normal. If you don't know it, " + scanFirst
	case place == placeDownloads:
		f.Why = "It runs from your downloads, and has an open connection. Installed programs are somewhere else."
		f.Do = "Did you start it yourself, and do you know who made it? Then that is normal. If not, " + scanFirst
	case place == placeUser && c.Signed == Unsigned:
		f.Why = "It has an open connection. Nobody signed it, so its maker isn't confirmed, and every program can put files into its folder. Many tools for developers and your own programs are like this too."
		f.Do = "Did you install or build it yourself? Then that is normal. If not, " + scanFirst
	default:
		return nil
	}
	return []Finding{f}
}

const scanFirst = "scan the file with your antivirus program before you do anything else."

// ProgramFinding gives the finding for a program in an unusual place without looking for its
// connection, which can be closed already when somebody says that they know the program.
func ProgramFinding(file string) (Finding, bool) {
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || !filepath.IsAbs(file) || placeOf(file) == placeOther {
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
	info, err := os.Stat(program)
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
