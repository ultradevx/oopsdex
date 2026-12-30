// Package update finds out whether this copy of Oopsdex is old, and how to get a newer
// one. Only Install changes something on the computer.
package update

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// Releases always leads to the page of the newest release.
const Releases = "https://github.com/ultradevx/oopsdex/releases/latest"

// Program is a copy of Oopsdex on a computer.
type Program struct {
	Version   string    // like v0.5.0. Go makes up longer ones for code between two releases.
	Release   bool      // whether it was downloaded, and not built by Go
	Path      string    // where the program is
	Installed time.Time // or updated
	Package   string    // the kind of package that installed it on Linux: deb, rpm or empty
	System    string    // like windows
	Processor string    // like amd64
	AUR       bool      // whether the package oopsdex-bin of Arch Linux installed it
}

// This returns the running copy. release is the version of a release build, or empty.
func This(release string) Program {
	p := Program{Version: release, Release: release != "", System: runtime.GOOS, Processor: runtime.GOARCH}
	if p.Version == "" {
		p.Version = "(development)"
		// Set by "go install github.com/ultradevx/oopsdex@latest".
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			p.Version = info.Main.Version
		}
	}
	path, err := os.Executable()
	if err != nil {
		return p
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	p.Path = path
	if path == "/usr/bin/oopsdex" {
		// pacman has a folder for each package, like oopsdex-bin-0.24.0-1.
		found, _ := filepath.Glob("/var/lib/pacman/local/oopsdex-bin-*")
		p.AUR = len(found) > 0
		kind, _ := os.ReadFile("/usr/share/oopsdex/package") // see scripts/build-packages.sh
		p.Package = strings.TrimSpace(string(kind))
	}
	// Every way to install Oopsdex writes the file again, so its age tells how old the
	// copy is, without the internet.
	// Packages of npm can keep a date of 1985, which says nothing.
	if info, err := os.Stat(path); err == nil && info.ModTime().Year() > 2000 {
		p.Installed = info.ModTime()
	}
	return p
}

// Old returns the age in days, and whether that is long enough to look for an update.
func (p Program) Old(now time.Time) (days int, old bool) {
	if p.Installed.IsZero() {
		return 0, false
	}
	days = int(now.Sub(p.Installed).Hours() / 24)
	return days, days > 30
}

// Command returns what the user can run to replace this copy with the newest version.
// It updates the file where it is, so nobody gets a second copy.
func (p Program) Command(newest string) string {
	if command, ok := p.managed(newest); ok {
		return command
	}
	if p.System == "windows" {
		// Checking a download takes different commands in PowerShell and in the old command prompt.
		return "oopsdex update --install"
	}
	return p.download(newest, "oopsdex_"+p.System+"_"+p.Processor, `sudo install "$tmp" `+Quote(p.Path))
}

// download returns a command for a shell that downloads a file of a release, and only installs it
// if it fits checksums.txt. If there is no line for the file, or no internet, the check fails too.
func (p Program) download(newest, file, install string) string {
	// A new file each time. With a fixed name in /tmp, another user of the computer could put
	// their own program there before sudo installs it.
	temp := "$(mktemp)"
	if strings.HasSuffix(file, ".rpm") {
		temp = "$(mktemp -d)/oopsdex.rpm" // dnf wants this ending
	}
	check := "sha256sum -c"
	if p.System == "darwin" {
		check = "shasum -a 256 -c"
	}
	from := "https://github.com/ultradevx/oopsdex/releases/download/" + newest
	return fmt.Sprintf(`tmp=%s && curl -fL -o "$tmp" %s/%s && curl -fsL %s/checksums.txt | sed -n "s|  %s$|  $tmp|p" | %s && %s && rm "$tmp"`,
		temp, from, file, from, file, check, install)
}

// Managed says whether another program installed this copy, like npm or Homebrew. Then only that
// program may update it.
func (p Program) Managed() bool {
	_, ok := p.managed("v0.0.0")
	return ok
}

// managed returns the command of the program that installed this copy, or false if somebody
// downloaded it from GitHub.
func (p Program) managed(newest string) (command string, ok bool) {
	folders := strings.ReplaceAll(p.Path, `\`, "/")
	switch {
	case strings.HasPrefix(folders, "/nix/store/"): // Nix builds it from the code
		return "nix profile upgrade oopsdex", true
	case !p.Release:
		// Not @latest, because Go needs some time to notice a new release.
		return "go install github.com/ultradevx/oopsdex@" + newest, true
	case p.AUR:
		return "yay -S oopsdex-bin", true
	case strings.Contains(folders, "/_npx/"): // where npx keeps what it started once
		return "npx oopsdex@latest", true
	case strings.Contains(folders, "/node_modules/"):
		return "npm install -g oopsdex@latest", true
	case strings.Contains(folders, "/Cellar/oopsdex/"):
		return "brew upgrade oopsdex", true
	case p.System == "linux" && p.Path == "/oopsdex": // see Dockerfile
		return "docker pull ghcr.io/ultradevx/oopsdex", true
	case scoop.MatchString(folders):
		return "scoop update oopsdex", true
	case winget.MatchString(folders):
		return "winget upgrade ultradevx.oopsdex", true
	}
	// These need the version in the name of the file. The package has to change, and not only the
	// program in it.
	switch p.Package {
	case "deb":
		return p.download(newest, fmt.Sprintf("oopsdex_%s_%s.deb", newest[1:], p.Processor), `sudo dpkg -i "$tmp"`), true
	case "rpm":
		processor := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[p.Processor]
		// Not with rpm itself: newer versions of it only take packages with a signature.
		return p.download(newest, fmt.Sprintf("oopsdex-%s-1.%s.rpm", newest[1:], processor), `sudo dnf install "$tmp"`), true
	}
	return "", false
}

// scoop finds the folder where Scoop on Windows keeps each version. "current" is a link to the
// newest one. The folder before "apps" can have any name.
var scoop = regexp.MustCompile(`(?i)/apps/oopsdex/(current|\d[^/]*)/oopsdex\.exe$`)

// winget finds the folder of winget on Windows, and its folder with links to all programs.
var winget = regexp.MustCompile(`(?i)/winget/(packages/ultradevx\.oopsdex_[^/]*|links)/oopsdex\.exe$`)

var plain = regexp.MustCompile(`^[A-Za-z0-9/._-]+$`)

// Quote writes a path so that a shell reads it as one word.
func Quote(path string) string {
	if plain.MatchString(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

var tag = regexp.MustCompile(`/releases/tag/(v\d+\.\d+\.\d+)$`)

// Newest asks GitHub for the version of the newest release. It sends nothing about the
// user: it opens the address like a browser, and reads where that leads.
func Newest(releases string) (string, error) {
	client := http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := client.Get(releases)
	if err != nil {
		return "", errors.New("can't reach GitHub to ask for the newest version. Check your internet connection, or look at " + Releases)
	}
	res.Body.Close()
	m := tag.FindStringSubmatch(res.Header.Get("Location"))
	if m == nil {
		return "", errors.New("GitHub didn't say what the newest version is. Look at " + Releases)
	}
	return m[1], nil
}

var number = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(-)?`)

// Compare returns -1 if version a is older than b, 0 if they are the same and 1 if a is
// newer. ok is false if one of them isn't a version, like "(devel)".
func Compare(a, b string) (order int, ok bool) {
	x, y := number.FindStringSubmatch(a), number.FindStringSubmatch(b)
	if x == nil || y == nil {
		return 0, false
	}
	for i := 1; i <= 3; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			if m < n {
				return -1, true
			}
			return 1, true
		}
	}
	// v0.5.1-0.2026… is code from before v0.5.1.
	switch {
	case x[4] == y[4]:
		return 0, true
	case x[4] != "":
		return -1, true
	}
	return 1, true
}
