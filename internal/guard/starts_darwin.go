package guard

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// maxStart is the largest file that is read. The real ones have a few lines.
const maxStart = 1 << 20

// Starts gives the programs that macOS starts by itself, except the ones of macOS. unread has the
// places that need an administrator.
func Starts() (starts []Start, unread []string) {
	home, _ := os.UserHomeDir()
	for _, folder := range []string{filepath.Join(home, "Library/LaunchAgents"), "/Library/LaunchAgents", "/Library/LaunchDaemons"} {
		for _, f := range filesIn(folder, ".plist", &unread) {
			data, err := project.ReadFile(f, maxStart) // no pipe, which never answers
			if bytes.HasPrefix(data, []byte("bplist")) {
				data, err = output(nil, "plutil", "-convert", "xml1", "-o", "-", f)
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
	if out, err := output(nil, "crontab", "-l"); err == nil {
		for _, command := range readCron(out, false) {
			if w := words(command); len(w) > 0 {
				starts = append(starts, Start{Name: baseName(w[0]), Command: command, Program: w[0], Script: scriptIn(command), From: "crontab", Signed: signedOnce(w[0], signed)})
			}
		}
	} else if err == errSlow {
		unread = append(unread, "crontab")
	}
	return starts, unread
}

// signed asks macOS who signed a program. A program that is only signed for this computer has no
// maker, so it counts as unsigned.
func signed(program string) Signed {
	if info, err := stat(program); err != nil || info.IsDir() {
		return Unknown
	}
	ctx, stop := context.WithTimeout(context.Background(), longest)
	defer stop()
	s, _ := codesigned(ctx, program)
	if ctx.Err() != nil {
		return Unknown // it was too slow, which says nothing about the program
	}
	return s
}
