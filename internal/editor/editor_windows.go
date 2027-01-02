package editor

import (
	"os"
	"path/filepath"
)

// places are where the installers of VS Code and Cursor put them: for one person, or for everybody. It is the program
// itself, and not code.cmd: cmd.exe would read a & or a % in the name of a file.
func places() []place {
	var out []place
	for _, e := range []place{{"VS Code", `Microsoft VS Code\Code.exe`}, {"Cursor", `cursor\Cursor.exe`}} {
		for _, folder := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles")} {
			out = append(out, place{e.name, filepath.Join(folder, e.program)})
		}
	}
	return out
}
