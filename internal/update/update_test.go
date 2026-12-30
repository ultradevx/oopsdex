package update

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b  string
		order int
		ok    bool
	}{
		{"v0.5.0", "v0.6.0", -1, true},
		{"v0.9.0", "v0.10.0", -1, true},
		{"v0.5.0", "v0.5.0", 0, true},
		{"v1.0.0", "v0.9.9", 1, true},
		{"v0.3.1-0.20261223175036-4d621a6ab74d", "v0.5.0", -1, true},
		{"v0.5.1-0.20261223175036-4d621a6ab74d", "v0.5.0", 1, true},
		{"v0.5.1-0.20261223175036-4d621a6ab74d", "v0.5.1", -1, true},
		{"v0.5.0+dirty", "v0.5.0", 0, true},
		{"(devel)", "v0.5.0", 0, false},
		{"(development)", "v0.5.0", 0, false},
	} {
		if order, ok := Compare(tt.a, tt.b); order != tt.order || ok != tt.ok {
			t.Errorf("Compare(%s, %s) = %d, %v, want %d, %v", tt.a, tt.b, order, ok, tt.order, tt.ok)
		}
	}
}

func TestCommand(t *testing.T) {
	for _, tt := range []struct {
		name string
		p    Program
		want string
	}{
		{"built by Go", Program{System: "windows", Processor: "amd64", Path: `C:\Users\Ana\go\bin\oopsdex.exe`},
			"go install github.com/ultradevx/oopsdex@v0.6.0"},
		{"Windows", Program{Release: true, System: "windows", Processor: "amd64", Path: `C:\Users\Ana Ali\oopsdex.exe`},
			"oopsdex update --install"},
		{"macOS", Program{Release: true, System: "darwin", Processor: "arm64", Path: "/usr/local/bin/oopsdex"},
			`tmp=$(mktemp) && curl -fL -o "$tmp" https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/oopsdex_darwin_arm64 && curl -fsL https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/checksums.txt | sed -n "s|  oopsdex_darwin_arm64$|  $tmp|p" | shasum -a 256 -c && sudo install "$tmp" /usr/local/bin/oopsdex && rm "$tmp"`},
		{"npm", Program{Release: true, System: "windows", Processor: "amd64", Path: `C:\Users\Ana\AppData\Roaming\npm\node_modules\oopsdex\node_modules\oopsdex-windows-x64\oopsdex.exe`},
			"npm install -g oopsdex@latest"},
		{"Arch Linux", Program{Release: true, System: "linux", Processor: "amd64", Path: "/usr/bin/oopsdex", AUR: true},
			"yay -S oopsdex-bin"},
		{"npx", Program{Release: true, System: "linux", Processor: "amd64", Path: "/home/ana/.npm/_npx/1f0c/node_modules/oopsdex-linux-x64/oopsdex"},
			"npx oopsdex@latest"},
		{"the Docker image", Program{Release: true, System: "linux", Processor: "arm64", Path: "/oopsdex"},
			"docker pull ghcr.io/ultradevx/oopsdex"},
		{"a package of Debian or Ubuntu", Program{Release: true, System: "linux", Processor: "arm64", Path: "/usr/bin/oopsdex", Package: "deb"},
			`tmp=$(mktemp) && curl -fL -o "$tmp" https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/oopsdex_0.6.0_arm64.deb && curl -fsL https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/checksums.txt | sed -n "s|  oopsdex_0.6.0_arm64.deb$|  $tmp|p" | sha256sum -c && sudo dpkg -i "$tmp" && rm "$tmp"`},
		{"a package of Fedora", Program{Release: true, System: "linux", Processor: "amd64", Path: "/usr/bin/oopsdex", Package: "rpm"},
			`tmp=$(mktemp -d)/oopsdex.rpm && curl -fL -o "$tmp" https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/oopsdex-0.6.0-1.x86_64.rpm && curl -fsL https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/checksums.txt | sed -n "s|  oopsdex-0.6.0-1.x86_64.rpm$|  $tmp|p" | sha256sum -c && sudo dnf install "$tmp" && rm "$tmp"`},
		{"Nix", Program{Release: true, System: "linux", Processor: "amd64", Path: "/nix/store/2v84wigkyg08h7lhgfh53nnjz9a71jsa-oopsdex-nix-20261229-48ead7e/bin/oopsdex"},
			"nix profile upgrade oopsdex"},
		{"Homebrew", Program{Release: true, System: "darwin", Processor: "arm64", Path: "/opt/homebrew/Cellar/oopsdex/0.24.0/bin/oopsdex"},
			"brew upgrade oopsdex"},
		{"Scoop", Program{Release: true, System: "windows", Processor: "arm64", Path: `C:\Users\Ana\scoop\apps\oopsdex\0.23.0\oopsdex.exe`},
			"scoop update oopsdex"},
		{"Scoop for everybody", Program{Release: true, System: "windows", Processor: "amd64", Path: `D:\Tools\apps\oopsdex\current\oopsdex.exe`},
			"scoop update oopsdex"},
		{"a folder that only looks like Scoop", Program{Release: true, System: "windows", Processor: "amd64", Path: `C:\apps\oopsdex\oopsdex.exe`},
			"oopsdex update --install"},
		{"winget", Program{Release: true, System: "windows", Processor: "amd64", Path: `C:\Users\Ana\AppData\Local\Microsoft\WinGet\Packages\ultradevx.oopsdex_Microsoft.Winget.Source_8wekyb3d8bbwe\oopsdex.exe`},
			"winget upgrade ultradevx.oopsdex"},
		{"the link of winget", Program{Release: true, System: "windows", Processor: "arm64", Path: `C:\Program Files\WinGet\Links\oopsdex.exe`},
			"winget upgrade ultradevx.oopsdex"},
		{"strange folder", Program{Release: true, System: "linux", Processor: "amd64", Path: "/home/ana/it's mine/oopsdex"},
			`tmp=$(mktemp) && curl -fL -o "$tmp" https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/oopsdex_linux_amd64 && curl -fsL https://github.com/ultradevx/oopsdex/releases/download/v0.6.0/checksums.txt | sed -n "s|  oopsdex_linux_amd64$|  $tmp|p" | sha256sum -c && sudo install "$tmp" '/home/ana/it'\''s mine/oopsdex' && rm "$tmp"`},
	} {
		if got := tt.p.Command("v0.6.0"); got != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// TestCommandInShells runs the command with a curl that gives a new program and its checksum, and
// with a sudo that needs no password. Only the right file may take the place of the old program.
func TestCommandInShells(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	const file = "oopsdex_linux_amd64"
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte("new\n")))
	tools, temp := t.TempDir(), t.TempDir()
	for name, text := range map[string]string{
		// "-fL -o <file> <address>" downloads the program, and "-fsL <address>" prints checksums.txt.
		"curl": `#!/bin/sh
case $1 in
-fL) [ "$DOWNLOAD" ] || exit 22; echo "$DOWNLOAD" >"$3" ;;
*) [ "$SUMS" ] || exit 22; echo "$SUMS" ;;
esac
`,
		"sudo": "#!/bin/sh\nexec \"$@\"\n",
	} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMPDIR", temp)
	failed := 0
	for _, shell := range []string{"sh", "bash", "zsh"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		place := filepath.Join(t.TempDir(), "it's mine", "oopsdex")
		if err := os.Mkdir(filepath.Dir(place), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(place, []byte("old\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		command := Program{Release: true, System: runtime.GOOS, Processor: "amd64", Path: place}.Command("v0.6.0")
		file := strings.Replace(file, "linux", runtime.GOOS, 1)
		other := strings.Repeat("0", 64) + "  " + file + ".exe\n"
		for _, tt := range []struct{ name, download, sums, want string }{
			{"no internet", "", "", "old\n"},
			{"no checksums.txt", "new", "", "old\n"},
			{"a changed download", "bad", other + sum + "  " + file, "old\n"},
			{"no checksum for the file", "new", other, "old\n"},
			{"a checksum of another file", "new", sum + "  other_" + file + "x", "old\n"},
			{"a page in place of checksums.txt", "new", "<html>", "old\n"},
			{"the right file", "new", other + sum + "  " + file, "new\n"},
		} {
			t.Setenv("DOWNLOAD", tt.download)
			t.Setenv("SUMS", tt.sums)
			out, err := exec.Command(shell, "-c", command).CombinedOutput()
			if data, _ := os.ReadFile(place); string(data) != tt.want || (err == nil) != (tt.want == "new\n") {
				t.Errorf("%s: %s: the program is %q (%v)\n%s", shell, tt.name, data, err, out)
			}
			if tt.want == "old\n" {
				failed++
			}
		}
		if info, err := os.Stat(place); err != nil || info.Mode().Perm() != 0o755 {
			t.Errorf("%s: the program can't be started: %v %v", shell, info, err)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(temp, "*")); len(left) > failed {
		t.Errorf("only a failed download may leave its file: %v", left)
	}
}

// TestQuote asks a real shell whether it reads the path as we mean it.
func TestQuote(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	for _, path := range []string{"/usr/local/bin/oopsdex", "/a b/$HOME/`id`/x", `/it's "mine"; echo no`} {
		out, err := exec.Command("sh", "-c", "printf %s "+Quote(path)).Output()
		if err != nil || string(out) != path {
			t.Errorf("the shell reads %q as %q (%v)", path, out, err)
		}
	}
}

func TestNewest(t *testing.T) {
	answer := func(status int, location string) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.ContentLength > 0 {
				t.Errorf("the request says too much: %s %v", r.URL, r.Header)
			}
			w.Header().Set("Location", location)
			w.WriteHeader(status)
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	got, err := Newest(answer(http.StatusFound, "https://github.com/ultradevx/oopsdex/releases/tag/v0.6.0"))
	if got != "v0.6.0" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
	for name, address := range map[string]string{
		"an error page":    answer(http.StatusInternalServerError, ""),
		"a login page":     answer(http.StatusFound, "https://wifi.example.com/login"),
		"a strange answer": answer(http.StatusFound, "https://github.com/x/releases/tag/v0.6.0;rm"),
		"no internet":      "http://127.0.0.1:1",
	} {
		if got, err := Newest(address); err == nil || !strings.Contains(err.Error(), Releases) {
			t.Errorf("%s: got %q, %v, want an error with the address of the releases", name, got, err)
		}
	}
}

func TestOld(t *testing.T) {
	now := time.Now()
	for days, want := range map[int]bool{-5: false, 0: false, 30: false, 31: true, 400: true} {
		got, old := Program{Installed: now.Add(-time.Duration(days) * 24 * time.Hour)}.Old(now)
		if got != days || old != want {
			t.Errorf("after %d days: got %d, %v, want %v", days, got, old, want)
		}
	}
	if _, old := (Program{}).Old(now); old {
		t.Error("a copy with an unknown age isn't old")
	}
}

func TestThis(t *testing.T) {
	p := This("v0.6.0")
	if !p.Release || p.Version != "v0.6.0" || !filepath.IsAbs(p.Path) || time.Since(p.Installed) > 24*time.Hour {
		t.Errorf("got %+v", p)
	}
	if _, err := os.Stat(p.Path); err != nil {
		t.Error(err)
	}
	if p := This(""); p.Release || p.Version == "" {
		t.Errorf("got %+v", p)
	}
}
