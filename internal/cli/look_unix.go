//go:build unix

package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

// startedDirectly says whether somebody typed the command themselves. A shell that somebody types in gives each command a
// process group of its own, and stays the leader of the session. In a script, Oopsdex is in the group of the script. And a
// task of an editor or a command over SSH is the leader of its own session.
func startedDirectly() (sure, never bool) {
	me := os.Getpid()
	session, err := unix.Getsid(0)
	direct := err == nil && unix.Getpgrp() == me && session != me
	return direct, !direct
}
