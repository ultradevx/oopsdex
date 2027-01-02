//go:build !windows

package newer

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// afterThis starts a program when this one has ended. Two can't run at the same time.
func afterThis(env []string, command ...string) error {
	const wait = `n=0; while kill -0 "$1" 2>/dev/null && [ $n -lt 150 ]; do sleep 0.2; n=$((n+1)); done; shift; exec "$@"`
	cmd := exec.Command("/bin/sh", append([]string{"-c", wait, "sh", strconv.Itoa(os.Getpid())}, command...)...)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // it stays when this program ends
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
