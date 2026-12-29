package logs

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Container follows the log of a Docker container. It starts the docker program of this
// computer, so it needs no library, and works with everything that this program can reach.
type Container struct {
	Name string
	Say  func(message string) // gets a sentence when the container stops or starts

	docker func(args ...string) *exec.Cmd // nil for the real one
	last   time.Time                      // when Docker got the newest line that was read
}

// errNoContainer means that there is no container with this name.
var errNoContainer = errors.New("no such container")

// containerLine is a piece of the output of "docker logs".
type containerLine struct {
	time time.Time // zero for a message of docker itself, or the rest of a very long line
	rest bool
	text []byte
}

// Follow calls fn for each line that the app in the container writes from now on. When the
// container stops, it waits until it starts again. It calls wait when there is nothing new, and
// ends when wait returns false, like the function Follow.
func (c *Container) Follow(wait func() bool, fn func(number int, line []byte)) error {
	if c.Name == "" || strings.HasPrefix(c.Name, "-") { // it must not become an option of docker
		return fmt.Errorf("%q isn't the name of a container", c.Name)
	}
	started, err := c.started()
	if errors.Is(err, errNoContainer) {
		return fmt.Errorf(`there is no container called %q. "docker ps" shows the names of the ones that run`, c.Name)
	}
	if err != nil {
		return err
	}
	if started == "" {
		c.Say(c.Name + " isn't running. Oopsdex waits until it starts.")
	}
	since, number := "0s", 0
	for {
		var failed error
		if started != "" {
			var stopped bool
			stopped, failed = c.read(since, wait, func(l containerLine) {
				if !l.rest {
					number++
				}
				fn(number, l.text)
			})
			if stopped {
				return nil
			}
		}
		if !wait() {
			return nil
		}
		// Docker Compose makes a new container with the same name. For a moment, there is none.
		now, err := c.started()
		if err != nil && !errors.Is(err, errNoContainer) {
			return err
		}
		switch {
		case now == started && failed != nil:
			return failed // it runs, but Docker can't show its log
		case now == started:
		case now == "":
			c.Say(c.Name + " stopped. Oopsdex waits until it starts again.")
		default:
			c.Say(c.Name + " started.")
			since = now
		}
		if !c.last.IsZero() {
			since = c.last.Format(time.RFC3339Nano) // so nothing is lost in between
		}
		started = now
	}
}

// started returns when the container started, or "" if it isn't running.
func (c *Container) started() (string, error) {
	cmd := c.command("container", "inspect", "--format", "{{if and .State.Running (not .State.Restarting)}}{{.State.StartedAt}}{{end}}", c.Name)
	var problem bytes.Buffer
	cmd.Stderr = &problem
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("found no docker program on this computer. Is Docker installed?")
	}
	if err != nil {
		message := strings.TrimSpace(string(clean(problem.Bytes())))
		if strings.Contains(strings.ToLower(message), "no such container") {
			return "", errNoContainer
		}
		return "", dockerSays(message, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// read shows the lines of the container until its log ends, or until wait returns false. Then
// stopped is true.
func (c *Container) read(since string, wait func() bool, fn func(containerLine)) (stopped bool, err error) {
	// The time of each line says where to go on after a restart.
	cmd := c.command("logs", "--follow", "--timestamps", "--since", since, c.Name)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	lines := make(chan containerLine, 1000)
	var readers sync.WaitGroup
	for _, stream := range []io.Reader{stdout, stderr} {
		readers.Go(func() {
			last := 0
			EachLine(stream, func(number int, line []byte) {
				l := containerLine{rest: number == last, text: line}
				if !l.rest {
					l.time, l.text = withoutTime(line)
				}
				l.text = bytes.Clone(l.text)
				last = number
				lines <- l
			})
		})
	}
	go func() {
		readers.Wait()
		close(lines)
	}()

	end := func() (bool, error) {
		cmd.Process.Kill()
		for range lines { // so that the readers can end
		}
		cmd.Wait()
		return true, nil
	}

	before := c.last
	var message string // the last one of docker itself
	asked := time.Now()
	for {
		// A container that writes all the time must not keep it from ending.
		if time.Since(asked) > time.Second {
			if !wait() {
				return end()
			}
			asked = time.Now()
		}
		select {
		case l, ok := <-lines:
			switch {
			case !ok:
				if err := cmd.Wait(); err != nil {
					return false, dockerSays(message, err)
				}
				return false, nil
			case l.time.IsZero() && !l.rest:
				message = string(l.text)
			case !l.rest && !l.time.After(before):
				// It was there before the restart.
			default:
				if l.time.After(c.last) {
					c.last = l.time
				}
				fn(l)
			}
		default:
			if !wait() {
				return end()
			}
			asked = time.Now()
		}
	}
}

// withoutTime cuts the time from a line, like "2026-12-29T10:00:00.000000001Z Welcome". The
// time is zero if the line has none.
func withoutTime(line []byte) (time.Time, []byte) {
	first, text, _ := bytes.Cut(line, []byte(" "))
	t, err := time.Parse(time.RFC3339Nano, string(first))
	if err != nil {
		return time.Time{}, line
	}
	return t, text
}

func (c *Container) command(args ...string) *exec.Cmd {
	if c.docker != nil {
		return c.docker(args...)
	}
	return exec.Command("docker", args...)
}

func dockerSays(message string, err error) error {
	if message == "" {
		return fmt.Errorf("docker stopped: %w", err)
	}
	return fmt.Errorf("docker says: %s", message)
}
