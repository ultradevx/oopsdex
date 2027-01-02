//go:build !linux && !darwin

package web

// Folders gives nothing here: Windows has no simple way to ask where another program runs. So the page shows its file.
func Folders([]int) map[int]string { return nil }
