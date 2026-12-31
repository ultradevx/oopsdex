package startup

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// DesktopFile is the name of the entry on Linux. The packages remove this file, see app/build.
const DesktopFile = "oopsdex-app.desktop"

// onLinux isn't in startup_linux.go, so that its tests run on every system.
func onLinux(program, config string) *Startup {
	entry := filepath.Join(config, "autostart", DesktopFile)
	return &Startup{program: program, place: file(entry), content: desktopEntry, start: func(program string) guard.Start {
		return guard.Start{Name: name, Command: desktopCommand(program), From: entry}
	}}
}

// desktopEntry is the content of the file. With TryExec, the desktop leaves the entry out when the
// program is gone.
func desktopEntry(program string) (string, error) {
	if strings.ContainsFunc(program, unicode.IsControl) {
		return "", fmt.Errorf("the name of the folder has a sign that %s can't have: %q", DesktopFile, program)
	}
	// There are rules for these two, but GLib and systemd don't follow them, so nothing would start.
	if strings.ContainsAny(program, `%\`) {
		return "", Advice(`Linux can't start a program with % or \ in its path. Move Oopsdex to a folder without these signs, or rename it.`)
	}
	return `[Desktop Entry]
Type=Application
Name=` + name + `
Comment=Shows what is new on your computer
TryExec=` + program + `
Exec=` + desktopCommand(program) + `
Icon=oopsdex-app
Terminal=false
X-GNOME-Autostart-enabled=true
`, nil
}

// desktopCommand writes a path so that the desktop reads it as one word. It needs two steps: first
// the rules for a command, then the rules for a text in such a file, where \ is \\.
// https://specifications.freedesktop.org/desktop-entry-spec/latest/exec-variables.html
func desktopCommand(program string) string {
	quoted := strings.NewReplacer(`"`, `\"`, "`", "\\`", `$`, `\$`).Replace(program)
	if quoted != program || strings.ContainsAny(program, " \t'><~|&;*?#()") {
		quoted = `"` + strings.ReplaceAll(quoted, `\`, `\\`) + `"`
	}
	return quoted + " " + Hidden
}
