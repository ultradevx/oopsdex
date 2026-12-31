//go:build !windows

package guard

import "path/filepath"

// realPath follows every link.
func realPath(path string) (string, error) { return filepath.EvalSymlinks(path) }
