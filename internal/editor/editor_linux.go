package editor

import "os/exec"

// places are the command that the packages of VS Code put on the PATH, like /usr/bin/code or /snap/bin/code. Cursor
// isn't here yet, see editor_darwin.go.
func places() []place { return []place{{"VS Code", look("code")}} }

// look gives the file of a command, or "".
func look(command string) string {
	file, err := exec.LookPath(command)
	if err != nil {
		return ""
	}
	return file
}
