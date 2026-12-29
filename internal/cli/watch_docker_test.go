package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMain lets a copy of this test program also play docker. It has one container, "shop".
func TestMain(m *testing.M) {
	if name := filepath.Base(os.Args[0]); name == "docker" || name == "docker.exe" {
		switch {
		case os.Args[len(os.Args)-1] != "shop":
			fmt.Fprintln(os.Stderr, "Error: No such container: "+os.Args[len(os.Args)-1])
			os.Exit(1)
		case slices.Contains(os.Args, "inspect"):
			fmt.Println("2026-12-29T10:00:00.5Z")
		default:
			fmt.Println("2026-12-29T10:00:01.5Z Welcome")
			fmt.Fprintln(os.Stderr, "2026-12-29T10:00:02.5Z npm error code ERESOLVE")
			time.Sleep(time.Minute)
		}
		os.Exit(0)
	}
	// The tests don't write into the cache of the person who runs them.
	dir, err := os.MkdirTemp("", "oopsdex-cache")
	if err != nil {
		panic(err)
	}
	os.Setenv("OOPSDEX_CACHE_DIR", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestWatchDocker(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("PATH", folder)
	wait := func() bool { return false }
	watch := func(args ...string) (code int, stdout, stderr string) {
		var out, errOut bytes.Buffer
		app := App{Handbook: os.DirFS("../.."), Stdout: &out, Stderr: &errOut, Wait: func() bool { return wait() }}
		code = app.Run(append([]string{"watch"}, args...))
		return code, out.String(), errOut.String()
	}
	if code, _, errOut := watch("--docker", "shop"); code != exitFailure || !strings.Contains(errOut, "Is Docker installed?") {
		t.Errorf("without docker: exit code %d, error %q", code, errOut)
	}

	docker := filepath.Join(folder, "docker")
	if runtime.GOOS == "windows" {
		docker += ".exe"
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	from, err := os.Open(self)
	if err != nil {
		t.Fatal(err)
	}
	defer from.Close()
	to, err := os.OpenFile(docker, os.O_CREATE|os.O_WRONLY, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(to, from); err != nil {
		t.Fatal(err)
	}
	if err := to.Close(); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{{"--docker", "shop"}, {"--docker=shop"}} {
		var out bytes.Buffer
		end := time.Now().Add(20 * time.Second)
		app := App{Handbook: os.DirFS("../.."), Stdout: &out, Stderr: io.Discard, Wait: func() bool {
			time.Sleep(10 * time.Millisecond)
			return !strings.Contains(out.String(), "Fix:") && time.Now().Before(end)
		}}
		code := app.Run(append([]string{"watch"}, args...))
		if code != exitOK || strings.Count(out.String(), "❌") != 1 || !strings.Contains(out.String(), "ERESOLVE") {
			t.Errorf("%q: exit code %d\n%s", args, code, out.String())
		}
	}
	if code, out, errOut := watch("--docker", "shpo"); code != exitFailure || out != "" || !strings.Contains(errOut, `no container called "shpo"`) {
		t.Errorf("a wrong name: exit code %d, error %q", code, errOut)
	}
}

func TestWatchDockerMistakes(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--docker"}, "the name of one container"},
		{[]string{"--docker="}, "the name of one container"},
		{[]string{"--docker", "--follow"}, "the name of one container"},
		{[]string{"--docker", "a", "b"}, "the name of one container"},
		{[]string{".", "--docker", "a"}, "the name of one container"},
		{[]string{"--docker", "a", "--json"}, "JSON"},
	} {
		if code, out, errOut := oopsdex("", append([]string{"watch"}, tt.args...)...); code != exitFailure || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: exit code %d, error %q", tt.args, code, errOut)
		}
	}
	if _, ok, err := takeContainer([]string{"--", "docker", "run", "--docker"}); ok || err != nil {
		t.Errorf("an option of the command isn't ours: %v, %v", ok, err)
	}
}
