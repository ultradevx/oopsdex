//go:build !linux && !darwin

package hook

import "errors"

var errSystem = errors.New("the hook works on Linux and macOS, and in WSL on Windows")

// Ready says whether Start can work here.
func Ready() error { return errSystem }

// Start runs the shell in a terminal of its own.
func Start(...string) (int, error) { return 0, errSystem }
