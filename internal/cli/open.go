package cli

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"

	"github.com/ultradevx/oopsdex/internal/dashboard"
)

// openPage opens the address with browse. If no browser can be opened, it prints the
// address, so the person can copy it.
func openPage(address string, browse func(string) error, stdout io.Writer) error {
	if browse == nil {
		browse = openInBrowser
	}
	if err := browse(address); err != nil {
		fmt.Fprintln(stdout)
		dashboard.Title(stdout, dashboard.Careful, "No browser could be opened. Open this address:")
		dashboard.Place(stdout, address)
	}
	return nil
}

// openInBrowser opens the address with the program that this system uses for it. It starts
// the program and does not wait for it: a terminal browser, started by xdg-open without a
// GUI, would otherwise keep the CLI from finishing.
func openInBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", address)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	return cmd.Start()
}
