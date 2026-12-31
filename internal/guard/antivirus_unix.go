//go:build !windows

package guard

import (
	"context"
	"io/fs"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func hideWindow(*exec.Cmd) {}

// clamMost is the largest file that ClamAV can look at.
const clamMost = 2000 << 20

// scan asks ClamAV, if it is installed. Its service answers at once, but only its word about malware counts:
// it leaves out what is too big, also in a small archive, and says nothing about that. The program clamscan
// says it, but needs some time to start.
func scan(ctx context.Context, file string, size int64) Scan {
	service, program := installed("clamdscan"), installed("clamscan")
	switch {
	case service == "" && program == "":
		problem := "Oopsdex can ask ClamAV, but it isn't installed on this computer."
		if runtime.GOOS == "darwin" {
			problem += " macOS looks at a program itself when it starts for the first time, but it can't be asked before."
		}
		return Scan{Problem: problem}
	case size > clamMost:
		return Scan{By: clamName, Problem: "The file is too big for ClamAV."}
	}
	var quick Scan
	if service != "" {
		// With --fdpass, the service can also read a file that belongs only to this user.
		if quick = askClam(ctx, file, service, "--fdpass"); quick.Found {
			return quick
		}
		if quick.Looked {
			quick = Scan{By: clamName, Partly: true, Problem: "The service of ClamAV leaves out what is too big for it, and doesn't say so. With the program clamscan, Oopsdex can ask about the whole file, but it isn't installed."}
		}
	}
	if program == "" || ctx.Err() != nil {
		return quick
	}
	// Without the limits, it would leave out what is too big or in too many folders, and say nothing about it.
	s := askClam(ctx, file, program, "--recursive", "--max-dir-recursion=1000", "--max-files=0",
		"--max-filesize=2000M", "--max-scansize=2000M", "--max-scantime=0", "--alert-exceeds-max=yes", "--alert-encrypted=yes")
	s.Partly = s.Partly || quick.Partly && !s.Looked
	return s
}

func askClam(ctx context.Context, file, program string, options ...string) Scan {
	out, code, err := ask(ctx, program, append(options, "--no-summary", "--infected", file)...)
	if err != nil {
		return notLooked(clamName, err)
	}
	return readClam(out, code, file, code != 0 && hasBrokenNames(file))
}

// hasBrokenNames says whether a file in a folder has a line break in its name.
func hasBrokenNames(folder string) bool {
	broken := false
	filepath.WalkDir(folder, func(file string, _ fs.DirEntry, _ error) error {
		if file != folder && strings.ContainsAny(filepath.Base(file), "\r\n") {
			broken = true
			return filepath.SkipAll
		}
		return nil // it only leaves out what it can't read
	})
	return broken
}

// installed finds a program. An app that somebody starts from the Dock doesn't know the folders of Homebrew.
func installed(name string) string {
	if program, err := exec.LookPath(name); err == nil {
		return program
	}
	for _, folder := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin"} {
		if program := filepath.Join(folder, name); isFile(program) {
			return program
		}
	}
	return ""
}
