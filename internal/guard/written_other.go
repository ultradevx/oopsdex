//go:build !linux && !windows

package guard

// isWritten can't know it here. Then only the size and the time say whether a file is complete.
func isWritten(string) bool { return false }
