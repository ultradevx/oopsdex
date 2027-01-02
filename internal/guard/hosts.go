package guard

import (
	"errors"
	"io/fs"
	"net/netip"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// Setting is a line in a setting of the computer that decides where the internet leads.
type Setting struct {
	Name string // the name that the line is about, like "www.example.com"
	File string
	Line int
	Text string // the line without its comment
}

// updateServers are names that Windows and Microsoft Defender get their updates from. The list is short
// on purpose, with exact names, so that somebody who only blocks telemetry gets no warning. Sources:
//
//	https://learn.microsoft.com/en-us/windows-server/administration/windows-server-update-services/deploy/2-configure-wsus
//	https://learn.microsoft.com/en-us/defender-endpoint/configure-network-connections-microsoft-defender-antivirus
var updateServers = []string{"windowsupdate.microsoft.com", "update.microsoft.com", "download.windowsupdate.com", "definitionupdates.microsoft.com"}

// ownNames are endings of names that only mean something in one's own network or computer.
var ownNames = []string{".local", ".localhost", ".test", ".internal", ".lan", ".home", ".home.arpa", ".invalid", ".docker"}

var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10") // of providers and VPNs

// judgeHosts looks for lines that block updates, or that send a public name to a public address.
func judgeHosts(file, text string) []Finding {
	var out []Finding
	for i, line := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line, _, _ = strings.Cut(line, "#")
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		address, err := netip.ParseAddr(fields[0])
		if err != nil {
			continue
		}
		address = address.Unmap()
		public := address.IsGlobalUnicast() && !address.IsPrivate() && !sharedAddresses.Contains(address)
		var update, other string
		for _, name := range fields[1:] {
			name = strings.ToLower(strings.TrimSuffix(name, "."))
			switch {
			case slices.Contains(updateServers, name):
				update = name
			case public && other == "" && isPublicName(name):
				other = name
			}
		}
		s := &Setting{File: file, Line: i + 1, Text: strings.Join(fields, " ")}
		switch {
		case update != "":
			s.Name = update
			out = append(out, Finding{Setting: s, Do: doHosts,
				Why: "This line changes where " + update + " leads, so Windows or Microsoft Defender may get no updates from it. Malware does this to stay."})
		case other != "":
			s.Name = other
			out = append(out, Finding{Setting: s, Do: doHosts,
				Why: "This line sends " + other + " to another computer on the internet than usual. Malware does this to show you a wrong page. It can also be your own line, like before a website moves to a new server."})
		}
	}
	return out
}

const doHosts = "Did you write this line, or a program that you know? Then it is fine. If not, open the file as an administrator, delete the line, and scan the computer with your antivirus program."

// isPublicName says whether a name can be one on the internet.
func isPublicName(name string) bool {
	if !strings.Contains(name, ".") || strings.ContainsFunc(name, notInAName) {
		return false
	}
	if _, err := netip.ParseAddr(name); err == nil {
		return false
	}
	return !slices.ContainsFunc(ownNames, func(end string) bool { return strings.HasSuffix(name, end) })
}

// notInAName says whether a sign has no place in the name of a computer.
func notInAName(r rune) bool {
	return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '.' || r == '_')
}

// Settings looks at the settings that decide where the internet leads: for now, the hosts file.
func Settings() (found []Finding, unread []string) {
	file, err := hostsFile()
	if err != nil {
		return nil, []string{"the hosts file"}
	}
	return hostsFindings(file)
}

// Hosts gives the hosts file of this computer, and its text. Without a file, the text is empty.
func Hosts() (file, text string, err error) {
	if file, err = hostsFile(); err != nil {
		return "", "", err
	}
	if text, err = readHosts(file); errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return file, text, err
}

func hostsFindings(file string) (found []Finding, unread []string) {
	text, err := readHosts(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, []string{file}
	}
	return judgeHosts(file, text), nil
}

// readHosts reads one hosts file. The registry of Windows can say that it is on another computer. Then
// it isn't opened, because Windows would connect to that computer.
func readHosts(file string) (string, error) {
	if _, err := stat(file); errors.Is(err, errNetwork) {
		return "", err
	}
	data, err := project.ReadFile(file, 20<<20)
	return string(data), err
}
