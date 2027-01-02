package guard

import (
	"bytes"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// SSHKey is a private key of SSH. Oopsdex reads only what the file says about the key, like its kind and whether a
// password protects it. It keeps nothing of the key itself, and never shows it.
type SSHKey struct {
	File     string
	Kind     string    // "Ed25519", "ECDSA", "RSA" or "DSA". "" if the password hides it too, or if Oopsdex doesn't know it
	Format   string    // one of the formats below
	Password bool      // false: whoever copies the file can use the key
	Hardware bool      // it only works together with its security key, like a YubiKey
	Changed  time.Time // when somebody wrote the file last. That is mostly when the key was made
}

// The formats of a private key.
const (
	FormatOpenSSH = "OpenSSH" // what ssh-keygen writes since 2018
	FormatPEM     = "PEM"     // the old one of OpenSSL, with the kind in its first line
	FormatPKCS8   = "PKCS #8" // the general one of OpenSSL, also for keys of websites
	FormatPuTTY   = "PuTTY"   // a .ppk file of PuTTY
)

// KnownHosts are the servers in ~/.ssh/known_hosts. This computer connected to each of them with SSH once.
type KnownHosts struct {
	Names  []string // sorted, each once. A name can be a pattern like *.example.com, or [host]:port
	Hashed int      // servers whose names are hashed, so that nobody can read them
}

// Most is how big a file may be. A key is smaller than 20 KB, also an RSA key with 16384 bits.
const (
	mostKeyFile    = 64 << 10
	mostKnownHosts = 4 << 20
)

// SSHKeys looks at the keys in the folder .ssh of home, and at its file known_hosts. It reads, changes nothing and
// sends nothing. A file that isn't a key is left out. unread are the files that it couldn't read.
func SSHKeys(home string) (keys []SSHKey, hosts KnownHosts, unread []string) {
	folder := filepath.Join(home, ".ssh")
	entries, err := os.ReadDir(folder)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			unread = append(unread, folder)
		}
		return nil, hosts, unread
	}
	for _, e := range entries {
		file := filepath.Join(folder, e.Name())
		info, err := os.Stat(file) // a link to a key counts too
		if err != nil || !normalFile(info) {
			continue // like a folder, or a socket of ssh-agent
		}
		if e.Name() == "known_hosts" {
			data, err := readKeyFile(file, mostKnownHosts)
			if err != nil {
				unread = append(unread, file)
				continue
			}
			hosts = knownHosts(data)
			continue
		}
		if info.Size() > mostKeyFile || strings.HasSuffix(e.Name(), ".pub") {
			continue
		}
		data, err := readKeyFile(file, mostKeyFile)
		if err != nil {
			unread = append(unread, file)
			continue
		}
		if key, ok := readSSHKey(data); ok {
			key.File, key.Changed = file, info.ModTime()
			keys = append(keys, key)
		}
	}
	return keys, hosts, unread
}

// readKeyFile reads a file up to most bytes. A bigger one isn't read at all.
func readKeyFile(file string, most int64) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, most+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > most {
		return nil, errTooBig
	}
	return data, nil
}

var errTooBig = errors.New("the file is too big")

// readSSHKey finds out what a file says about its key. ok is false if it isn't a private key of a known format.
func readSSHKey(data []byte) (key SSHKey, ok bool) {
	data = bytes.TrimPrefix(data, []byte("\ufeff")) // Notepad can write this in front
	data = bytes.TrimLeft(data, " \t\r\n")
	if bytes.HasPrefix(data, []byte("PuTTY-User-Key-File-")) {
		return readPuTTY(data)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return SSHKey{}, false
	}
	switch block.Type {
	case "OPENSSH PRIVATE KEY":
		return readOpenSSH(block.Bytes)
	case "RSA PRIVATE KEY", "DSA PRIVATE KEY", "EC PRIVATE KEY":
		kind := strings.TrimSuffix(block.Type, " PRIVATE KEY")
		if kind == "EC" {
			kind = "ECDSA"
		}
		// Its first lines say "Proc-Type: 4,ENCRYPTED" if a password protects it.
		return SSHKey{Kind: kind, Format: FormatPEM, Password: strings.Contains(block.Headers["Proc-Type"], "ENCRYPTED")}, true
	case "PRIVATE KEY":
		return SSHKey{Kind: pkcs8Kind(block.Bytes), Format: FormatPKCS8}, true
	case "ENCRYPTED PRIVATE KEY": // the password hides the kind too
		return SSHKey{Format: FormatPKCS8, Password: true}, true
	}
	return SSHKey{}, false
}

// readOpenSSH reads the start of a key in the format of OpenSSH: the name of the cipher is "none" without a password.
// The public key comes before the private part, which stays unread.
func readOpenSSH(data []byte) (SSHKey, bool) {
	rest, ok := bytes.CutPrefix(data, []byte("openssh-key-v1\x00"))
	if !ok {
		return SSHKey{}, false
	}
	cipher, rest, ok := sshString(rest)
	if !ok {
		return SSHKey{}, false
	}
	key := SSHKey{Format: FormatOpenSSH, Password: string(cipher) != "none"}
	_, rest, ok = sshString(rest) // the name of the KDF
	if !ok {
		return SSHKey{}, false
	}
	if _, rest, ok = sshString(rest); !ok || len(rest) < 4 { // what the KDF needs, and then the number of keys
		return SSHKey{}, false
	}
	if public, _, ok := sshString(rest[4:]); ok { // there is always one
		if name, _, ok := sshString(public); ok {
			key.Kind, key.Hardware = sshKind(string(name))
		}
	}
	return key, true
}

// sshString reads a string of SSH: its length in 4 bytes, and then the string.
func sshString(data []byte) (s, rest []byte, ok bool) {
	if len(data) < 4 {
		return nil, nil, false
	}
	n := binary.BigEndian.Uint32(data)
	if uint64(n) > uint64(len(data)-4) {
		return nil, nil, false
	}
	return data[4 : 4+n], data[4+n:], true
}

// sshKind gives the kind of a key by the name that SSH has for it.
func sshKind(name string) (kind string, hardware bool) {
	switch {
	case name == "ssh-ed25519":
		return "Ed25519", false
	case name == "sk-ssh-ed25519@openssh.com":
		return "Ed25519", true
	case name == "ssh-rsa":
		return "RSA", false
	case name == "ssh-dss":
		return "DSA", false
	case strings.HasPrefix(name, "ecdsa-sha2-"):
		return "ECDSA", false
	case strings.HasPrefix(name, "sk-ecdsa-sha2-"):
		return "ECDSA", true
	}
	return "", false
}

// readPuTTY reads the first two lines of a file of PuTTY, like "PuTTY-User-Key-File-3: ssh-ed25519" and
// "Encryption: none".
func readPuTTY(data []byte) (SSHKey, bool) {
	lines := strings.SplitN(string(data[:min(len(data), 1024)]), "\n", 3)
	if len(lines) < 2 {
		return SSHKey{}, false
	}
	_, name, ok := strings.Cut(strings.TrimSpace(lines[0]), ": ")
	encryption, found := strings.CutPrefix(strings.TrimSpace(lines[1]), "Encryption: ")
	if !ok || !found {
		return SSHKey{}, false
	}
	kind, hardware := sshKind(name)
	return SSHKey{Kind: kind, Format: FormatPuTTY, Password: encryption != "none", Hardware: hardware}, true
}

// The kinds of keys in PKCS #8, by the number of their algorithm.
var (
	oidRSA     = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
	oidECDSA   = asn1.ObjectIdentifier{1, 2, 840, 10045, 2, 1}
	oidEd25519 = asn1.ObjectIdentifier{1, 3, 101, 112}
	oidDSA     = asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1}
)

// pkcs8Kind reads only the name of the algorithm at the start of a key in PKCS #8, and not the key.
func pkcs8Kind(der []byte) string {
	var start struct {
		Version   int
		Algorithm pkix.AlgorithmIdentifier
		Rest      asn1.RawValue `asn1:"optional"` // the key, which stays unread
	}
	if _, err := asn1.Unmarshal(der, &start); err != nil {
		return ""
	}
	switch a := start.Algorithm.Algorithm; {
	case a.Equal(oidRSA):
		return "RSA"
	case a.Equal(oidECDSA):
		return "ECDSA"
	case a.Equal(oidEd25519):
		return "Ed25519"
	case a.Equal(oidDSA):
		return "DSA"
	}
	return ""
}

// knownHosts reads the names of the servers in a file known_hosts. A line can have several names, or a hash instead.
func knownHosts(data []byte) KnownHosts {
	var hosts KnownHosts
	seen := map[string]bool{}
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.HasPrefix(fields[0], "@") {
			if fields[0] == "@revoked" { // a key that nobody should take any more, and no server
				continue
			}
			fields = fields[1:] // @cert-authority: a key for all servers with these names
		}
		if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if strings.HasPrefix(fields[0], "|1|") {
			hosts.Hashed++
			continue
		}
		for name := range strings.SplitSeq(fields[0], ",") {
			if name != "" && !strings.HasPrefix(name, "!") && !seen[name] {
				seen[name] = true
				hosts.Names = append(hosts.Names, name)
			}
		}
	}
	slices.Sort(hosts.Names)
	return hosts
}
