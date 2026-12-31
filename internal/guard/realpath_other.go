//go:build !windows

package guard

import "path/filepath"

// realPath follows every link. It never asks another computer.
func realPath(path string) (string, error) {
	if _, err := stat(path); err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}
