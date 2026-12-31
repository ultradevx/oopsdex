package project

import (
	"os/exec"
	"syscall"
)

// hideWindow is for the app: it has no terminal, so Windows would open a black window for Git.
func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
