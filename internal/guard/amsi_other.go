//go:build !windows

package guard

// Second is only for Windows, see amsi_windows.go.
func Second([]string) (code int, ok bool) { return 0, false }
