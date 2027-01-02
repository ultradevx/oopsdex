//go:build !linux && !darwin

package guard

// WorkFolders gives nothing here: Windows has no simple way to ask where another program runs. So people see its file.
func WorkFolders([]int) map[int]string { return nil }
