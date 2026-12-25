package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// follow runs "explain --follow" on a log. The app adds one text before each wait.
func follow(file string, added ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Stdout: &out, Stderr: &errOut, Wait: func() bool {
		if len(added) == 0 {
			return false
		}
		f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		f.WriteString(added[0])
		added = added[1:]
		return true
	}}
	code = app.Run([]string{"explain", "--follow", file})
	return code, out.String(), errOut.String()
}

func TestFollow(t *testing.T) {
	const eresolve = "npm error code ERESOLVE\n"
	folder := t.TempDir()
	writeFile(t, folder, "app.log", "npm error code EACCES\n")

	code, out, errOut := follow(filepath.Join(folder, "app.log"), "fine\n", eresolve, "fine\n", eresolve)
	if code != exitOK || strings.Count(out, "❌") != 1 || strings.Count(out, "Fix:") != 1 || strings.Contains(out, "EACCES") {
		t.Errorf("only the new error should be explained, once. Exit code %d:\n%s", code, out)
	}
	if !strings.HasSuffix(out, "(seen on 2 lines)\n") {
		t.Errorf("the same error should be counted:\n%s", out)
	}
	if !strings.Contains(errOut, "Ctrl+C") {
		t.Errorf("it should say how to end it, got %q", errOut)
	}

	code, out, errOut = follow(filepath.Join(folder, "later.log"), eresolve)
	if code != exitOK || strings.Count(out, "❌") != 1 || !strings.Contains(errOut, `no file called`) {
		t.Errorf("a log that comes later: exit code %d, error %q\n%s", code, errOut, out)
	}
	if code, out, _ = follow(filepath.Join(folder, "app.log"), "fine\n"); code != exitNothing || out != "" {
		t.Errorf("no error: exit code %d, got %q", code, out)
	}
}

func TestFollowMistakes(t *testing.T) {
	folder := t.TempDir()
	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"no file":        {nil, "needs one log file"},
		"two files":      {[]string{"a.log", "b.log"}, "needs one log file"},
		"standard input": {[]string{"-"}, "needs one log file"},
		"with --json":    {[]string{"--json", "a.log"}, "JSON"},
		"folder":         {[]string{folder}, "is a folder"},
		"unknown option": {[]string{"--fast", "a.log"}, "--fast"},
	} {
		code, out, errOut := oopsdex("", append([]string{"explain", "--follow"}, tt.args...)...)
		if code != exitFailure || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("%s: exit code %d, error %q", name, code, errOut)
		}
	}
}
