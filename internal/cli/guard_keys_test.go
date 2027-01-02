package cli

import (
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// keyFile makes the start of a key in the format of OpenSSH. Its private part is a text that must never be shown.
func keyFile(cipher, name string) []byte {
	part := func(s string) string { return string(binary.BigEndian.AppendUint32(nil, uint32(len(s)))) + s }
	body := "openssh-key-v1\x00" + part(cipher) + part("none") + part("") + "\x00\x00\x00\x01" + part(part(name)+part("public")) + part("the secret part")
	return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte(body)})
}

// sshHome makes a folder .ssh with four keys and a known_hosts.
func sshHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	folder := filepath.Join(home, ".ssh")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	made := time.Date(2021, time.March, 14, 12, 0, 0, 0, time.UTC)
	for name, data := range map[string][]byte{
		"id_ed25519":    keyFile("none", "ssh-ed25519"),
		"id_ed25519_sk": keyFile("none", "sk-ssh-ed25519@openssh.com"),
		"work_rsa":      pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-128-CBC,00"}, Bytes: []byte("the secret part")}),
		"server.ppk":    []byte("PuTTY-User-Key-File-3: ssh-ed25519\nEncryption: none\nComment: server\nPrivate-Lines: 1\nthe secret part\n"),
		"known_hosts":   []byte("github.com,140.82.121.4 ssh-ed25519 AAAA\n|1|abc=|def= ssh-rsa AAAA\n"),
	} {
		file := filepath.Join(folder, name)
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(file, made, made)
	}
	return home
}

// It says which keys have no password, and how to add one. Nothing of a key is shown.
func TestGuardKeys(t *testing.T) {
	w := &watched{settings: sshHome(t)}
	code, out, errOut := w.guard(".", []string{"--keys"})
	out = strings.ReplaceAll(strings.ReplaceAll(out, w.settings, "HOME"), `\`, "/")
	want := `● 4 SSH keys in HOME/.ssh: 2 have no password.

● id_ed25519 has no password
  Ed25519, OpenSSH, from March 2021

  Why:   Whoever copies this file can log in with it on each server that takes the key, also a program that steals files. A password protects it: SSH asks for it when you use the key, or once after each start with ssh-agent.
  Do:    Add a password:
     ssh-keygen -p -f HOME/.ssh/id_ed25519

● server.ppk has no password
  Ed25519, PuTTY, from March 2021

  Why:   Whoever copies this file can log in with it on each server that takes the key, also a program that steals files. A password protects it: SSH asks for it when you use the key, or once after each start with ssh-agent.
  Do:    Open it in PuTTYgen, write a password in Key passphrase, and save the private key again.

● id_ed25519_sk has no password, but it only works with its security key
  Ed25519, OpenSSH, from March 2021

● work_rsa has a password
  RSA, PEM, from March 2021

A key that a program uses by itself, like for a backup or a deployment, often has no password on purpose. Then only that program should be able to read the file.

This computer connected to these servers with SSH. The keys may open some of them: 140.82.121.4, github.com, and 1 server whose name is hashed.
`
	if code != exitOK || out != want || errOut != "" {
		t.Errorf("got %d %q\n%s\nwant\n%s", code, errOut, out, want)
	}
	if strings.Contains(out, "secret") || strings.Contains(out, "PRIVATE KEY") {
		t.Error("it shows a part of a key")
	}
}

func TestGuardKeysJSON(t *testing.T) {
	w := &watched{settings: sshHome(t)}
	code, out, _ := w.guard(".", []string{"--keys", "--json"})
	var got jsonKeys
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != exitOK {
		t.Fatalf("%v: %s", err, out)
	}
	if len(got.Keys) != 4 || got.Hashed != 1 || strings.Join(got.KnownHosts, " ") != "140.82.121.4 github.com" || len(got.Unread) != 0 {
		t.Errorf("got %+v", got)
	}
	first := got.Keys[0]
	if filepath.Base(first.File) != "id_ed25519" || first.Kind != "Ed25519" || first.Format != "OpenSSH" || first.Password || first.Changed != "2021-03-14" || !strings.HasPrefix(first.AddPassword, "ssh-keygen -p -f ") {
		t.Errorf("got %+v", first)
	}
	// ssh-keygen can also add a password to a key on a security key, but not to one of PuTTY.
	if !got.Keys[1].SecurityKey || got.Keys[1].AddPassword == "" || got.Keys[2].Format != "PuTTY" || got.Keys[2].AddPassword != "" ||
		!got.Keys[3].Password || got.Keys[3].AddPassword != "" {
		t.Errorf("got %+v", got.Keys)
	}
	if strings.Contains(out, "secret") || strings.Contains(out, "PRIVATE KEY") {
		t.Error("it shows a part of a key")
	}
}

func TestServers(t *testing.T) {
	names := []string{"a.example", "b.example", "c.example", "d.example", "e.example", "f.example", "g.example", "h.example", "i.example", "j.example\x1b[2J"}
	if got := servers(guard.KnownHosts{Names: names, Hashed: 3}); got != "a.example, b.example, c.example, d.example, e.example, f.example, g.example, h.example and 2 more, and 3 servers whose names are hashed" {
		t.Errorf("got %s", got)
	}
	if got := servers(guard.KnownHosts{Names: names[9:]}); got != "j.example?[2J" {
		t.Errorf("a name can't change the terminal: %q", got)
	}
	if got := servers(guard.KnownHosts{Hashed: 1}); got != "1 server whose name is hashed" {
		t.Errorf("got %s", got)
	}
}

// The command can be copied, also with a strange name.
func TestAddPassword(t *testing.T) {
	for _, name := range []string{"deploy key", "x$(whoami)"} {
		command := addPassword(guard.SSHKey{File: filepath.Join("home", name), Format: guard.FormatOpenSSH})
		if !strings.HasPrefix(command, "ssh-keygen -p -f ") || !strings.ContainsAny(command, `'"`) {
			t.Errorf("%s: %s", name, command)
		}
	}
}

func TestGuardNoKeys(t *testing.T) {
	w := &watched{settings: t.TempDir()}
	code, out, _ := w.guard(".", []string{"--keys"})
	if code != exitOK || !strings.HasPrefix(out, "● Oopsdex found no private SSH key in ") || strings.Contains(out, "servers") {
		t.Errorf("got %d %s", code, out)
	}
	os.MkdirAll(filepath.Join(w.settings, ".ssh"), 0o700)
	os.WriteFile(filepath.Join(w.settings, ".ssh", "id_ed25519"), keyFile("aes256-ctr", "ssh-ed25519"), 0o600)
	if _, out, _ = w.guard(".", []string{"--keys"}); !strings.Contains(out, ".ssh, and it has a password.") || strings.Contains(out, "on purpose") {
		t.Errorf("got %s", out)
	}
	if code, _, errOut := w.guard(".", []string{"--keys", "--ports"}); code == exitOK || !strings.Contains(errOut, "don't work together") {
		t.Errorf("got %d %s", code, errOut)
	}
}
