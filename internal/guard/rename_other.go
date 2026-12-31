//go:build !linux && !darwin && !windows

package guard

import (
	"errors"
	"os"
)

func renameSystem(*os.Root, string, string) error { return errors.ErrUnsupported }
