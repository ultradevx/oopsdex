package folder

import "os/exec"

// Show opens the folder of a file in the Finder, and marks the file.
func Show(file string) error { return start(exec.Command("/usr/bin/open", "-R", file)) }
