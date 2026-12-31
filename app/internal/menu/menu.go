// Package menu puts "Check with Oopsdex" into the menu that comes with the right mouse button on a file or a folder.
// That is only for Windows. The uninstaller removes the same keys, see build/windows/installer.nsi.
package menu

import (
	"fmt"
	"strings"
)

// Check is the argument in front of the file that somebody chose.
const Check = "--check"

// text is what somebody sees in the menu.
const text = "Check with Oopsdex"

// command is what Windows starts. It puts the path in the place of %1, and a path can't have a ".
func command(program string) (string, error) {
	if strings.ContainsAny(program, `"%`) {
		return "", fmt.Errorf("Windows can't start a program with this path from a menu: %s", program)
	}
	return `"` + program + `" ` + Check + ` "%1"`, nil
}
