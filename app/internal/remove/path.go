package remove

import (
	"slices"
	"strings"
)

// WithFolder adds a folder to a PATH of Windows, and WithoutFolder takes it away again. Everything else stays exactly
// the same, also what is odd: other programs wrote it.
func WithFolder(path, folder string) string {
	switch {
	case WithoutFolder(path, folder) != path:
		return path // it is there
	case path == "":
		return folder
	}
	return path + ";" + folder
}

func WithoutFolder(path, folder string) string {
	return strings.Join(slices.DeleteFunc(strings.Split(path, ";"), func(one string) bool {
		return strings.EqualFold(strings.TrimRight(strings.Trim(one, `" `), `\`), strings.TrimRight(folder, `\`))
	}), ";")
}
