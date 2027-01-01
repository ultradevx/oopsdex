package guard

import (
	"errors"
	"os"
	"os/exec"
	"slices"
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
	var pids []int
	for _, c := range list {
		pids = append(pids, c.PID)
	}
	programs := programsOf(pids)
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
	return list, others()
}

// Listeners gives the programs on this computer that wait for a connection. unread is like for Connections.
func Listeners() (list []Listener, unread []string) {
	out, err := lsof("+c", "0", "-nP", "-iTCP", "-sTCP:LISTEN", "-F", "pcn")
	var ended *exec.ExitError
	if err != nil && !errors.As(err, &ended) { // it also fails if no program waits
		return nil, []string{"the programs that wait for a connection: " + err.Error()}
	}
	list = readLsofWaiting(out)
	var pids []int
	for _, l := range list {
		pids = append(pids, l.PID)
	}
	programs := programsOf(pids)
	for i := range list {
		if l := &list[i]; programs[l.PID] != "" {
			l.Program = programs[l.PID]
			l.Name = baseName(l.Program)
		}
	}
	return list, others()
}

// programsOf finds the files of running programs. Not with ps: it shows the name that a program gives itself. A program
// that ended in the meantime makes lsof fail, but it still prints the others.
func programsOf(pids []int) map[int]string {
	var numbers []string
	for _, pid := range pids {
		if number := strconv.Itoa(pid); !slices.Contains(numbers, number) {
			numbers = append(numbers, number)
		}
	}
	if len(numbers) == 0 {
		return nil
	}
	out, _ := lsof("-a", "-nP", "-p", strings.Join(numbers, ","), "-d", "txt", "-F", "pfn")
	return readLsofPrograms(out)
}

// others are the programs that macOS only shows to an administrator.
func others() []string {
	if os.Geteuid() == 0 {
		return nil
	}
	return []string{"the programs of other users, and the ones that macOS runs as an administrator"}
}

func lsof(args ...string) ([]byte, error) {
	return output(func(c *exec.Cmd) {
		c.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // otherwise it writes "é" in a path as \xc3\xa9
	}, "/usr/sbin/lsof", args...)
}
