package check

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// commits makes a Git project with one commit for each list of files. "" deletes a file.
func commits(t *testing.T, list ...map[string]string) (root string, git func(args ...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	root = t.TempDir()
	git = func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=a", "-c", "user.email=a@example.com",
			"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	for i, files := range list {
		for name, text := range files {
			file := filepath.Join(root, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			if text == "" {
				os.Remove(file)
			}
		}
		git("add", "-A")
		git("commit", "-q", "--allow-empty", "-m", fmt.Sprint("number ", i))
	}
	return root, git
}

// inHistory gives what History finds, like "private-key a.pem:1 number 2".
func inHistory(t *testing.T, root string) []string {
	t.Helper()
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	report, err := History(root, nil, checks)
	if err != nil {
		t.Fatal(err)
	}
	list := []string{}
	for _, f := range report.Findings {
		for _, p := range f.Places {
			message, err := exec.Command("git", "-C", root, "log", "-1", "--format=%s", p.Commit).Output()
			if err != nil {
				t.Fatal(err)
			}
			list = append(list, fmt.Sprintf("%s %s:%d %s", filepath.Base(f.Check.ID), p.File, p.Line, strings.TrimSpace(string(message))))
		}
	}
	slices.Sort(list)
	return list
}

const (
	aws      = "AKIAQ3EGR7XNP2LMZK5T"
	otherAWS = "AKIAZ7WMB4TKC9XPVH2D"
	pemStart = "-----BEGIN " + "RSA PRIVATE KEY-----"
	pemEnd   = "-----END RSA PRIVATE KEY-----"
)

func TestHistory(t *testing.T) {
	root, _ := commits(t,
		map[string]string{"a.js": "start()\n"},
		map[string]string{"a.js": "start()\n\nconst id = '" + aws + "'\n", "q.js": "db.query('SELECT * FROM users WHERE id=' + req.query.id)\n"},
		// The same key again: in another line, in another file, and after it was away.
		map[string]string{"a.js": "// new\n\n\nconst id = '" + aws + "' // here\n", "b.js": "use('" + aws + "')\n"},
		map[string]string{"a.js": "start()\n", "b.js": ""},
		map[string]string{"a.js": "use('" + aws + "')\n"},
		// A line with a known key and a new one, and later nothing at all.
		map[string]string{"a.js": "use('" + aws + "', '" + otherAWS + "')\n"},
		map[string]string{"a.js": "", "q.js": "", "c.js": "start()\n"},
	)
	want := []string{"aws-access-key a.js:1 number 5", "aws-access-key a.js:3 number 1"}
	if got := inHistory(t, root); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, files := find(t, root); len(files) != 0 {
		t.Errorf("the test is about a project that is clean now, but it has %q", files)
	}
}

// All private keys have the same first line.
func TestHistoryPrivateKeys(t *testing.T) {
	key := func(body, end string) string {
		return pemStart + end + body + end + "Zm9vYmFy" + end + pemEnd + end
	}
	root, _ := commits(t,
		map[string]string{"a.pem": key("MIIEowIBAAKCAQEA1", "\n")},
		map[string]string{"a.pem": key("MIIEowIBAAKCAQEA2", "\n")},
		map[string]string{"b.pem": "# a comment before\n" + key("MIIEowIBAAKCAQEA1", "\n") + "# and one after\n"},
		map[string]string{"b.pem": key("MIIEowIBAAKCAQEA3", " \n") + key("MIIEowIBAAKCAQEA4", " \n")},
		map[string]string{"c.json": `{"key": "` + key("MIIEowIBAAKCAQEA5", `\n`) + `"}`},
		map[string]string{"c.json": `{"key": "` + key("MIIEowIBAAKCAQEA6", `\n`) + `"}`},
		map[string]string{"c.json": `{"key": "` + key("MIIEowIBAAKCAQEA6", `\n`) + `", "more": 1}`},
		// Two in one line, and only the second one is new.
		map[string]string{"c.json": `{"key": "` + key("MIIEowIBAAKCAQEA6", `\n`) + `", "more": "` + key("MIIEowIBAAKCAQEA7", `\n`) + `"}`},
	)
	want := []string{
		"private-key a.pem:1 number 0", "private-key a.pem:1 number 1", "private-key b.pem:1 number 3",
		"private-key b.pem:5 number 3", "private-key c.json:1 number 4", "private-key c.json:1 number 5",
		"private-key c.json:1 number 7",
	}
	if got := inHistory(t, root); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Nobody can write "oopsdex:ignore" into an old commit.
func TestHistoryIgnore(t *testing.T) {
	root, _ := commits(t,
		map[string]string{"a.js": "use('" + aws + "')\n", "b.js": "use('" + otherAWS + "')\n"},
		map[string]string{"a.js": "use('" + aws + "') // oopsdex:ignore only a demo\n"},
		map[string]string{"a.js": "", "b.js": "// oopsdex:ignore only a demo\nuse('" + aws + "')\n"},
		map[string]string{"b.js": ""},
	)
	if got, want := inHistory(t, root), []string{"aws-access-key b.js:1 number 0"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// In a file without the mark, it can be a real one.
	root, _ = commits(t,
		map[string]string{"a.js": "use('" + aws + "') // oopsdex:ignore only a demo\n"},
		map[string]string{"b.js": "use('" + aws + "')\n"},
	)
	if got, want := inHistory(t, root), []string{"aws-access-key b.js:1 number 1"}; !slices.Equal(got, want) {
		t.Errorf("another file: got %q, want %q", got, want)
	}
}

func TestHistoryFiles(t *testing.T) {
	wide := []byte{0xff, 0xfe} // UTF-16, like some editors on Windows
	for _, c := range utf16.Encode([]rune("\nuse('" + otherAWS + "')\n")) {
		wide = binary.LittleEndian.AppendUint16(wide, c)
	}
	root, git := commits(t,
		map[string]string{".gitignore": ".env\n", "tests/a.js": aws, "vendor/a.js": aws, "picture.png": "\x89PNG\x00" + aws},
		map[string]string{"wide.txt": string(wide), "config/settings.yml": "password: Winter2024!\n", "notes.md": "password: Summer2023!\n"},
	)
	// Git ignores the file now, but it is in a commit.
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("DB_PASSWORD=Winter2024\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-f", ".env")
	git("commit", "-q", "-m", "number 2")
	git("rm", "-q", "--cached", ".env")
	git("commit", "-q", "-m", "number 3")
	// The same content under a name that another check reads.
	git("mv", "notes.md", "notes.yml")
	git("rm", "-q", "config/settings.yml")
	git("commit", "-q", "-m", "number 4")
	want := []string{"aws-access-key wide.txt:2 number 1", "password-in-settings config/settings.yml:1 number 1",
		"password-in-settings notes.yml:1 number 4", "settings-file-in-git .env:1 number 2"}
	if got := inHistory(t, root); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
