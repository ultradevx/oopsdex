package guard

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// sshPart is a string of SSH: its length in 4 bytes, and then the string.
func sshPart(s string) string {
	return string(binary.BigEndian.AppendUint32(nil, uint32(len(s)))) + s
}

// openSSHKey makes the start of a key in the format of OpenSSH, with a private part that is no key.
func openSSHKey(cipher, name string) []byte {
	body := "openssh-key-v1\x00" + sshPart(cipher) + sshPart("none") + sshPart("") + "\x00\x00\x00\x01" +
		sshPart(sshPart(name)+sshPart("the public key")) + sshPart("the private part")
	return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte(body)})
}

func pkcs8Of(t *testing.T, key any) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func TestReadSSHKey(t *testing.T) {
	_, edKey, _ := ed25519.GenerateKey(rand.Reader)
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	// Go can't write a key of DSA any more, so this one is only its start. The attributes at the end are allowed too.
	dsa, err := asn1.Marshal(struct {
		Version    int
		Algorithm  pkix.AlgorithmIdentifier
		Key        []byte
		Attributes asn1.RawValue
	}{0, pkix.AlgorithmIdentifier{Algorithm: oidDSA}, []byte("no key"), asn1.RawValue{Class: asn1.ClassContextSpecific, IsCompound: true, Bytes: []byte{}}})
	if err != nil {
		t.Fatal(err)
	}
	pemKey := func(kind string, headers map[string]string) []byte {
		return pem.EncodeToMemory(&pem.Block{Type: kind + " PRIVATE KEY", Headers: headers, Bytes: []byte("no key")})
	}
	encrypted := map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,0123456789ABCDEF0123456789ABCDEF"}
	for _, c := range []struct {
		name string
		data []byte
		want SSHKey
	}{
		{"Ed25519", openSSHKey("none", "ssh-ed25519"), SSHKey{Kind: "Ed25519", Format: FormatOpenSSH}},
		{"RSA with a password", openSSHKey("aes256-ctr", "ssh-rsa"), SSHKey{Kind: "RSA", Format: FormatOpenSSH, Password: true}},
		{"ECDSA", openSSHKey("none", "ecdsa-sha2-nistp384"), SSHKey{Kind: "ECDSA", Format: FormatOpenSSH}},
		{"DSA", openSSHKey("chacha20-poly1305@openssh.com", "ssh-dss"), SSHKey{Kind: "DSA", Format: FormatOpenSSH, Password: true}},
		{"security key", openSSHKey("none", "sk-ssh-ed25519@openssh.com"), SSHKey{Kind: "Ed25519", Format: FormatOpenSSH, Hardware: true}},
		{"ECDSA on a security key", openSSHKey("none", "sk-ecdsa-sha2-nistp256@openssh.com"), SSHKey{Kind: "ECDSA", Format: FormatOpenSSH, Hardware: true}},
		{"unknown kind", openSSHKey("none", "ssh-mldsa"), SSHKey{Format: FormatOpenSSH}},
		{"no public key", pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte("openssh-key-v1\x00" + sshPart("none") + sshPart("none") + sshPart("") + "\x00\x00\x00\x00")}), SSHKey{Format: FormatOpenSSH}},
		{"PEM RSA", pemKey("RSA", nil), SSHKey{Kind: "RSA", Format: FormatPEM}},
		{"PEM RSA with a password", pemKey("RSA", encrypted), SSHKey{Kind: "RSA", Format: FormatPEM, Password: true}},
		{"PEM EC with a password", pemKey("EC", encrypted), SSHKey{Kind: "ECDSA", Format: FormatPEM, Password: true}},
		{"PEM DSA", pemKey("DSA", nil), SSHKey{Kind: "DSA", Format: FormatPEM}},
		{"PKCS #8 Ed25519", pkcs8Of(t, edKey), SSHKey{Kind: "Ed25519", Format: FormatPKCS8}},
		{"PKCS #8 ECDSA", pkcs8Of(t, ecKey), SSHKey{Kind: "ECDSA", Format: FormatPKCS8}},
		{"PKCS #8 DSA", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: dsa}), SSHKey{Kind: "DSA", Format: FormatPKCS8}},
		{"PKCS #8 that isn't readable", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("no key")}), SSHKey{Format: FormatPKCS8}},
		{"PKCS #8 with a password", pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("no key")}), SSHKey{Format: FormatPKCS8, Password: true}},
		{"PuTTY", []byte("PuTTY-User-Key-File-3: ssh-ed25519\nEncryption: none\nComment: sara@laptop\n"), SSHKey{Kind: "Ed25519", Format: FormatPuTTY}},
		{"old PuTTY with a password, from Windows", []byte("PuTTY-User-Key-File-2: ssh-rsa\r\nEncryption: aes256-cbc\r\nComment: work\r\n"), SSHKey{Kind: "RSA", Format: FormatPuTTY, Password: true}},
		{"written by Notepad", append([]byte("\ufeff\r\n"), openSSHKey("none", "ssh-ed25519")...), SSHKey{Kind: "Ed25519", Format: FormatOpenSSH}},
		{"PuTTY, written by Notepad", []byte("\ufeff\r\nPuTTY-User-Key-File-3: ecdsa-sha2-nistp256\r\nEncryption: none\r\n"), SSHKey{Kind: "ECDSA", Format: FormatPuTTY}},
	} {
		if got, ok := readSSHKey(c.data); !ok || got != c.want {
			t.Errorf("%s: got %+v, %v, want %+v", c.name, got, ok, c.want)
		}
	}
}

// A file that isn't a key does no harm, also a broken one.
func TestNoSSHKey(t *testing.T) {
	huge := "openssh-key-v1\x00\xff\xff\xff\xff"
	for name, data := range map[string]string{
		"empty":            "",
		"text":             "Host github.com\n  IdentityFile ~/.ssh/id_ed25519\n",
		"public key":       "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl sara@laptop\n",
		"certificate":      string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("no certificate")})),
		"other magic":      string(pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte("openssh-key-v2\x00")})),
		"too long":         string(pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte(huge)})),
		"cut":              string(pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte("openssh-key-v1\x00" + sshPart("none") + "\x00\x00")})),
		"cut after KDF":    string(pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte("openssh-key-v1\x00" + sshPart("none") + sshPart("none") + sshPart(""))})),
		"broken base64":    "-----BEGIN OPENSSH PRIVATE KEY-----\n%%%%\n-----END OPENSSH PRIVATE KEY-----\n",
		"only a beginning": "-----BEGIN RSA PRIVATE KEY-----\n",
		"PuTTY, one line":  "PuTTY-User-Key-File-3: ssh-ed25519",
		"PuTTY, no cipher": "PuTTY-User-Key-File-3: ssh-ed25519\nComment: x\n",
		"binary":           "\x7fELF\x02\x01\x01\x00\x00\x00\x00",
	} {
		if key, ok := readSSHKey([]byte(data)); ok {
			t.Errorf("%s: got %+v", name, key)
		}
	}
	if kind, hardware := sshKind("ssh-rsa-cert-v01@openssh.com"); kind != "" || hardware {
		t.Errorf("a certificate: %s %v", kind, hardware)
	}
}

func TestKnownHosts(t *testing.T) {
	data := `# servers
github.com,140.82.121.4 ssh-ed25519 AAAA
|1|JfKTdBh7rNbXkVAQCRp4OQoPfmI=|USECr3SWf1JUPsms5AqfD5QfxkM= ssh-rsa AAAA
|1|MWvShEa2TSVcUYA2OsUpwlCKVUg=|4JHRKKQV7G0b0kGtxzODfzjRuw8= ecdsa-sha2-nistp256 AAAA
[git.example.com]:2222 ecdsa-sha2-nistp256 AAAA
@cert-authority *.corp.example,!old.corp.example ssh-ed25519 AAAA
@revoked bad.example.com ssh-rsa AAAA
github.com ssh-rsa AAAA

broken
`
	got := knownHosts([]byte(strings.ReplaceAll(data, "\n", "\r\n")))
	want := []string{"*.corp.example", "140.82.121.4", "[git.example.com]:2222", "github.com"}
	if !slices.Equal(got.Names, want) || got.Hashed != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestSSHKeys(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".ssh")
	if keys, hosts, unread := SSHKeys(home); keys != nil || hosts.Names != nil || unread != nil {
		t.Errorf("without a folder: %v %v %v", keys, hosts, unread)
	}
	files := map[string][]byte{
		"id_ed25519":      openSSHKey("none", "ssh-ed25519"),
		"id_ed25519.pub":  []byte("ssh-ed25519 AAAA sara@laptop\n"),
		"work_rsa":        openSSHKey("aes256-ctr", "ssh-rsa"),
		"config":          []byte("Host *\n"),
		"authorized_keys": []byte("ssh-ed25519 AAAA\n"),
		"known_hosts":     []byte("github.com ssh-ed25519 AAAA\n"),
		"big":             append(openSSHKey("none", "ssh-rsa"), make([]byte, mostKeyFile)...),
	}
	if err := os.MkdirAll(filepath.Join(folder, "old"), 0o700); err != nil {
		t.Fatal(err)
	}
	made := time.Date(2021, time.March, 14, 12, 0, 0, 0, time.UTC)
	for name, data := range files {
		file := filepath.Join(folder, name)
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(file, made, made)
	}
	os.WriteFile(filepath.Join(folder, "old", "id_rsa"), openSSHKey("none", "ssh-rsa"), 0o600)           // only ~/.ssh itself counts
	linked := os.Symlink(filepath.Join(folder, "old", "id_rsa"), filepath.Join(folder, "linked")) == nil // Windows allows it only sometimes
	keys, hosts, unread := SSHKeys(home)
	want := []SSHKey{
		{File: filepath.Join(folder, "id_ed25519"), Kind: "Ed25519", Format: FormatOpenSSH, Changed: made},
		{File: filepath.Join(folder, "work_rsa"), Kind: "RSA", Format: FormatOpenSSH, Password: true, Changed: made},
	}
	if linked { // a link to a key counts, with the time of the key
		info, _ := os.Stat(filepath.Join(folder, "old", "id_rsa"))
		want = slices.Insert(want, 1, SSHKey{File: filepath.Join(folder, "linked"), Kind: "RSA", Format: FormatOpenSSH, Changed: info.ModTime()})
	}
	same := func(a, b SSHKey) bool {
		a.Changed, b.Changed = a.Changed.UTC(), b.Changed.UTC() // the system gives the time in its own zone
		return a == b
	}
	if !slices.EqualFunc(keys, want, same) {
		t.Errorf("got %+v", keys)
	}
	if !slices.Equal(hosts.Names, []string{"github.com"}) || unread != nil {
		t.Errorf("got %+v, %v", hosts, unread)
	}
}

// The keys of ssh-keygen itself: each kind and each format that it can write, with and without a password.
func TestRealSSHKeys(t *testing.T) {
	keygen, err := exec.LookPath("ssh-keygen")
	if err != nil {
		t.Skip("there is no ssh-keygen")
	}
	folder := t.TempDir()
	formats := map[string][]string{"": {FormatOpenSSH}, "PEM": {FormatPEM, FormatPKCS8, FormatOpenSSH}, "PKCS8": {FormatPKCS8, FormatOpenSSH}}
	made := 0
	for _, kind := range []string{"ed25519", "ecdsa", "rsa", "dsa"} {
		for format, allowed := range formats {
			for _, password := range []string{"", "a-test-password"} {
				file := filepath.Join(folder, kind+format+strings.TrimPrefix(password, "a-test-"))
				args := []string{"-q", "-t", kind, "-N", password, "-C", "test", "-f", file}
				if kind == "rsa" {
					args = append(args, "-b", "2048")
				}
				if format != "" {
					args = append(args, "-m", format)
				}
				if out, err := exec.Command(keygen, args...).CombinedOutput(); err != nil {
					t.Logf("ssh-keygen can't make %s %s: %v %s", kind, format, err, out)
					continue
				}
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				made++
				key, ok := readSSHKey(data)
				wantKind := map[string]string{"ed25519": "Ed25519", "ecdsa": "ECDSA", "rsa": "RSA", "dsa": "DSA"}[kind]
				if key.Format == FormatPKCS8 && password != "" {
					wantKind = "" // the password hides it
				}
				if !ok || key.Kind != wantKind || key.Password != (password != "") || !slices.Contains(allowed, key.Format) || key.Hardware {
					t.Errorf("%s %s with password %q: got %+v, %v", kind, format, password, key, ok)
				}
				if public, _ := os.ReadFile(file + ".pub"); len(public) > 0 {
					if _, ok := readSSHKey(public); ok {
						t.Errorf("%s.pub counts as a private key", kind)
					}
				}
			}
		}
	}
	if made < 12 {
		t.Errorf("ssh-keygen made only %d keys", made)
	}
}

func FuzzReadSSHKey(f *testing.F) {
	for _, seed := range [][]byte{
		openSSHKey("none", "ssh-ed25519"),
		openSSHKey("aes256-ctr", "sk-ecdsa-sha2-nistp256@openssh.com"),
		[]byte("PuTTY-User-Key-File-3: ssh-ed25519\nEncryption: none\n"),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Headers: map[string]string{"Proc-Type": "4,ENCRYPTED"}, Bytes: []byte("x")}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{0x30, 0x03, 0x02, 0x01, 0x00}}),
	} {
		f.Add(seed)
	}
	formats := []string{FormatOpenSSH, FormatPEM, FormatPKCS8, FormatPuTTY}
	f.Fuzz(func(t *testing.T, data []byte) {
		if key, ok := readSSHKey(data); ok && !slices.Contains(formats, key.Format) {
			t.Errorf("got %+v", key)
		}
		knownHosts(data)
	})
}
