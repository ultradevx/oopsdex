package logs

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// answer is what the docker program of a test does when it is called.
type answer struct {
	Out, Err string
	Code     int
	Stay     bool // it doesn't end by itself, like the log of a container that runs
	Repeat   bool // it prints Out all the time
}

// TestMain lets this test program also play docker.
func TestMain(m *testing.M) {
	if text := os.Getenv("OOPSDEX_TEST_DOCKER"); text != "" {
		var a answer
		if err := json.Unmarshal([]byte(text), &a); err != nil {
			panic(err)
		}
		fmt.Fprint(os.Stdout, a.Out)
		fmt.Fprint(os.Stderr, a.Err)
		for end := time.Now().Add(time.Minute); a.Repeat && time.Now().Before(end); {
			if _, err := fmt.Fprint(os.Stdout, a.Out); err != nil {
				break
			}
		}
		if a.Stay {
			time.Sleep(time.Minute)
		}
		os.Exit(a.Code)
	}
	os.Exit(m.Run())
}

// container follows a container of a docker that gives these answers, one after the other, until
// enough lines came. It returns the lines, what it said, and the values of --since.
func container(t *testing.T, enough int, answers ...answer) (lines, said, since []string, err error) {
	t.Helper()
	c := Container{Name: "shop-app-1", Say: func(message string) { said = append(said, message) }}
	c.docker = func(args ...string) *exec.Cmd {
		if args[len(args)-1] != "shop-app-1" {
			t.Errorf("the name should come last: %q", args)
		}
		if i := slices.Index(args, "--since"); i >= 0 {
			since = append(since, args[i+1])
		}
		if len(answers) == 0 {
			t.Fatalf("one call too many: %q", args)
		}
		text, _ := json.Marshal(answers[0])
		answers = answers[1:]
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "OOPSDEX_TEST_DOCKER="+string(text))
		return cmd
	}
	end := time.Now().Add(20 * time.Second)
	err = c.Follow(func() bool {
		time.Sleep(5 * time.Millisecond)
		if time.Now().After(end) {
			t.Error("it took too long")
			return false
		}
		return len(lines) < enough || len(answers) > 0
	}, func(number int, line []byte) { lines = append(lines, fmt.Sprintf("%d %s", number, line)) })
	return lines, said, since, err
}

const (
	start1 = "2026-12-29T10:00:00.5Z"
	start2 = "2026-12-29T10:07:00.5Z"
)

func TestContainer(t *testing.T) {
	const first, second, third = "2026-12-29T10:00:01.000000001Z", "2026-12-29T10:00:02Z", "2026-12-29T10:07:01Z"
	for name, tt := range map[string]struct {
		answers           []answer
		lines, said, from []string
	}{
		"it runs": {
			answers: []answer{{Out: start1}, {Out: first + " \x1b[31mred\x1b[0m\r\n" + second + " \n", Stay: true}},
			lines:   []string{"1 red", "2 "},
			from:    []string{"0s"},
		},
		"on the error output": {
			answers: []answer{{Out: start1}, {Err: first + " a\n", Stay: true}},
			lines:   []string{"1 a"},
			from:    []string{"0s"},
		},
		"a restart, and Docker shows the last line again": {
			answers: []answer{{Out: start1}, {Out: first + " a\n"}, {Out: ""}, {Out: ""}, {Out: start2}, {Out: first + " a\n" + third + " b\n", Stay: true}},
			lines:   []string{"1 a", "2 b"},
			said:    []string{"shop-app-1 stopped. Oopsdex waits until it starts again.", "shop-app-1 started."},
			from:    []string{"0s", first},
		},
		"a restart before the first line": {
			answers: []answer{{Out: start1}, {}, {Out: start2}, {Out: third + " b\n", Stay: true}},
			lines:   []string{"1 b"},
			said:    []string{"shop-app-1 started."},
			from:    []string{"0s", start2},
		},
		"Docker Compose makes a new one": {
			answers: []answer{{Out: start1}, {Out: first + " a\n", Err: "Error response from daemon: can not get logs from container which is dead or marked for removal\n", Code: 1},
				{Err: "Error: No such container: shop-app-1\n", Code: 1}, {Out: start2}, {Out: third + " b\n", Stay: true}},
			lines: []string{"1 a", "2 b"},
			said:  []string{"shop-app-1 stopped. Oopsdex waits until it starts again.", "shop-app-1 started."},
			from:  []string{"0s", first},
		},
		"it doesn't run yet": {
			answers: []answer{{Out: "\n"}, {Out: "\n"}, {Out: start2}, {Out: third + " b\n", Stay: true}},
			lines:   []string{"1 b"},
			said:    []string{"shop-app-1 isn't running. Oopsdex waits until it starts.", "shop-app-1 started."},
			from:    []string{start2},
		},
		"the log ends, but the container still runs": {
			answers: []answer{{Out: start1}, {Out: first + " a\n"}, {Out: start1}, {Out: second + " b\n", Stay: true}},
			lines:   []string{"1 a", "2 b"},
			from:    []string{"0s", first},
		},
	} {
		lines, said, from, err := container(t, len(tt.lines), tt.answers...)
		if err != nil || !reflect.DeepEqual(lines, tt.lines) || !reflect.DeepEqual(said, tt.said) || !reflect.DeepEqual(from, tt.from) {
			t.Errorf("%s: got %q, said %q, since %q, error %v", name, lines, said, from, err)
		}
	}
}

func TestContainerLongLine(t *testing.T) {
	lines, _, _, err := container(t, 3, answer{Out: start1}, answer{Out: start2 + " " + strings.Repeat("x", MaxPiece) + "end\n" + start2 + " next\n", Stay: true})
	if err != nil || len(lines) != 3 || !strings.HasPrefix(lines[0], "1 xxx") || !strings.HasPrefix(lines[1], "1 x") || !strings.HasSuffix(lines[1], "end") || lines[2] != "2 next" {
		t.Errorf("got %d lines, error %v", len(lines), err)
	}
}

func TestContainerMistakes(t *testing.T) {
	for want, answers := range map[string][]answer{
		`there is no container called "shop-app-1"`:        {{Err: "Error response from daemon: No such container: shop-app-1\n", Code: 1}},
		"docker says: Cannot connect to the Docker daemon": {{Err: "Cannot connect to the Docker daemon at unix:///var/run/docker.sock.\n", Code: 1}},
		"driver does not support reading": {{Out: start1},
			{Err: "Error response from daemon: configured logging driver does not support reading\n", Code: 1}, {Out: start1}},
		"docker stopped: exit status 1": {{Code: 1}},
	} {
		if lines, _, _, err := container(t, 1, answers...); err == nil || !strings.Contains(err.Error(), want) || lines != nil {
			t.Errorf("want the error %q, got %v and the lines %q", want, err, lines)
		}
	}

	for name, want := range map[string]string{"": "isn't the name", "--help": "isn't the name", "shop": "Is Docker installed?"} {
		c := Container{Name: name, docker: func(args ...string) *exec.Cmd { return exec.Command(filepath.Base(t.TempDir()) + "-docker") }}
		if err := c.Follow(func() bool { return false }, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v", name, err)
		}
	}
}

// The container writes faster than its lines are read, so there is always a new one.
func TestContainerThatNeverPauses(t *testing.T) {
	c := Container{Name: "shop-app-1"}
	c.docker = func(args ...string) *exec.Cmd {
		a := answer{Out: start1}
		if args[0] == "logs" {
			a = answer{Out: strings.Repeat("2026-12-29T10:00:01Z y\n", 2000), Repeat: true}
		}
		text, _ := json.Marshal(a)
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "OOPSDEX_TEST_DOCKER="+string(text))
		return cmd
	}
	began, lines := time.Now(), 0
	err := c.Follow(func() bool { return lines == 0 }, func(int, []byte) {
		lines++
		time.Sleep(time.Millisecond)
		if time.Since(began) > 10*time.Second {
			t.Fatal("it doesn't end")
		}
	})
	if err != nil || lines == 0 {
		t.Errorf("got %d lines, %v", lines, err)
	}
}
