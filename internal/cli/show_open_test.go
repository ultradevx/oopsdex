package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// showOpen runs "show" with a fake browser, which records the addresses it is asked to open.
func showOpen(t *testing.T, browse func(string) error, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Browse: browse, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
	code = app.Run(append([]string{"show"}, args...))
	return code, out.String(), errOut.String()
}

func TestShowOpenAddress(t *testing.T) {
	var opened []string
	browse := func(address string) error {
		opened = append(opened, address)
		return nil
	}

	// An error entry opens its page on the website.
	code, out, errOut := showOpen(t, browse, "missing-app-key", "--open")
	want := "https://ultradevx.github.io/oopsdex/errors/php/laravel/missing-app-key/"
	if code != exitOK || errOut != "" || !strings.Contains(out, "key:generate") {
		t.Fatalf("show --open: exit code %d, output %q, error %q", code, out, errOut)
	}
	if len(opened) != 1 || opened[0] != want {
		t.Fatalf("opened %q, want [%s]", opened, want)
	}

	// A security check opens its page too, with the same address as the website uses for it.
	opened = nil
	_, asJSON, _ := showOpen(t, nil, "csrf-exempt", "--json")
	var check struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(asJSON), &check); err != nil || check.ID == "" {
		t.Fatalf("show --json csrf-exempt: %q, %v", asJSON, err)
	}
	if code, _, errOut = showOpen(t, browse, "csrf-exempt", "--open"); code != exitOK || errOut != "" {
		t.Fatalf("show --open csrf-exempt: exit code %d, error %q", code, errOut)
	}
	if len(opened) != 1 || opened[0] != website+check.ID+"/" {
		t.Fatalf("opened %q, want [%s]", opened, website+check.ID+"/")
	}

	// A service has no page, so it says so and opens nothing.
	opened = nil
	if code, _, errOut = showOpen(t, browse, "ngrok", "--open"); code == exitOK || !strings.Contains(errOut, "no page of their own") || len(opened) != 0 {
		t.Fatalf("show --open ngrok: exit code %d, error %q, opened %q", code, errOut, opened)
	}
}

func TestShowOpenFallbackPrintsAddress(t *testing.T) {
	failing := func(string) error { return errors.New("no browser") }
	code, out, errOut := showOpen(t, failing, "missing-app-key", "--open")
	want := "https://ultradevx.github.io/oopsdex/errors/php/laravel/missing-app-key/"
	if code != exitOK || errOut != "" || !strings.Contains(out, "No browser could be opened") || !strings.Contains(out, "\n  "+want+"\n") {
		t.Fatalf("show --open without a browser: exit code %d, output %q, error %q", code, out, errOut)
	}
}
