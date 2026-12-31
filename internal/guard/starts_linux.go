package guard

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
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
	if out, err := output(nil, "crontab", "-l"); err == nil {
		r.cron("crontab", out, false)
	} else if err == errSlow {
		r.unread = append(r.unread, "crontab")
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

// maxStart is the largest file that is read. The real ones have a few lines.
const maxStart = 1 << 20

// read reads only normal files. Somebody can put a pipe there, which never answers, or a link to
// /dev/zero, which never ends.
func (r *unixReader) read(file string) []byte {
	data, err := project.ReadFile(file, maxStart)
	if err != nil && !errors.Is(err, os.ErrNotExist) && !isOff(file) {
		r.unread = append(r.unread, file)
	}
	return data
}

// isOff says whether a file is a link to /dev/null. This is how systemd turns a service off.
func isOff(file string) bool {
	info, err := os.Stat(file)
	null, err2 := os.Stat(os.DevNull)
	return err == nil && err2 == nil && os.SameFile(info, null)
}

func (r *unixReader) add(name, command, from string) {
	program := ""
	if w := words(command); len(w) > 0 {
		program = w[0]
	}
	r.starts = append(r.starts, Start{Name: name, Command: command, Program: program, From: from})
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
