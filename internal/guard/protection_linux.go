package guard

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

func protectionLooks() ([]look, []string) {
	home, _ := os.UserHomeDir()
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	l := linuxComputer{root: "/", home: home, now: time.Now(), run: runLinux}
	return []look{
		{"antivirus", "Antivirus program", l.antivirus},
		{"firewall", "Firewall", l.firewall},
		{"updates", "Updates", l.updates},
		{"disk", "Disk encryption", l.disk},
		{"login", "Login", l.login},
	}, l.kinds()
}

// runLinux only takes programs from the folders of the system, never from a folder that somebody put in PATH.
func runLinux(ctx context.Context, name string, args ...string) string {
	for _, folder := range []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin", "/run/current-system/sw/bin"} {
		if program := filepath.Join(folder, name); isFile(program) {
			out, _ := askSystem(ctx, program, args...)
			return out
		}
	}
	return ""
}
