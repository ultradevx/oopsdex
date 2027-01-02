package guard

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// WorkFolders gives the folders where these programs run.
func WorkFolders(pids []int) map[int]string {
	var numbers []string
	for _, pid := range pids {
		numbers = append(numbers, strconv.Itoa(pid))
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-a", "-nP", "-p", strings.Join(numbers, ","), "-d", "cwd", "-F", "pn")
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // otherwise it writes "é" in a path as \xc3\xa9
	out, _ := cmd.Output()                               // it also fails if one of them ended, and has the others
	return readFolders(string(out))
}
