package editor

import (
	"os"
	"path/filepath"
)

// places are the command of VS Code in its app, in the Applications of the home folder or of the computer. It is the same
// command as in the terminal, and it gives the arguments on as they are. Cursor isn't here yet: here, Oopsdex would need
// its command, which changed in newer versions, and nobody tried it.
func places() []place {
	home, _ := os.UserHomeDir()
	var out []place
	for _, folder := range []string{filepath.Join(home, "Applications"), "/Applications"} {
		out = append(out, place{"VS Code", filepath.Join(folder, "Visual Studio Code.app", "Contents", "Resources", "app", "bin", "code")})
	}
	return out
}
