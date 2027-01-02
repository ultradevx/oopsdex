package remove

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Kind says how Oopsdex came to this computer.
type Kind string

const (
	Installer Kind = "installer" // on Windows, with its own uninstaller
	Package   Kind = "package"   // a .deb or an .rpm
	App       Kind = "app"       // an app on a Mac
	AppImage  Kind = "appimage"
	File      Kind = "file" // only a file, for example from "go build"
)

// Program is Oopsdex on this computer.
type Program struct {
	Kind    Kind
	Place   string // its file, or the folder of the app on a Mac
	Command string // that removes the package
}

// Uninstaller is the name of the file next to Oopsdex on Windows.
const Uninstaller = "Uninstall.exe"

// packaged is where the packages put the program, and name is what they are called. See build/linux.sh.
const packaged, name = "/usr/bin/oopsdex-app", "oopsdex-app"

// Find says how this program came to the computer. program is the file from startup.Program.
func Find(system, program string) Program {
	return find(system, program, os.Getenv("APPIMAGE"), exists, func(name string) bool { _, err := exec.LookPath(name); return err == nil })
}

func exists(file string) bool { _, err := os.Lstat(file); return err == nil }

func find(system, program, image string, exists, has func(string) bool) Program {
	p := Program{Kind: File, Place: program}
	switch system {
	case "windows":
		if exists(filepath.Join(filepath.Dir(program), Uninstaller)) {
			p.Kind = Installer
		}
	case "darwin":
		// macOS starts a new app from a hidden copy, and a .dmg can't change. Then the real app is somewhere else.
		app, isApp := strings.CutSuffix(filepath.Dir(program), ".app/Contents/MacOS")
		if isApp && !strings.HasPrefix(program, "/Volumes/") && !strings.Contains(program, "/AppTranslocation/") {
			p.Kind, p.Place = App, app+".app"
		}
	case "linux":
		switch {
		case program == image:
			p.Kind = AppImage
		case program == packaged:
			p.Kind = Package
			switch {
			case exists("/var/lib/dpkg/info/" + name + ".list"):
				p.Command = "sudo apt remove " + name
			case exists("/run/ostree-booted"):
				p.Command = "rpm-ostree uninstall " + name
			case has("dnf"):
				p.Command = "sudo dnf remove " + name
			case has("zypper"):
				p.Command = "sudo zypper remove " + name
			default:
				p.Command = "sudo rpm -e " + name
			}
		}
	}
	return p
}

// AppID is the name of the app on a Mac, the same as in Info.plist.
const AppID = "dev.ultradevx.oopsdex"

// Web are the files and folders that the window makes, only for itself. cache and home are the ones of the user. On
// Windows, the uninstaller knows them.
func Web(system, home, config, cache string) []string {
	switch system {
	case "darwin":
		var out []string
		for _, place := range []string{"WebKit/" + AppID, "Caches/" + AppID, "HTTPStorages/" + AppID, "HTTPStorages/" + AppID + ".binarycookies", "Preferences/" + AppID + ".plist", "Saved Application State/" + AppID + ".savedState"} {
			out = append(out, filepath.Join(home, "Library", place))
		}
		return out
	case "linux":
		data := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(data) {
			data = filepath.Join(home, ".local", "share")
		}
		return []string{filepath.Join(cache, "Oopsdex"), filepath.Join(data, "Oopsdex"), filepath.Join(config, "Oopsdex")}
	}
	return nil
}
