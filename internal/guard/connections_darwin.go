package guard

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Connections gives the open connections of the programs on this computer. Without an
// administrator, macOS only shows the ones of the same user.
func Connections() (list []Connection, unread []string) {
	out, err := lsof("+c", "0", "-nP", "-iTCP", "-sTCP:ESTABLISHED", "-F", "pcn")
	var ended *exec.ExitError
	if err != nil && !errors.As(err, &ended) { // it also fails if there is no connection
		return nil, []string{"the open connections: " + err.Error()}
	}
	list = readLsof(out)
	var pids []string
	for i, c := range list {
		if i == 0 || list[i-1].PID != c.PID {
			pids = append(pids, strconv.Itoa(c.PID))
		}
	}
	if len(pids) > 0 {
		// Not with ps: it shows the name that a program gives itself. A program that ended in the
		// meantime makes lsof fail, but it still prints the others.
		out, _ := lsof("-a", "-nP", "-p", strings.Join(pids, ","), "-d", "txt", "-F", "pfn")
		programs := readLsofPrograms(out)
		for i := range list {
			c := &list[i]
			if c.Program = programs[c.PID]; c.Program == "" {
				continue
			}
			c.Name = baseName(c.Program)
			if placeOf(c.Program) == placeUser {
				c.Signed = signedOnce(c.Program, signed)
			}
		}
	}
	if os.Geteuid() != 0 {
		unread = append(unread, "the programs of other users, and the ones that macOS runs as an administrator")
	}
	return list, unread
}

func lsof(args ...string) ([]byte, error) {
	cmd := exec.Command("/usr/sbin/lsof", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // otherwise it writes "é" in a path as \xc3\xa9
	return cmd.Output()
}
