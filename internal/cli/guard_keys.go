package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// jsonKey is a key in the --json of guard --keys. Other tools depend on it: add fields freely, but don't rename or
// remove any. Nothing of the key itself is in it.
type jsonKey struct {
	File        string `json:"file"`
	Kind        string `json:"kind"`   // "" if the password hides it
	Format      string `json:"format"` // "OpenSSH", "PEM", "PKCS #8" or "PuTTY"
	Password    bool   `json:"password"`
	SecurityKey bool   `json:"security_key"`           // it only works together with a device like a YubiKey
	Changed     string `json:"changed"`                // the day when somebody wrote the file last, like 2021-03-04
	AddPassword string `json:"add_password,omitempty"` // the command, if the key has no password and ssh-keygen can add one
}

type jsonKeys struct {
	Keys       []jsonKey `json:"keys"`
	KnownHosts []string  `json:"known_hosts"`
	Hashed     int       `json:"known_hosts_hashed"` // servers whose names nobody can read
	Unread     []string  `json:"unread"`
}

// mostServers is how many names of servers the terminal shows.
const mostServers = 8

// printKeys shows the SSH keys in ~/.ssh: which have no password, how old they are, of which kind, and the servers
// that this computer knows. It shows nothing of a key itself, and changes nothing.
func printKeys(w io.Writer, asJSON bool, c *Computer) error {
	keys, hosts, unread := guard.SSHKeys(c.Home)
	if asJSON {
		return printKeysJSON(w, keys, hosts, unread)
	}
	folder := filepath.Join(c.Home, ".ssh")
	var open, locked, hardware []guard.SSHKey
	for _, k := range keys {
		switch {
		case k.Password:
			locked = append(locked, k)
		case k.Hardware:
			hardware = append(hardware, k)
		default:
			open = append(open, k)
		}
	}
	there := count(len(keys), "SSH key", "SSH keys") + " in " + printable(folder)
	switch {
	case len(keys) == 0:
		dashboard.Title(w, dashboard.Calm, "Oopsdex found no private SSH key in "+printable(folder)+".")
	case len(open) > 0:
		dashboard.Title(w, dashboard.Careful, there+": "+noPassword(len(open), len(keys))+".")
	case len(hardware) == 0 && len(keys) == 1:
		dashboard.Title(w, dashboard.Calm, there+", and it has a password.")
	case len(hardware) == 0:
		dashboard.Title(w, dashboard.Calm, there+", and each one has a password.")
	case len(keys) == 1:
		dashboard.Title(w, dashboard.Calm, there+", and it only works with its security key.")
	default:
		dashboard.Title(w, dashboard.Calm, there+". Each one has a password, or only works with its security key.")
	}
	for _, k := range open {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Careful, printable(filepath.Base(k.File))+" has no password")
		dashboard.Note(w, aboutKey(k))
		fmt.Fprintln(w)
		dashboard.Part(w, "Why", "Whoever copies this file can log in with it on each server that takes the key, also a program that steals files. A password protects it: SSH asks for it when you use the key, or once after each start with ssh-agent.")
		if k.Format == guard.FormatPuTTY {
			dashboard.Part(w, "Do", "Open it in PuTTYgen, write a password in Key passphrase, and save the private key again.")
		} else {
			dashboard.Part(w, "Do", "Add a password:")
			dashboard.Command(w, addPassword(k))
		}
	}
	for _, k := range hardware {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Calm, printable(filepath.Base(k.File))+" has no password, but it only works with its security key")
		dashboard.Note(w, aboutKey(k))
	}
	for _, k := range locked {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Calm, printable(filepath.Base(k.File))+" has a password")
		dashboard.Note(w, aboutKey(k))
	}
	if len(open) > 0 {
		fmt.Fprintln(w)
		dashboard.Dim(w, "A key that a program uses by itself, like for a backup or a deployment, often has no password on purpose. Then only that program should be able to read the file.")
	}
	if len(hosts.Names) > 0 || hosts.Hashed > 0 {
		fmt.Fprintln(w)
		dashboard.Dim(w, "This computer connected to these servers with SSH. The keys may open some of them: "+servers(hosts)+".")
	}
	printUnread(w, unread)
	return nil
}

// noPassword says how many keys have no password.
func noPassword(open, all int) string {
	switch {
	case all == 1:
		return "it has no password"
	case open == all:
		return "none of them has a password"
	case open == 1:
		return "1 has no password"
	}
	return fmt.Sprintf("%d have no password", open)
}

// aboutKey is what Oopsdex knows about a key, like "Ed25519, OpenSSH, from March 2021".
func aboutKey(k guard.SSHKey) string {
	parts := []string{}
	if k.Kind != "" {
		parts = append(parts, k.Kind)
	}
	parts = append(parts, k.Format)
	if !k.Changed.IsZero() {
		parts = append(parts, "from "+k.Changed.Format("January 2006"))
	}
	text := strings.Join(parts, ", ")
	if k.Kind == "" && k.Password {
		text += ". The password hides its kind too"
	}
	return text
}

// addPassword is the command that adds a password to a key, or "" if ssh-keygen can't do it. It asks for the new
// password, and writes the key in the format of OpenSSH.
func addPassword(k guard.SSHKey) string {
	if k.Password || k.Format == guard.FormatPuTTY {
		return ""
	}
	return "ssh-keygen -p -f " + quoteArg(k.File, runtime.GOOS)
}

// servers lists the names of some servers, and says how many more there are.
func servers(hosts guard.KnownHosts) string {
	names := make([]string, 0, mostServers)
	for _, n := range hosts.Names[:min(len(hosts.Names), mostServers)] {
		names = append(names, printable(n))
	}
	text := strings.Join(names, ", ")
	if more := len(hosts.Names) - len(names); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	if hosts.Hashed > 0 {
		hashed := "1 server whose name is hashed"
		if hosts.Hashed > 1 {
			hashed = fmt.Sprintf("%d servers whose names are hashed", hosts.Hashed)
		}
		if text == "" {
			return hashed
		}
		text += ", and " + hashed
	}
	return text
}

func printKeysJSON(w io.Writer, keys []guard.SSHKey, hosts guard.KnownHosts, unread []string) error {
	out := jsonKeys{Keys: []jsonKey{}, KnownHosts: nonNil(hosts.Names), Hashed: hosts.Hashed, Unread: nonNil(unread)}
	for _, k := range keys {
		changed := ""
		if !k.Changed.IsZero() {
			changed = k.Changed.Format("2006-01-02")
		}
		out.Keys = append(out.Keys, jsonKey{File: k.File, Kind: k.Kind, Format: k.Format, Password: k.Password, SecurityKey: k.Hardware, Changed: changed, AddPassword: addPassword(k)})
	}
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(out)
}
