//go:build !linux && !darwin && !windows

package guard

func readMarks(string) (map[string][]byte, error)            { return nil, nil }
func writeMarks(string, map[string][]byte) ([]string, error) { return nil, nil }
func writeRights(string, map[string][]byte) []string         { return nil }
func holdBasics(string, map[string][]byte) (give func(string) []string, done func()) {
	return func(string) []string { return nil }, func() {}
}
