package main

// system is one kind of computer on the install page.
type system struct {
	ID       string
	Name     string
	Terminal string // where people paste the commands
	Files    []download
	After    string // what the system may say about a file from the browser
	App      string // where the button for the desktop app on the start page goes
	Others   string // the text of the button for the other systems
}

// appFile is one file of the desktop app.
type appFile struct {
	ID     string
	System string // the ID of its system
	Name   string // for which computers it is
	Kind   string
	File   string
	Arm    string // the file for an ARM chip, if it needs another one. "-" means that there is none
}

// appFiles are in the order of the list.
var appFiles = []appFile{
	{"exe", "windows", "Windows 10 and 11", ".exe installer", "Oopsdex-setup.exe", "Oopsdex-setup-arm64.exe"},
	{"dmg", "macos", "macOS 13 and newer", ".dmg, for Apple and Intel chips", "Oopsdex.dmg", ""},
	{"deb", "linux", "Ubuntu and Debian", ".deb, from Ubuntu 24.04 and Debian 13", "oopsdex-app.deb", "oopsdex-app-arm64.deb"},
	{"rpm", "linux", "Fedora", ".rpm package", "oopsdex-app.rpm", "oopsdex-app-arm64.rpm"},
	{"appimage", "linux", "Other Linux", ".AppImage, without installing", "Oopsdex.AppImage", "-"},
}

// download is one file of a release.
type download struct {
	Label   string
	File    string
	Install string // downloads and installs it
	Move    string // installs the file that the browser downloaded
}

// newest always has the files of the newest release.
const newest = "https://github.com/ultradevx/oopsdex/releases/latest/download/"

// URL is where the download starts.
func (d download) URL() string { return newest + d.File }

// URL is where the download starts.
func (a appFile) URL() string { return newest + a.File }

// ArmURL is the same for a computer with an ARM chip, where page.js needs it: "-" is no address.
func (a appFile) ArmURL() string {
	if a.Arm == "" || a.Arm == "-" {
		return a.Arm
	}
	return newest + a.Arm
}

// windows puts the program into a folder that is in the PATH of every Windows user, so
// nobody has to change settings or be an administrator.
func windows(label, file string) download {
	const place = `"$env:LOCALAPPDATA\Microsoft\WindowsApps\oopsdex.exe"`
	return download{label, file, "curl.exe -fL -o " + place + " " + newest + file, `mv -Force ~\Downloads\` + file + " " + place}
}

// unix downloads to a new file each time. With a fixed name in /tmp, another user of the
// computer could put their own program there before sudo installs it.
func unix(label, file string) download {
	const place = "sudo mkdir -p /usr/local/bin && sudo install "
	return download{label, file, `tmp=$(mktemp) && curl -fL -o "$tmp" ` + newest + file + " && " + place + `"$tmp" /usr/local/bin/oopsdex && rm "$tmp"`,
		place + "~/Downloads/" + file + " /usr/local/bin/oopsdex"}
}

var systems = []system{
	{"windows", "Windows", "PowerShell", []download{
		windows("Most computers", "oopsdex_windows_amd64.exe"),
		windows("ARM computers", "oopsdex_windows_arm64.exe"),
	}, "Oopsdex isn't signed yet, so Windows may warn you the first time. Choose More info, then Run anyway.",
		newest + "Oopsdex-setup.exe", "macOS and Linux"},
	{"macos", "macOS", "Terminal", []download{
		unix("Apple chip (M1 or newer)", "oopsdex_darwin_arm64"),
		unix("Intel chip", "oopsdex_darwin_amd64"),
	}, "Oopsdex isn't signed yet, so macOS may block it the first time. Allow it in System Settings, under Privacy & Security.",
		newest + "Oopsdex.dmg", "Windows and Linux"},
	{"linux", "Linux", "a terminal", []download{
		unix("Most computers", "oopsdex_linux_amd64"),
		unix("ARM computers", "oopsdex_linux_arm64"),
	}, "", "#download", "Windows and macOS"},
}
