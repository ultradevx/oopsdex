//go:build !windows

package dashboard

// clipboard isn't needed here: the terminals of macOS and Linux paste by themselves.
func clipboard() string { return "" }
