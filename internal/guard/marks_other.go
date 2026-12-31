//go:build !linux && !darwin && !windows

package guard

func readMarks(string) map[string][]byte         { return nil }
func writeMarks(string, map[string][]byte) error { return nil }
