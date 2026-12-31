//go:build !windows

package guard

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
)

func hideWindow(*exec.Cmd) {}

const (
	// clamMost is the largest file that ClamAV can look at.
	clamMost = 2000 << 20
	// clamServiceMost is the smallest limit that its service has if nobody changed it. It says nothing about
	// a file that is larger, as if it was fine.
	clamServiceMost = 25 << 20
)

// scan asks ClamAV, if it is installed. Its service answers at once, and the program without the service
// needs some time to start.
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
	last := Scan{By: clamName, Problem: "The file is too big for the service of ClamAV, and the program clamscan isn't installed."}
	if service != "" && size <= clamServiceMost {
		// With --fdpass, the service can also read a file that belongs only to this user.
		out, code, err := ask(ctx, service, "--fdpass", "--no-summary", "--infected", file)
		if err != nil {
			last = notLooked(clamName, err)
		} else if last = readClam(out, code); last.Looked {
			return last
		}
	}
	if program == "" || ctx.Err() != nil {
		return last
	}
	// Without the limits, it would leave out what is too big, and say nothing about it.
	out, code, err := ask(ctx, program, "--no-summary", "--infected", "--recursive",
		"--max-filesize=2000M", "--max-scansize=2000M", "--max-scantime=0", "--alert-exceeds-max=yes", file)
	if err != nil {
		return notLooked(clamName, err)
	}
	return readClam(out, code)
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
