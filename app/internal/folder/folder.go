// Package folder shows a file in the file manager of the system. It never starts the file: what
// somebody wants to see here can be malware.
package folder

import (
	"fmt"
	"os/exec"
	"time"
)

// start runs a file manager. Some of them only end when somebody closes their window, so it doesn't
// wait for the end. One that can't start at all ends at once.
func start(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			return fmt.Errorf("%s: %w", cmd.Path, err)
		}
	case <-time.After(2 * time.Second):
	}
	return nil
}
