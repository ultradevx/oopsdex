package newer

import (
	"context"
	"os/exec"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

// possible has nothing to ask: Oopsdex is in a folder of the user.
func possible(remove.Program) error { return nil }

// install starts the installer without its pages. It asks this app to end, keeps everything that somebody chose, and
// opens the new app. See build/windows/installer.nsi.
func install(_ context.Context, _ Options, file, _ string) error {
	cmd := exec.Command(file, "/S", "/OPEN")
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
