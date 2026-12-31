package guard

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// scan asks Microsoft Defender. It only reports: with -DisableRemediation, it doesn't delete the file.
func scan(ctx context.Context, file string, _ int64) Scan {
	program := defender()
	if program == "" {
		return Scan{Problem: "Microsoft Defender isn't on this computer. If you have another antivirus program, scan the file with it."}
	}
	out, code, err := ask(ctx, program, "-Scan", "-ScanType", "3", "-File", file, "-DisableRemediation")
	if err != nil {
		return notLooked(defenderName, err)
	}
	return readDefender(out, code)
}

// defender finds the newest MpCmdRun.exe. Windows keeps the older versions too.
func defender() string {
	platform := filepath.Join(os.Getenv("PROGRAMDATA"), `Microsoft\Windows Defender\Platform`)
	var versions []string
	folders, _ := os.ReadDir(platform)
	for _, f := range folders {
		if _, err := os.Stat(filepath.Join(platform, f.Name(), "MpCmdRun.exe")); err == nil {
			versions = append(versions, f.Name())
		}
	}
	if newest := newestVersion(versions); newest != "" {
		return filepath.Join(platform, newest, "MpCmdRun.exe")
	}
	if program := filepath.Join(os.Getenv("PROGRAMFILES"), `Windows Defender\MpCmdRun.exe`); isFile(program) {
		return program
	}
	return ""
}
