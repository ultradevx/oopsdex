package guard

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// realPath follows every link, also junctions, which filepath.EvalSymlinks leaves alone.
func realPath(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	name := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(windows.Handle(file.Fd()), &name[0], uint32(len(name)), 0)
	if err != nil {
		return "", err
	}
	real := windows.UTF16ToString(name[:n])
	if rest, ok := strings.CutPrefix(real, `\\?\UNC\`); ok {
		return `\\` + rest, nil
	}
	return strings.TrimPrefix(real, `\\?\`), nil
}
