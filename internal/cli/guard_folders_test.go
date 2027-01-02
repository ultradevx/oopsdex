package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The whole way through the command, with a made-up list of folders. That also works on Linux, where
// nobody can add one.
func TestGuardTrustedFolders(t *testing.T) {
	w := &watched{settings: t.TempDir()}
	shop, tools := filepath.Join(w.settings, "shop"), filepath.Join(w.settings, "tools") // tools is gone by now
	if err := os.Mkdir(shop, 0o755); err != nil {
		t.Fatal(err)
	}
	list, _ := json.Marshal([]string{shop, tools})
	file := filepath.Join(w.settings, "guard-folders.json")
	if err := os.WriteFile(file, list, 0o600); err != nil {
		t.Fatal(err)
	}
	const next = "\n  Next:  Stop to trust one of them: oopsdex guard --untrust-folder <folder>\n"
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"--trusted-folders"}, "● You trust these folders:\n  " + shop + "\n  " + tools + "\n" + next},
		{[]string{"--untrust-folder", tools}, "● Oopsdex doesn't trust " + tools + " anymore.\n"},
		{[]string{"--trusted-folders"}, "● You trust these folders:\n  " + shop + "\n" + next},
		{[]string{"--untrust-folder=" + shop}, "● Oopsdex doesn't trust " + shop + " anymore.\n"},
		{[]string{"--trusted-folders"}, "● You trust no folder.\n"},
	} {
		if code, out, errOut := w.guard(".", step.args); code != exitOK || out != step.want || errOut != "" {
			t.Errorf("%q: exit code %d, %q, %q", step.args, code, out, errOut)
		}
	}
	if w.looks != 0 {
		t.Error("it looks for malware too")
	}

	wrong := map[string][]string{
		"isn't a folder that you trust":       {"--untrust-folder", shop},
		"--untrust-folder needs a folder":     {"--untrust-folder"},
		"--trust-folder needs a folder":       {"--trust-folder="},
		"works alone, without other options":  {"--trusted-folders", "--json"},
		"use one of --trust-folder":           {"--trusted-folders", "--untrust-folder", shop},
		"--scan and --trusted-folders don't ": {"--scan", "--trusted-folders"},
	}
	if runtime.GOOS == "linux" {
		wrong["there is nothing to trust"] = []string{"--trust-folder", shop}
	}
	for want, args := range wrong {
		if code, out, errOut := w.guard(".", args); code != exitFailure || out != "" || !strings.Contains(errOut, want) {
			t.Errorf("%q: exit code %d, %q, %q", args, code, out, errOut)
		}
	}
}
