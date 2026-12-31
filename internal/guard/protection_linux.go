package guard

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

func protectionLooks() ([]look, []string) {
	l := thisLinux()
	return []look{
		{"antivirus", "Antivirus program", l.antivirus},
		{"firewall", "Firewall", l.firewall},
		{"updates", "Updates", l.updates},
		{"disk", "Disk encryption", l.disk},
		{"login", "Login", l.login},
	}, l.kinds()
}

func thisLinux() linuxComputer {
	home, _ := os.UserHomeDir()
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	return linuxComputer{root: "/", home: home, now: time.Now(), run: runLinux, find: installed}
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
