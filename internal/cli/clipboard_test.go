package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/clipboard"
)

func TestExplainClipboard(t *testing.T) {
	run := func(text string, err error, args ...string) (code int, stdout, stderr string) {
		var out, errOut bytes.Buffer
		app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader("npm error code ERESOLVE"), Stdout: &out, Stderr: &errOut,
			Copied: func() (string, error) { return text, err }}
		code = app.Run(append([]string{"explain"}, args...))
		return code, out.String(), errOut.String()
	}
	const failed = "$ node app.js\r\nError: listen EADDRINUSE: address already in use \":::3000\"\r\n    at Server.setupListenHandle\r\n"

	if code, out, errOut := run(failed, nil, "--clipboard"); code != exitOK || !strings.Contains(out, "address already in use") || strings.Contains(out, "ERESOLVE") || errOut != "" {
		t.Errorf("exit code %d\n%s%s", code, out, errOut)
	}
	if code, out, _ := run(failed, nil, "--clipboard", "--json"); code != exitOK || !strings.Contains(out, `"id": "js/node/address-already-in-use"`) {
		t.Errorf("JSON: exit code %d\n%s", code, out)
	}
	if code, out, _ := run("circular import", nil, "--clipboard"); code != exitNothing || !strings.Contains(out, "python/") {
		t.Errorf("a few words search, like without --clipboard: exit code %d\n%s", code, out)
	}
	if code, out, errOut := run("", clipboard.ErrNoText, "--clipboard"); code != exitFailure || out != "" || !strings.Contains(errOut, "no text in the clipboard") {
		t.Errorf("an empty clipboard: exit code %d\n%s%s", code, out, errOut)
	}
	for _, args := range [][]string{{"--clipboard", "app.log"}, {"some error", "--clipboard"}, {"--follow", "--clipboard"}, {"--follow", "app.log", "--clipboard"}} {
		if code, _, errOut := run(failed, nil, args...); code != exitFailure || !strings.Contains(errOut, "--clipboard explains the text you copied") {
			t.Errorf("%q: exit code %d\n%s", args, code, errOut)
		}
	}
}
