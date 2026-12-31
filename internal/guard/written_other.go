//go:build !linux && !windows

package guard

// isWritten can't know it here. For the downloads, only the size and the time say then whether a file is complete.
func isWritten(string) bool { return false }
