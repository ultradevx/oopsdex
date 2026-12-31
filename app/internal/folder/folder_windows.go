package folder

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// Show opens the folder of a file in the Explorer, and marks the file.
func Show(file string) error {
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
	// The Explorer has its own rules for " and spaces. A name on Windows can't have a ". And it doesn't
	// know the long way to write a path.
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + strings.TrimPrefix(file, `\\?\`) + `"`}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // it says that it failed even if it didn't
	return nil
}
