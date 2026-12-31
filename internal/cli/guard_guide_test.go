package cli

import (
	"os/exec"
	"runtime"
	"testing"
)

// A name comes from outside, and somebody copies the whole line into a terminal.
func TestShellWord(t *testing.T) {
	for _, c := range []struct{ system, name, want string }{
		{"linux", "/home/sara/my setup.exe", `"/home/sara/my setup.exe"`},
		{"linux", "/home/sara/سلام.exe", `"/home/sara/سلام.exe"`},
		{"linux", "/home/sara/$(reboot).exe", `'/home/sara/$(reboot).exe'`},
		{"linux", "/home/sara/`reboot`", "'/home/sara/`reboot`'"},
		{"linux", `/home/sara/a"; reboot; "b`, `'/home/sara/a"; reboot; "b'`},
		{"linux", "/home/sara/a'$(reboot)'b", `'/home/sara/a'\''$(reboot)'\''b'`},
		{"darwin", `/Users/sara/a$(reboot)!!`, `'/Users/sara/a$(reboot)!!'`},
		{"darwin", `/Users/sara/a\$(reboot)!!`, ""},
		{"linux", `/home/sara/!\' ; reboot; '`, ""}, // fish would run it
		{"linux", `a\b`, `"a\b"`},
		{"linux", `a\\b`, ""},
		{"linux", `a\`, ""},
		{"linux", "/home/sara/a\nreboot\n", ""},
		{"linux", "/home/sara/invoice\u202efdp.exe", ""},
		{"linux", "/home/sara/\xff.exe", ""},
		{"windows", `C:\Users\Sara\R&D\it's.exe`, `"C:\Users\Sara\R&D\it's.exe"`},
		{"windows", `C:\Users\Sara\$(calc).exe`, `'C:\Users\Sara\$(calc).exe'`},
		{"windows", `C:\Users\Sara\$(calc) & calc.exe`, ""},
		{"windows", `C:\Users\Sara\%PATH%.exe`, ""},
		{"windows", "C:\\Users\\Sara\\\u201d; calc; \u201c.exe", ""}, // PowerShell reads these as quotes
	} {
		if got, ok := shellWord(c.system, c.name); got != c.want || ok != (c.want != "") {
			t.Errorf("%s, %q: got %q %v, want %q", c.system, c.name, got, ok, c.want)
		}
	}
}

// The real shells of this computer must read the word as the same name again.
func TestShellWordInShells(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shells here are for Linux and macOS")
	}
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		program, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		for _, name := range []string{"/a b", "/a$(echo x)", "/a`echo x`", `/a"; echo x; "b`, "/a'; echo x; 'b", `/a\' ; echo x; '`, `/!\' ; echo x; '`, `/a\b`, `/a\\b`, `/a\`, "/!!", "/%d %s", "/~ * ? [a] {b,c} # & | > <"} {
			word, ok := shellWord(runtime.GOOS, name)
			if !ok {
				continue
			}
			if out, err := exec.Command(program, "-c", "printf %s "+word).Output(); err != nil || string(out) != name {
				t.Errorf("%s reads %s as %q: %v", shell, word, out, err)
			}
		}
	}
}

func TestTakeGuardTask(t *testing.T) {
	for _, c := range []struct {
		args        []string
		what, name  string
		asJSON, yes bool
	}{
		{[]string{"--scan"}, "--scan", "", false, false},
		{[]string{"--json", "--scan", "a b"}, "--scan", "a b", true, false},
		{[]string{"a", "--scan"}, "--scan", "a", false, false},
		{[]string{"--file", "-x.exe"}, "--file", "-x.exe", false, false},
		{[]string{"--file=--json"}, "--file", "--json", false, false},
		{[]string{"--quarantine", "--yes", "a"}, "--quarantine", "a", false, true},
		{[]string{"--opened", "--json"}, "--opened", "", true, false},
		{[]string{"--opened="}, "--opened", "", false, false},
		{[]string{"--watch"}, "", "", false, false},
	} {
		got, ok, err := takeGuardTask(c.args)
		if err != nil || ok != (c.what != "") || got.what != c.what || got.name != c.name || got.asJSON != c.asJSON || got.yes != c.yes {
			t.Errorf("%q: %+v %v %v", c.args, got, ok, err)
		}
	}
}
