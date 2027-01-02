//go:build !windows

package dashboard

// clipboardText isn't needed here: the terminals of macOS and Linux paste by themselves.
func clipboardText() string { return "" }
