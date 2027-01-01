//go:build !windows

package guard

import (
	"os/signal"
	"syscall"
)

func ignoreTheQuestion() { signal.Ignore(syscall.SIGTERM) }
