package guard

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

// longest is how long a program of the system can take for its answer. Without an end, one that
// hangs would stop everything that comes after it.
var longest = 30 * time.Second

var errSlow = errors.New("it doesn't answer")

// output runs a program of the system, and gives what it prints. prepare can change how it runs, or is
// nil.
func output(prepare func(*exec.Cmd), name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), longest)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second // for one that it started itself, and that still has its output open
	if prepare != nil {
		prepare(cmd)
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, errSlow
	}
	return out, err
}
