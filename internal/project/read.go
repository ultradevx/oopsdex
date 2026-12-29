package project

import (
	"errors"
	"io"
	"os"
)

var errNotNormal = errors.New("it isn't a normal file, or it is too big")

// ReadFile reads a file that is chosen by its name. It doesn't read devices, pipes or files
// larger than most: a project from the internet can have a link with the name package.json
// that leads to /dev/zero, which never ends.
func ReadFile(file string, most int64) ([]byte, error) {
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > most {
		return nil, errNotNormal
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// The size is fixed here, so a file that grows can't keep us reading.
	return io.ReadAll(io.LimitReader(f, info.Size()))
}
