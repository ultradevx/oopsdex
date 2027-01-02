//go:build !windows

package guard

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func hideWindow(*exec.Cmd) {}

// clamMost is the largest file that ClamAV can look at.
const clamMost = 2000 << 20

// clamLimits are the options of clamscan. Without them, it would leave out what is too big or in too many folders,
// and say nothing about it.
var clamLimits = []string{"--recursive", "--max-dir-recursion=1000", "--max-files=0",
	"--max-filesize=2000M", "--max-scansize=2000M", "--max-scantime=0", "--alert-exceeds-max=yes", "--alert-encrypted=yes"}

const clamService = "The service of ClamAV leaves out what is too big for it, and doesn't say so. With the program clamscan, Oopsdex can ask about the whole file, but it isn't installed."

func noClam() Scan {
	problem := "Oopsdex can ask ClamAV, but it isn't installed on this computer."
	if runtime.GOOS == "darwin" {
		problem += " macOS looks at a program itself when it starts for the first time, but it can't be asked before."
	}
	return Scan{Problem: problem, NoAntivirus: true}
}

// scan asks ClamAV, if it is installed. Its service answers at once, but only its word about malware counts:
// it leaves out what is too big, also in a small archive, and says nothing about that. The program clamscan
// says it, but needs some time to start.
func scan(ctx context.Context, file string, size int64) Scan {
	if info, err := os.Lstat(file); err == nil && info.IsDir() { // an app, which has many files
		var said Scan
		it := &item{file: file, info: info, app: true}
		scanMany(ctx, questions{items: []*item{it}, limit: scanLimit, starts: func(string, string) {}, now: func(string) {}, answer: func(_ *item, s Scan) { said = s }})
		return said
	}
	service, program := installed("clamdscan"), installed("clamscan")
	switch {
	case service == "" && program == "":
		return noClam()
	case size > clamMost:
		return Scan{By: clamName, Problem: clamBig}
	}
	var quick Scan
	if service != "" {
		// With --fdpass, the service can also read a file that belongs only to this user.
		if quick = askClam(ctx, file, service, "--fdpass"); quick.Found {
			return quick
		}
		if quick.Looked {
			quick = Scan{By: clamName, Partly: true, Problem: clamService}
		}
	}
	if program == "" || ctx.Err() != nil {
		return quick
	}
	s := askClam(ctx, file, program, clamLimits...)
	s.Partly = s.Partly || quick.Partly && !s.Looked
	return s
}

func askClam(ctx context.Context, file, program string, options ...string) Scan {
	out, code, err := ask(ctx, program, append(options, "--no-summary", "--infected", file)...)
	if err != nil {
		return notLooked(clamName, err)
	}
	return readClam(out, code, file)
}

// hasScanner says whether Oopsdex can ask an antivirus program about files.
func hasScanner() bool { return installed("clamscan") != "" || installed("clamdscan") != "" }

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
