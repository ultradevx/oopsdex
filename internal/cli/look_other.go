//go:build !unix

package cli

// startedDirectly can't tell here: on Windows, a script runs in the same way as a typed command. So the question ends by
// itself after a moment.
func startedDirectly() (sure, never bool) { return false, false }
