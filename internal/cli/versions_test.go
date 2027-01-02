package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCheckOnline(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // the installed programs of this computer must not matter
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.URL.Path != "/news.json" || r.URL.RawQuery != "" || r.Method != http.MethodGet {
			t.Errorf("it sent something: %s %s", r.Method, r.URL)
		}
		w.Write([]byte(`{"versions": {
			"PHP": [{"name": "8.4", "latest": "8.4.29", "ends": "2999-12-31"}, {"name": "8.3", "latest": "8.3.38", "ends": "2999-12-31"}],
			"PostgreSQL": [{"name": "18", "latest": "18.1"}, {"name": "17", "latest": "17.7"}, {"name": "12", "latest": "12.22", "ends": "2024-11-21"}],
			"Node.js": [{"name": "24", "latest": "24.24.0"}]},
			"problems": [{"id": "CVE-2026-1", "product": "PHP", "severity": "low", "title": "small", "affected": [{"from": "0", "to": "8.4.29"}]},
				{"id": "CVE-2026-2", "product": "PHP", "severity": "critical", "title": "bad \u001b[31m", "affected": [{"from": "0", "to": "8.4.29"}]}]}`))
	}))
	defer server.Close()
	run := func(address string, args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		app := App{Handbook: os.DirFS("../.."), News: address, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
		return app.Run(append([]string{"check"}, args...)), out.String(), errOut.String()
	}
	folder := t.TempDir()
	writeFile(t, folder, "index.php", "<?php\necho 1;\n")
	writeFile(t, folder, "composer.json", "{}")
	writeFile(t, folder, "Dockerfile", "FROM php:8.4.20-fpm\n")
	writeFile(t, folder, ".nvmrc", "24")
	writeFile(t, folder, "compose.yml", "services:\n  db:\n    image: postgres:12\n")

	code, out, _ := run(server.URL+"/news.json", folder)
	if code != exitOK || asked != 0 || !strings.Contains(out, "oopsdex check --online") {
		t.Errorf("without the option: exit code %d, asked %d times\n%s", code, asked, out)
	}
	code, out, _ = run(server.URL+"/news.json", "--online", folder)
	if code != exitProblem || asked != 1 || strings.Contains(out, "\x1b") {
		t.Errorf("exit code %d, asked %d times", code, asked)
	}
	for _, want := range []string{
		"● PHP 8.4.20 has 2 known security problems\n  Dockerfile\n\n  critical  bad ?[31m\n  low       small\n\n  Fix:   Update to 8.4.29.\n",
		"● PostgreSQL 12 gets no security fixes any more\n  compose.yml\n\n  Fix:   Update to 17.7.\n",
		"✓ Node.js 24  still gets fixes. The newest one is 24.24.0\n              .nvmrc\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	code, out, _ = run(server.URL+"/news.json", "--json", "--online", folder)
	var list []jsonProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil || code != exitProblem || len(list) != 2 || list[0].ID != "versions/php" || len(list[0].Links) != 2 {
		t.Errorf("JSON: exit code %d, %v\n%s", code, err, out)
	}

	// If the news can't be reached, that must not look like success.
	server.Close()
	code, out, errOut := run(server.URL+"/news.json", "--online", folder)
	if code != exitFailure || !strings.Contains(out, "No known problems found") || !strings.Contains(errOut, "weren't compared") {
		t.Errorf("without internet: exit code %d\n%s\n%s", code, out, errOut)
	}
}
