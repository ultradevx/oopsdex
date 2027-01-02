package guard

import (
	"os"
	"strconv"
	"strings"
)

// WorkFolders gives the folders where these programs run. Linux only says it for the programs of the same user.
func WorkFolders(pids []int) map[int]string {
	out := map[int]string{}
	for _, pid := range pids {
		if folder, err := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd"); err == nil && !strings.HasSuffix(folder, " (deleted)") {
			out[pid] = folder
		}
	}
	return out
}
