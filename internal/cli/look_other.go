//go:build !unix

package cli

// startedDirectly can't tell here: on Windows, a script runs in the same way as a typed command. So nobody
// gets the question, and only sees the command for it.
func startedDirectly() (sure, never bool) { return false, false }
