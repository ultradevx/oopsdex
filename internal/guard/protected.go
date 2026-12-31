package guard

import (
	"os"
	"path/filepath"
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

// isSystemFile says whether a file belongs to the system. windowsFolder is only for Windows, where it can have
// another name.
func isSystemFile(system, file, windowsFolder string) bool {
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

// isOwnFile says whether a file belongs to Oopsdex: the program that runs, what is next to it in its own folder,
// and the folder with the quarantine.
func isOwnFile(file, data string) bool {
	if inFolder(runtime.GOOS, data, file) {
		return true
	}
	own, err := os.Executable()
	if err != nil {
		return false
	}
	if real, err := filepath.EvalSymlinks(own); err == nil {
		own = real
	}
	a, errA := os.Stat(own)
	b, errB := os.Stat(file)
	if errA == nil && errB == nil && os.SameFile(a, b) {
		return true
	}
	home, _ := os.UserHomeDir()
	if folder := filepath.Dir(own); strings.EqualFold(filepath.Base(folder), "oopsdex") && folder != home {
		return inFolder(runtime.GOOS, folder, file)
	}
	for folder := filepath.Dir(own); folder != filepath.Dir(folder); folder = filepath.Dir(folder) {
		if strings.EqualFold(filepath.Base(folder), "oopsdex.app") {
			return inFolder(runtime.GOOS, folder, file)
		}
	}
	return false
}
