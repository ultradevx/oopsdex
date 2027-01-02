package guard

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestOnThisComputer(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for program, want := range map[string]bool{
		file: true, filepath.Dir(file): false, file + "y": false, "x": false, "": false,
		`\\203.0.113.24\share\x.exe`: false, "//203.0.113.24/share/x.exe": false, `\\?\UNC\203.0.113.24\x.exe`: false,
	} {
		if got := OnThisComputer(program); got != want {
			t.Errorf("%q: got %v", program, got)
		}
	}
}

func TestOnNetwork(t *testing.T) {
	for file, want := range map[string]bool{
		`C:\Tools\a.exe`: false, `C:/Tools/a.exe`: false, `\\?\C:\Tools\a.exe`: false, "/usr/bin/a": false, "a.exe": false, "": false,
		`\\203.0.113.24\share\a.exe`: true, `//203.0.113.24/share/a.exe`: true, `/\203.0.113.24\share\a.exe`: true,
		`\\?\UNC\203.0.113.24\share\a.exe`: true, `//?/unc/203.0.113.24/share/a.exe`: true, `\\.\pipe\a`: true, `\\?\`: true,
	} {
		if got := onNetwork(file, true); got != want {
			t.Errorf("%s: got %v", file, got)
		}
	}
	if onNetwork("//usr/bin/a", false) {
		t.Error("on Linux and macOS, // is the same as /")
	}
}

// Windows would connect to the other computer. So a file there is never touched, only its command
// counts.
func TestNetworkIsNeverAsked(t *testing.T) {
	const program = `\\203.0.113.24\share\downloads\invoice.pdf.exe`
	for what, f := range map[string]func(){
		"the version of a file": func() {
			if got := versionOf(program); got != "" {
				t.Errorf("got the version %q", got)
			}
		},
		"the signature": func() {
			signedOnce(program, func(string) Signed { t.Error("it asks for the signature"); return Valid })
		},
		"the key": func() {
			if (Finding{Start: &Start{Command: program, Program: program}}).key() == "" {
				t.Error("no key")
			}
		},
	} {
		began := time.Now()
		f()
		if took := time.Since(began); took > time.Second {
			t.Errorf("%s takes %v", what, took)
		}
	}
	if _, err := stat(program); err != errNetwork {
		t.Errorf("got %v", err)
	}
}

func TestFolderOnThisComputer(t *testing.T) {
	folder, err := filepath.EvalSymlinks(t.TempDir()) // macOS has its temporary files behind a link
	if err != nil {
		t.Fatal(err)
	}
	if got, err := FolderOnThisComputer(folder); err != nil || got != folder {
		t.Errorf("got %q, %v", got, err)
	}
	file := filepath.Join(folder, "a.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []string{file, filepath.Join(folder, "gone"), ""} {
		if got, err := FolderOnThisComputer(wrong); err == nil {
			t.Errorf("%q: got %q", wrong, got)
		}
	}
	if _, err := FolderOnThisComputer(`\\203.0.113.24\share\shop`); err == nil || runtime.GOOS == "windows" && err != errFolderAway {
		t.Errorf("a folder of another computer: %v", err)
	}
	link := filepath.Join(folder, "link")
	if err := os.Symlink(folder, link); err != nil {
		t.Skip(err)
	}
	if got, err := FolderOnThisComputer(link); err != nil || got != folder {
		t.Errorf("a link: got %q, %v", got, err)
	}
}
