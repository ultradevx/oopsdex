package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Starts gives the programs that Linux starts by itself: with the desktop, with systemd and with
// cron. unread has the places that need an administrator.
func Starts() (starts []Start, unread []string) {
	home, _ := os.UserHomeDir()
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	r := unixReader{}
	r.desktop(filepath.Join(config, "autostart"))
	r.desktop("/etc/xdg/autostart")
	for _, folder := range []string{filepath.Join(config, "systemd/user"), filepath.Join(home, ".local/share/systemd/user"), "/etc/systemd/user", "/etc/systemd/system"} {
		r.units(folder)
	}
	if out, err := exec.Command("crontab", "-l").Output(); err == nil {
		r.cron("crontab", out, false)
	}
	r.cronFile("/etc/crontab")
	files, _ := filepath.Glob("/etc/cron.d/*")
	for _, f := range files {
		r.cronFile(f)
	}
	return r.starts, r.unread
}

type unixReader struct {
	starts []Start
	unread []string
}

func (r *unixReader) read(file string) []byte {
	data, err := os.ReadFile(file)
	if os.IsPermission(err) {
		r.unread = append(r.unread, file)
	}
	return data
}

func (r *unixReader) add(name, command, from string) {
	program := ""
	if w := words(command); len(w) > 0 {
		program = w[0]
	}
	r.starts = append(r.starts, Start{Name: name, Command: command, Program: program, Script: scriptIn(command), From: from})
}

func (r *unixReader) desktop(folder string) {
	files, _ := filepath.Glob(filepath.Join(folder, "*.desktop"))
	for _, f := range files {
		if name, command, on := readDesktop(r.read(f)); on {
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(f), ".desktop")
			}
			r.add(name, command, f)
		}
	}
}

func (r *unixReader) units(folder string) {
	files, _ := filepath.Glob(filepath.Join(folder, "*.service"))
	for _, f := range files {
		for _, command := range readUnit(r.read(f)) {
			r.add(strings.TrimSuffix(filepath.Base(f), ".service"), command, f)
		}
	}
}

func (r *unixReader) cronFile(file string) { r.cron(file, r.read(file), true) }

func (r *unixReader) cron(from string, data []byte, system bool) {
	for _, command := range readCron(data, system) {
		name := ""
		if w := words(command); len(w) > 0 {
			name = baseName(w[0])
		}
		r.add(name, command, from)
	}
}
