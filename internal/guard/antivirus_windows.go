package guard

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// defenderOptions let Microsoft Defender look at a file or a folder. It only reports: with -DisableRemediation,
// it doesn't delete anything.
func defenderOptions(what string) []string {
	return []string{"-Scan", "-ScanType", "3", "-File", what, "-DisableRemediation"}
}

func hasScanner() bool { return true }

func noDefender() Scan {
	return Scan{Problem: "Microsoft Defender isn't on this computer. If you have another antivirus program, scan the file with it.", NoAntivirus: true}
}

// scan asks Microsoft Defender about one file. If it gives no answer, maybe another antivirus program is on.
func scan(ctx context.Context, file string, size int64) Scan {
	s := scanDefender(ctx, file)
	if s.NoAntivirus && ctx.Err() == nil {
		return askOthers(ctx, file, size, s)
	}
	return s
}

func scanDefender(ctx context.Context, file string) Scan {
	program := defender()
	if program == "" {
		return noDefender()
	}
	out, code, err := ask(ctx, program, defenderOptions(file)...)
	if err != nil {
		return notLooked(defenderName, err)
	}
	return readDefender(out, code, file)
}

// defender finds the newest MpCmdRun.exe. Windows keeps the older versions too. It asks Windows for the
// folders: without the variable PROGRAMDATA, their names would lead into the current folder.
func defender() string {
	if data, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0); err == nil && filepath.IsAbs(data) {
		platform := filepath.Join(data, `Microsoft\Windows Defender\Platform`)
		var versions []string
		folders, _ := os.ReadDir(platform)
		for _, f := range folders {
			if isFile(filepath.Join(platform, f.Name(), "MpCmdRun.exe")) {
				versions = append(versions, f.Name())
			}
		}
		if newest := newestVersion(versions); newest != "" {
			return filepath.Join(platform, newest, "MpCmdRun.exe")
		}
	}
	if programs, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0); err == nil && filepath.IsAbs(programs) {
		if program := filepath.Join(programs, `Windows Defender\MpCmdRun.exe`); isFile(program) {
			return program
		}
	}
	return ""
}
