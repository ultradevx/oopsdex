//go:build !windows

package remove

import "errors"

// UserPath is only for Windows. The packages for Linux and macOS don't bring the program for the terminal.
func UserPath(folder string, on bool) error { return errors.New("only on Windows") }
