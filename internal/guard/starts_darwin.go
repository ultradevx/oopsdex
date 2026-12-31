package guard

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Starts gives the programs that macOS starts by itself, except the ones of macOS. unread has the
// places that need an administrator.
func Starts() (starts []Start, unread []string) {
	home, _ := os.UserHomeDir()
	for _, folder := range []string{filepath.Join(home, "Library/LaunchAgents"), "/Library/LaunchAgents", "/Library/LaunchDaemons"} {
		files, _ := filepath.Glob(filepath.Join(folder, "*.plist"))
		for _, f := range files {
			data, err := os.ReadFile(f)
			if bytes.HasPrefix(data, []byte("bplist")) {
				data, err = exec.Command("plutil", "-convert", "xml1", "-o", "-", f).Output()
			}
			if err != nil {
				unread = append(unread, f)
				continue
			}
			label, command := readPlist(data)
			if len(command) == 0 {
				continue
			}
			if label == "" {
				label = strings.TrimSuffix(filepath.Base(f), ".plist")
			}
			starts = append(starts, Start{Name: label, Command: strings.Join(command, " "), Program: command[0], Script: scriptOf(command), From: f, Signed: signedOnce(command[0], signed)})
		}
	}
	if out, err := exec.Command("crontab", "-l").Output(); err == nil {
		for _, command := range readCron(out, false) {
			if w := words(command); len(w) > 0 {
				starts = append(starts, Start{Name: baseName(w[0]), Command: command, Program: w[0], Script: scriptIn(command), From: "crontab", Signed: signedOnce(w[0], signed)})
			}
		}
	}
	return starts, unread
}

// signed asks macOS who signed a program. A program that is only signed for this computer has no
// maker, so it counts as unsigned.
func signed(program string) Signed {
	if info, err := os.Stat(program); err != nil || info.IsDir() {
		return Unknown
	}
	s, _ := codesigned(context.Background(), program)
	return s
}
