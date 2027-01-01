package guard

import (
	"errors"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Running is one running program, and never another one that gets the same number later.
type Running struct {
	PID     int
	Program string
	Started uint64 // when it started, in the way of the system. It is only there to compare
}

// Stops says who can stop a program that waits for a connection.
type Stops int

const (
	StopsNobody Stops = iota // it belongs to the system or to another user, or nobody knows it
	StopsUser                // see Running.Stop
	StopsDocker              // it is Docker, which holds the port for a container
	StopsWSL                 // it is Windows, which holds the port for a program in WSL
)

var (
	// ErrOther means that this program isn't there any more. Another one can have its number now.
	ErrOther = errors.New("this program isn't running any more")
	// ErrStuck means that it got the question to end, and is still running.
	ErrStuck = errors.New("it is still running")
)

// forOthers are programs that only hold a port for something else. To stop them would stop much more than that.
var forOthers = map[string]Stops{
	"com.docker.backend": StopsDocker, "com.docker.vpnkit": StopsDocker, "vpnkit": StopsDocker, "docker-proxy": StopsDocker, "dockerd": StopsDocker, "rootlesskit": StopsDocker, "rootlessport": StopsDocker,
	"wslrelay": StopsWSL, "wslhost": StopsWSL,
}

// neverStopped are parts of a desktop and of its protection that run as the user.
var neverStopped = strings.Fields("systemd init dbus-daemon dbus-broker gnome-shell plasmashell kwin_wayland kwin_x11 xorg xwayland sshd clamd freshclam explorer launchd loginwindow finder dock")

// WhoStops says whether somebody can stop a program, and which one it is exactly. For StopsUser only, running is set.
func WhoStops(l Listener) (who Stops, running Running) {
	name := strings.TrimSuffix(strings.ToLower(l.Name), ".exe")
	if who := forOthers[name]; who != StopsNobody {
		return who, running
	}
	if l.PID <= 4 || l.PID == os.Getpid() || l.Program == "" || slices.Contains(neverStopped, name) || partOfSystem(l.Program, runtime.GOOS, os.Getenv("SystemRoot")) || isMyself(l.Program) {
		return StopsNobody, running
	}
	started, mine := startedOf(l.PID)
	if !mine {
		return StopsNobody, running
	}
	return StopsUser, Running{l.PID, l.Program, started} // Stop looks whether all of it is still true
}

// partOfSystem says whether a program came with the system itself. windows is the folder of Windows.
func partOfSystem(program, system, windows string) bool {
	folders := map[string][]string{
		"linux":  {"/usr/lib/systemd/", "/lib/systemd/", "/usr/libexec/"},
		"darwin": {"/System/", "/usr/libexec/", "/usr/sbin/", "/sbin/", "/Library/Apple/"},
	}[system]
	if system == "windows" {
		if windows == "" {
			return true // then nobody knows it
		}
		program, folders = strings.ToLower(program), []string{strings.ToLower(strings.TrimRight(windows, `\`)) + `\`}
		if strings.Contains(program, `\windows defender`) {
			return true
		}
	}
	return slices.ContainsFunc(folders, func(folder string) bool { return strings.HasPrefix(program, folder) })
}

// isMyself is also for a second Oopsdex, like the one in a terminal.
func isMyself(program string) bool {
	own, err := os.Executable()
	if err != nil {
		return true
	}
	a, err := os.Stat(own)
	b, err2 := os.Stat(program)
	return err == nil && err2 == nil && os.SameFile(a, b)
}

// stopWait is how long a program has to end by itself.
var stopWait = 5 * time.Second

// Stop ends exactly this program, and waits until it is gone. On Linux and macOS, it asks the program first, so that it can
// save its things. If it doesn't end, the error is ErrStuck, and force ends it without a question. Windows has no such
// question for programs without a window, so there it always ends at once, like in the Task Manager.
func (r Running) Stop(force bool) error {
	if r.PID <= 4 || r.PID == os.Getpid() || r.Started == 0 {
		return ErrOther
	}
	return r.stop(force)
}
