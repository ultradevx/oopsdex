//go:build !windows

package guard

func networkDrive(string) bool { return false }
