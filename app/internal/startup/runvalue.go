package startup

import (
	"fmt"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// runKey is the place in the registry for programs that start when this user logs in. The
// uninstaller removes the value, see app/build.
const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// onWindows isn't in startup_windows.go, so that its tests run on every system.
func onWindows(program string, registry place) *Startup {
	return &Startup{program: program, place: registry, content: runCommand, start: func(program string) guard.Start {
		command, _ := runCommand(program)
		return guard.Start{Name: name, Command: command, From: `HKCU\` + runKey}
	}}
}

func runCommand(program string) (string, error) {
	if strings.Contains(program, `"`) {
		return "", fmt.Errorf("Windows has no file with this name: %s", program)
	}
	return `"` + program + `" ` + Hidden, nil
}
