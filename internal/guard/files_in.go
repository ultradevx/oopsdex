package guard

import (
	"os"
	"path/filepath"
	"strings"
)

// filesIn gives the paths in a folder with this ending. filepath.Glob would read a [ in the name of the folder as a
// pattern, and then it finds nothing and says nothing. unread gets the folder if nobody may look into it.
func filesIn(folder, end string, unread *[]string) (out []string) {
	entries, err := os.ReadDir(folder)
	if os.IsPermission(err) && unread != nil {
		*unread = append(*unread, folder)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), end) && (end != "" || !strings.HasPrefix(e.Name(), ".")) {
			out = append(out, filepath.Join(folder, e.Name()))
		}
	}
	return out
}
