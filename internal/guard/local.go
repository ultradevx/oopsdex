package guard

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var errNetwork = errors.New("the file is on another computer")

// stat is os.Stat, but never for a file on another computer: Windows would connect to it at each
// look, and tell it the name of the user. That other computer can also take very long to answer.
func stat(file string) (os.FileInfo, error) {
	if onNetwork(file, runtime.GOOS == "windows") || networkDrive(file) {
		return nil, errNetwork
	}
	return os.Stat(file)
}

// OnThisComputer says whether a program is a normal file with a full path on this computer.
func OnThisComputer(program string) bool {
	if !strings.HasPrefix(program, "/") && (len(program) < 3 || program[1] != ':' || program[2] != '\\' && program[2] != '/') {
		return false
	}
	info, err := stat(program)
	return err == nil && info.Mode().IsRegular()
}

// ChangedAt is when a program on this computer was changed, or zero. Everybody can write another time into a file, so this
// helps to remember something, and proves nothing. Some makers write the same old date into all their files, so a time
// before 1990 doesn't count.
func ChangedAt(program string) time.Time {
	if !OnThisComputer(program) {
		return time.Time{}
	}
	info, err := stat(program)
	if err != nil || info.ModTime().Year() < 1990 {
		return time.Time{}
	}
	return info.ModTime()
}

// FolderOnThisComputer gives the real place of a folder, without the links that lead there. It is an error if this isn't
// a folder, or if it is on another computer.
func FolderOnThisComputer(folder string) (string, error) {
	away := func(err error) error {
		if errors.Is(err, errNetwork) {
			return errFolderAway
		}
		return err
	}
	if _, err := stat(folder); err != nil {
		return "", away(err)
	}
	real, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", err
	}
	info, err := stat(real)
	if err != nil {
		return "", away(err)
	}
	if !info.IsDir() {
		return "", errNoFolder
	}
	return filepath.Abs(real)
}

var (
	errNoFolder   = errors.New("this isn't a folder")
	errFolderAway = errors.New("this folder is on another computer, and Oopsdex only reads what is on this one")
)

// onNetwork says whether a path like \\203.0.113.24\share\x.exe leads to another computer.
func onNetwork(file string, windows bool) bool {
	p := file
	if windows { // both signs are the same there
		p = strings.ReplaceAll(file, "/", `\`)
	}
	// C:\x can also be written as \\?\C:\x. But \\?\UNC\ and most others are something else.
	for _, start := range []string{`\\?\`, `\\.\`} {
		if rest, ok := strings.CutPrefix(p, start); ok {
			return len(rest) < 2 || rest[1] != ':'
		}
	}
	return strings.HasPrefix(p, `\\`)
}
