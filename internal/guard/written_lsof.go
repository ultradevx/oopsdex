package guard

import "strings"

// lsofSaysWrites reads lines like "aw", for a program that writes, or "au" for one that reads and writes.
func lsofSaysWrites(out string) bool {
	for line := range strings.Lines(out) {
		if line = strings.TrimSpace(line); line == "aw" || line == "au" {
			return true
		}
	}
	return false
}
