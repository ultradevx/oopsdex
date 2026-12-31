package guard

import (
	"context"
	"os"
	"os/exec"
	"time"
)

// lsofWrites asks lsof, which is a part of macOS, whether a program has this file open to write to it. It needs up to
// some seconds, so the watch of the downloads doesn't use it.
func lsofWrites(ctx context.Context, file string) bool {
	limited, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	cmd := exec.CommandContext(limited, "/usr/sbin/lsof", "-nP", "-w", "-F", "a", "--", file)
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	out, _ := cmd.Output() // it also ends with an error if nobody has the file open
	return lsofSaysWrites(string(out))
}
