//go:build !linux && !darwin && !windows

package guard

import (
	"io/fs"
	"os"
	"path/filepath"
)

// process is a program that runs right now.
type process struct {
	pid  int
	file string
	why  Reason
}

func running() (list []process, unread []string) { return nil, []string{"the running programs"} }
func disksNow() disks                            { return disks{} }
func cloudOnly(fs.FileInfo) bool                 { return false }

func userFolders() (downloads, desktop string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", ""
	}
	return filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop")
}
