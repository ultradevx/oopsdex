package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// systemFolders are the folders of each system where nothing may be moved away. Without a file there, the
// computer maybe doesn't start any more.
var systemFolders = map[string][]string{
	"linux":  {"/bin", "/sbin", "/lib", "/lib32", "/lib64", "/libx32", "/usr", "/boot", "/etc", "/proc", "/sys", "/dev"},
	"darwin": {"/System", "/Library/Apple", "/bin", "/sbin", "/usr", "/etc", "/private/etc", "/private/var/db", "/dev"},
	// Without the letter of the disk.
	"windows": {`\Windows`, `\Boot`, `\EFI`, `\Recovery`, `\System Volume Information`, `\$Recycle.Bin`, `\bootmgr`, `\pagefile.sys`, `\hiberfil.sys`, `\swapfile.sys`,
		`\ProgramData\Microsoft\Windows Defender`, `\Program Files\Windows Defender`, `\Program Files\WindowsApps`},
}

// notSystem are folders in these where every program can put files.
var notSystem = []string{"/usr/local", `\Windows\Temp`}

// adminShare is the way over the network to a disk, like \\server\C$. It can also lead to this computer.
var adminShare = regexp.MustCompile(`^\\\\[^\\]+\\([A-Za-z])\$(\\.*)?$`)

// usualPath writes the other forms of a Windows path in the usual way: \\?\C:\a, \\.\C:\a and \??\C:\a are all C:\a.
func usualPath(system, file string) string {
	if system != "windows" {
		return file
	}
	file = strings.ReplaceAll(file, "/", `\`)
	for _, start := range []string{`\\?\`, `\\.\`, `\??\`} {
		if rest, ok := strings.CutPrefix(file, start); ok {
			file = rest
			if len(rest) >= 4 && strings.EqualFold(rest[:4], `UNC\`) {
				file = `\\` + rest[4:]
			}
			break
		}
	}
	if m := adminShare.FindStringSubmatch(file); m != nil {
		file = m[1] + ":" + m[2]
	}
	return file
}

// oddPath says whether nobody can see from a Windows path where it leads, like \\?\GLOBALROOT\Device or \\localhost\share.
func oddPath(system, file string) bool {
	if system != "windows" {
		return false
	}
	file = usualPath(system, file)
	if rest, ok := strings.CutPrefix(file, `\\`); ok {
		server, _, _ := strings.Cut(strings.ToLower(rest), `\`)
		own := strings.ToLower(os.Getenv("COMPUTERNAME"))
		return server == "" || server == "localhost" || strings.HasPrefix(server, "127.") || strings.Contains(server, "--1.ipv6-literal") || server == own ||
			own != "" && strings.HasPrefix(server, own+".") || strings.Contains(rest, ":")
	}
	return len(file) < 3 || file[1] != ':' || file[2] != '\\' || strings.Contains(file[2:], ":")
}

// isSystemFile says whether a file belongs to the system. windowsFolder is only for Windows, where it can have
// another name.
func isSystemFile(system, file, windowsFolder string) bool {
	file = usualPath(system, file)
	in := func(folder string) bool { return inFolder(system, folder, file) }
	if system == "windows" {
		if windowsFolder != "" && in(windowsFolder) && !in(windowsFolder+`\Temp`) {
			return true
		}
		if len(file) > 2 && file[1] == ':' {
			file = file[2:]
		}
	}
	return slices.ContainsFunc(systemFolders[system], in) && !slices.ContainsFunc(notSystem, in)
}

// inFolder says whether a file is a folder or somewhere in it. The path can be from any system.
func inFolder(system, folder, file string) bool {
	if system != "linux" { // capital letters don't matter
		folder, file = strings.ToLower(folder), strings.ToLower(file)
	}
	rest, ok := strings.CutPrefix(file, folder)
	return ok && (rest == "" || rest[0] == '/' || rest[0] == '\\')
}

// ownFiles are what an installation puts into a folder called oopsdex. Other files there can be from somebody else.
var ownFiles = strings.Fields("oopsdex oopsdex.exe oopsdex-app oopsdex-app.exe uninstall.exe")

// isOwnFile says whether a file belongs to Oopsdex: the program that runs, the files of its installation, and the
// folder with the quarantine.
func isOwnFile(file, data string) bool {
	for _, folder := range []string{data, real(data)} {
		if inFolder(runtime.GOOS, folder, file) {
			return true
		}
	}
	own, err := os.Executable()
	if err != nil {
		return false
	}
	own = real(own)
	a, errA := os.Stat(own)
	b, errB := os.Stat(file)
	return errA == nil && errB == nil && os.SameFile(a, b) || isInstalled(runtime.GOOS, own, file)
}

// isInstalled says whether a file was installed together with the program own.
func isInstalled(system, own, file string) bool {
	folder := filepath.Dir(own)
	if strings.EqualFold(filepath.Base(folder), "oopsdex") && strings.EqualFold(filepath.Dir(file), folder) {
		return slices.Contains(ownFiles, strings.ToLower(filepath.Base(file)))
	}
	for ; folder != filepath.Dir(folder); folder = filepath.Dir(folder) {
		if strings.EqualFold(filepath.Base(folder), "oopsdex.app") {
			return inFolder(system, folder, file)
		}
	}
	return false
}

// real follows links, if that is possible.
func real(name string) string {
	if to, err := filepath.EvalSymlinks(name); err == nil {
		return to
	}
	return name
}
