package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/outage"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/update"
)

// doctorApp runs "oopsdex doctor" with fake servers for the news, the lists of security
// problems and the releases. The newest release is v0.6.0.
func doctorApp(t *testing.T, version string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Setenv("PATH", t.TempDir()) // the installed programs of this computer must not matter
	for _, name := range []string{"HOME", "USERPROFILE", "NPM_CONFIG_USERCONFIG"} {
		t.Setenv(name, t.TempDir())
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case r.URL.Path == "/news.json":
			w.Write([]byte(`{"versions": {
				"PHP": [{"name": "8.4", "latest": "8.4.29", "ends": "2999-12-31"}, {"name": "8.3", "latest": "8.3.38", "ends": "2999-12-31"},
					{"name": "8.1", "latest": "8.1.34", "ends": "2025-12-31"}],
				"Node.js": [{"name": "24", "latest": "24.24.0"}]},
				"problems": [{"id": "CVE-2026-2", "product": "PHP", "severity": "critical", "title": "bad", "affected": [{"from": "8.4", "to": "8.4.29"}]}]}`))
		case r.URL.Path == "/v1/querybatch":
			var question struct{ Queries []json.RawMessage }
			json.Unmarshal(body, &question)
			var results []string
			for _, q := range question.Queries {
				if strings.Contains(string(q), "lodash") {
					results = append(results, `{"vulns": [{"id": "X"}]}`)
				} else {
					results = append(results, "{}")
				}
			}
			fmt.Fprintf(w, `{"results": [%s]}`, strings.Join(results, ","))
		case strings.HasPrefix(r.URL.Path, "/v1/"):
			fmt.Fprint(w, `{"vulns": [{"id": "GHSA-1", "summary": "Command Injection", "database_specific": {"severity": "HIGH"},
				"affected": [{"package": {"name": "lodash", "ecosystem": "npm"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "4.17.21"}]}]}]}]}`)
		default: // the releases on GitHub
			http.Redirect(w, r, "/ultradevx/oopsdex/releases/tag/v0.6.0", http.StatusFound)
		}
	}))
	defer server.Close()
	var out, errOut bytes.Buffer
	app := App{
		Handbook:   os.DirFS(repo),
		Program:    update.Program{Version: version, Installed: time.Now()},
		Releases:   server.URL,
		Advisories: packages.Sources{OSV: server.URL, Packagist: server.URL},
		News:       server.URL + "/news.json",
		// The tests never ask the real status pages. GitHub's is down here.
		Status: func(list []outage.Detection) []outage.Result {
			var out []outage.Result
			for _, d := range list {
				state := "none"
				if d.Service.Name == "GitHub" {
					state = "major"
				}
				out = append(out, outage.Result{Name: d.Service.Name, Indicator: state})
			}
			return out
		},
		Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut,
	}
	code = app.Run(append([]string{"doctor"}, args...))
	return code, out.String(), errOut.String()
}

// real is the folder as Oopsdex shows it. On Windows, a test folder can have a short name,
// like RUNNER~1, and Oopsdex shows the long one.
func real(t *testing.T, folder string) string {
	t.Helper()
	long, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	return long
}

// writeIn writes a file, and makes its folders first.
func writeIn(t *testing.T, folder, name, text string) {
	t.Helper()
	path := filepath.Join(folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// sickShop is a project with something to say in every area that needs no service.
func sickShop(t *testing.T) string {
	folder := t.TempDir()
	writeIn(t, folder, "app/OrderController.php", "<?php\nDB::select(\"SELECT * FROM orders WHERE id = \" . $request->id);\n")
	writeIn(t, folder, "composer.json", `{"require": {"laravel/framework": "^11.0"}}`)
	writeIn(t, folder, "Dockerfile", "FROM php:8.1-fpm\n")
	writeIn(t, folder, "storage/logs/laravel.log", "[2026-12-27 10:04:07] production.ERROR: SQLSTATE[HY000] [2002] Connection refused\n")
	writeIn(t, folder, "package-lock.json", npmLock("lodash 4.17.15", "express 4.21.2"))
	return folder
}

func TestDoctor(t *testing.T) {
	folder := sickShop(t)
	code, out, errOut := doctorApp(t, "v0.5.0", folder)
	if code != exitProblem {
		t.Errorf("exit code %d, %s", code, errOut)
	}
	for _, want := range []string{
		filepath.Base(folder) + ": Laravel, PHP",
		"✗ Code       1 possible security problem: A variable is put directly into an SQL query",
		"→ oopsdex check " + real(t, folder),
		"! Logs       1 known error in storage/logs/laravel.log",
		"→ oopsdex explain " + filepath.Join(real(t, folder), "storage", "logs", "laravel.log"),
		"✓ Addresses  the code talks to no outside address",
		"✗ Packages   1 package with known security problems, like lodash 4.17.15",
		"! Versions   PHP 8.1 gets no more security fixes",
		"✓ Services   npm and Docker Hub are up",
		"! Oopsdex    you have v0.5.0, and v0.6.0 is out",
		"→ oopsdex update",
		"2 problems and 3 warnings\n  The command below each one shows the details.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestDoctorFine(t *testing.T) {
	folder := t.TempDir()
	writeIn(t, folder, "index.php", "<?php\necho htmlspecialchars($name);\n")
	writeIn(t, folder, "Dockerfile", "FROM php:8.4.29-fpm\n")
	writeIn(t, folder, "storage/logs/app.log", "[2026-12-27 10:04:07] local.INFO: all good\n")
	writeIn(t, folder, "package-lock.json", npmLock("express 4.21.2"))
	code, out, _ := doctorApp(t, "v0.6.0", folder)
	for _, want := range []string{"✓ Code       no possible security problems in 1 file", "✓ Logs       no known errors in 1 log",
		"✓ Packages   no known security problems in 1 package", "✓ Versions   PHP 8.4.29: supported, without known problems",
		"✓ Oopsdex    you have the newest version, v0.6.0", "Everything that Oopsdex can look at is fine."} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if code != exitOK || strings.Contains(out, "→") {
		t.Errorf("a fine project: exit code %d\n%s", code, out)
	}
}

func TestDoctorOffline(t *testing.T) {
	folder := sickShop(t)
	t.Chdir(folder)
	code, out, _ := doctorApp(t, "v0.5.0", "--offline")
	if code != exitProblem || strings.Count(out, "needs the internet, left out because of --offline") != 4 || !strings.Contains(out, "→ oopsdex check\n") {
		t.Errorf("--offline: exit code %d\n%s", code, out)
	}
	if !strings.Contains(out, "● 1 problem and 1 warning\n") {
		t.Errorf("warnings don't fail, and the left out areas don't count:\n%s", out)
	}
}
func TestDoctorEmptyFolder(t *testing.T) {
	code, out, errOut := doctorApp(t, "v0.6.0", t.TempDir(), "--offline")

	if code != exitFailure {
		t.Errorf("exit code = %d, want %d", code, exitFailure)
	}
	if !strings.Contains(out, "– Addresses") {
		t.Errorf("expected Addresses to be skipped:\n%s", out)
	}
	if !strings.Contains(out+errOut, "Oopsdex found nothing to look at here") {
		t.Errorf("missing empty-folder message:\n%s%s", out, errOut)
	}
	if strings.Contains(out, "Everything that Oopsdex can look at is fine.") {
		t.Errorf("reported success even though every check was skipped:\n%s", out)
	}
}
func TestDoctorJSON(t *testing.T) {
	folder := sickShop(t)
	code, out, _ := doctorApp(t, "v0.5.0", folder, "--json", "--offline")
	var report struct {
		Project    string
		Frameworks []string
		Areas      []doctorLine
		Logs       []doctorLog
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil || code != exitProblem {
		t.Fatalf("exit code %d, %v\n%s", code, err, out)
	}
	if report.Project != filepath.Base(folder) || len(report.Areas) != 7 || report.Areas[0].Area != "Code" || report.Areas[0].Status != statusProblem ||
		report.Areas[0].Command != "oopsdex check "+real(t, folder) || report.Areas[3].Status != statusSkipped {
		t.Errorf("%+v", report)
	}
	if len(report.Logs) != 1 || report.Logs[0].Title == "" {
		t.Fatalf("logs: %+v", report.Logs)
	}
	report.Logs[0].Title = ""
	if want := (doctorLog{File: "storage/logs/laravel.log", ID: "php/laravel/sqlstate-2002-connection-refused", Line: 1, Count: 1}); report.Logs[0] != want {
		t.Errorf("logs: %+v, want %+v", report.Logs[0], want)
	}
}

// Of a big log, only the end is read. Then the numbers of the lines aren't the ones that
// an editor shows, so they are left out.
func TestDoctorJSONBigLog(t *testing.T) {
	folder := t.TempDir()
	writeIn(t, folder, "app.log", strings.Repeat("all good, "+strings.Repeat("x", 990)+"\n", explain.MaxTail/1000+100)+
		"SQLSTATE[HY000] [2002] Connection refused\n")
	_, out, errOut := doctorApp(t, "v0.6.0", folder, "--json", "--offline")
	var report struct{ Logs []map[string]any }
	if err := json.Unmarshal([]byte(out), &report); err != nil || len(report.Logs) != 1 {
		t.Fatalf("%v %s\n%s", err, errOut, out)
	}
	if line, ok := report.Logs[0]["line"]; ok {
		t.Errorf("line %v of a log that wasn't read from the start", line)
	}
}

func TestDoctorMarkdown(t *testing.T) {
	folder := sickShop(t)
	code, out, errOut := doctorApp(t, "v0.5.0", "--markdown", folder, "--offline")
	if code != exitProblem || strings.Count(out, "\n|") != 9 {
		t.Fatalf("exit code %d, %s\n%s", code, errOut, out)
	}
	for _, want := range []string{
		"### " + filepath.Base(folder) + ": Laravel, PHP",
		"| Status | Area | Finding | Command |\n| --- | --- | --- | --- |",
		"| ✗ | Code | 1 possible security problem:",
		"| ! | Logs | 1 known error in storage/logs/laravel.log | oopsdex explain ",
		"| ✓ | Addresses | the code talks to no outside address |  |",
		"| " + doctorIcons[statusSkipped] + " | Packages | needs the internet, left out because of --offline |  |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if code, _, errOut := doctorApp(t, "v0.6.0", t.TempDir(), "--offline", "--markdown"); code != exitFailure {
		t.Errorf("empty project: exit code %d, %s", code, errOut)
	}
}

func TestDoctorMarkdownCells(t *testing.T) {
	var out bytes.Buffer
	printDoctorMarkdown(&out, "shop", []doctorLine{
		{Area: "Logs", Status: statusWarning, Summary: "a|b\r\n<details>", Command: "oopsdex explain a|b.log"},
	})
	if !strings.Contains(out.String(), "| ! | Logs | a\\|b &lt;details&gt; | oopsdex explain a\\|b.log |\n") {
		t.Error(out.String())
	}
}

// hostile is a name that clears the terminal, changes its title and turns the text around.
const hostile = "a\x1b[2J\x1b]0;HACKED\a\u202eb"

// TestNamesCantControlTheTerminal gives such names to folders and files, and looks at
// everything that is printed with them.
func TestNamesCantControlTheTerminal(t *testing.T) {
	folder := filepath.Join(t.TempDir(), hostile)
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Skip(err) // Windows doesn't allow it
	}
	log := filepath.Join(folder, "storage", "logs", hostile+".log")
	writeIn(t, folder, "storage/logs/"+hostile+".log", "npm error code ERESOLVE\n")
	writeIn(t, folder, hostile+"/package.json", `{"dependencies": {"stripe": "1"}}`)
	writeIn(t, folder, hostile+"/app.py", "import requests\nrequests.get(url, verify=False)\n")
	writeIn(t, folder, hostile+"/app.php", "<?php\nHttp::get('http://api.shop.com/x');\n")
	writeIn(t, folder, hostile+"/package-lock.json", "{")
	writeIn(t, folder, "empty/"+hostile+"/notes.txt", "")
	missing := filepath.Join(folder, "missing"+hostile)

	doctor := func(args ...string) (int, string, string) { return doctorApp(t, "v0.6.0", args...) }
	run := func(args ...string) (int, string, string) { return oopsdex("", args...) }
	for _, tt := range []struct {
		run  func(...string) (int, string, string)
		args []string
	}{
		{doctor, []string{folder, "--offline"}},
		{doctor, []string{folder, "--offline", "--markdown"}},
		{doctor, []string{missing}},
		{run, []string{"check", folder}},
		{run, []string{"check", "--fix", folder}},
		{run, []string{"check", "--fix", "--dry-run", "--force", folder}},
		{run, []string{"check", filepath.Join(folder, "empty", hostile)}},
		{run, []string{"watch", folder}},
		{run, []string{"watch", filepath.Join(folder, "empty", hostile)}},
		{run, []string{"packages", folder}},
		{run, []string{"packages", filepath.Join(folder, "empty", hostile)}},
		{run, []string{"scan", filepath.Join(folder, "empty", hostile)}},
		{run, []string{"explain", log, log}},
		{run, []string{"explain", filepath.Dir(log)}},
		{run, []string{"explain", log, missing}},
		{run, []string{"redact", filepath.Join(folder, hostile)}},
		{run, []string{"dashboard", log}},
	} {
		_, out, errOut := tt.run(tt.args...)
		if all := out + errOut; strings.ContainsAny(all, "\x1b\a\u202e") || !strings.Contains(all, "HACKED") && !strings.Contains(all, "storage") {
			t.Errorf("%q prints:\n%q", tt.args, all)
		}
	}

	var out bytes.Buffer
	printRunReports(&out, []source{{name: hostile, report: explain.Report{Findings: []explain.Finding{{Entry: &entries(t)[0]}}}}})
	if strings.ContainsAny(out.String(), "\x1b\u202e") || !strings.Contains(out.String(), "In a?[2J") {
		t.Errorf("run --log prints:\n%q", out.String())
	}
	out.Reset()
	found, err := outage.Scan(folder)
	var results []outage.Result
	for _, d := range found {
		results = append(results, outage.Result{Name: d.Service.Name, Reason: d.Reason, Indicator: "error"})
	}
	printStatus(&out, results)
	if err != nil || strings.ContainsAny(out.String(), "\x1b\u202e") || !strings.Contains(out.String(), `"stripe" in a?[2J`) {
		t.Errorf("scan: %v, prints:\n%q", err, out.String())
	}
	if got := printableError(errors.New("one\ntwo\x1b")); got != "one\ntwo?" {
		t.Errorf("an error with two lines: %q", got)
	}
}

func TestDoctorExclude(t *testing.T) {
	folder := sickShop(t)
	code, out, _ := doctorApp(t, "v0.6.0", folder, "--offline", "--exclude", "app/**", "--exclude", "storage/**")
	if code != exitOK || !strings.Contains(out, "– Code       found no code that Oopsdex can check") || !strings.Contains(out, "– Logs       found no logs") {
		t.Errorf("--exclude: exit code %d\n%s", code, out)
	}
}

func TestDoctorMistakes(t *testing.T) {
	folder := t.TempDir()
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--yaml"}, "unknown option --yaml"},
		{[]string{"--json", "--markdown"}, "--markdown and --json"},
		{[]string{folder, folder}, "one folder at a time"},
		{[]string{filepath.Join(folder, "missing")}, "there is no folder"},
	} {
		if code, _, errOut := doctorApp(t, "v0.6.0", tt.args...); code != exitFailure || !strings.Contains(errOut, tt.want) {
			t.Errorf("doctor %v: exit code %d, %q", tt.args, code, errOut)
		}
	}
}

func TestQuoteArg(t *testing.T) {
	for _, tt := range []struct{ path, system, want string }{
		{"logs/laravel.log", "linux", "logs/laravel.log"},
		{"my shop/logs", "darwin", "'my shop/logs'"},
		{"logs/x$(whoami).log", "linux", "'logs/x$(whoami).log'"},
		{"logs/a;whoami", "linux", "'logs/a;whoami'"},
		{`C:\Users\RUNNER~1\laravel.log`, "windows", `C:\Users\RUNNER~1\laravel.log`},
		{`my shop\logs`, "windows", `"my shop\logs"`},
		{"a&whoami.log", "windows", `"a&whoami.log"`},
		{"x$(whoami)`”.log", "windows", "\"x`$(whoami)```”.log\""},
	} {
		if got := quoteArg(tt.path, tt.system); got != tt.want {
			t.Errorf("%s on %s: got %s, want %s", tt.path, tt.system, got, tt.want)
		}
	}
}

func TestDoctorServiceDown(t *testing.T) {
	folder := t.TempDir()
	writeIn(t, folder, "index.php", "<?php\necho 1;\n")
	writeIn(t, folder, ".github/workflows/ci.yml", "on: push\n")
	code, out, _ := doctorApp(t, "v0.6.0", folder, "--json")
	var report struct{ Areas []doctorLine }
	json.Unmarshal([]byte(out), &report)
	services := report.Areas[5]
	if code != exitProblem || services.Area != "Services" || services.Status != statusProblem || services.Summary != "GitHub is down" ||
		services.Command != "oopsdex scan "+real(t, folder) {
		t.Errorf("exit code %d, %+v", code, services)
	}
}

func TestDoctorFoundNothing(t *testing.T) {
	lines := []doctorLine{{Area: "Code", Status: statusSkipped}, {Area: "Oopsdex", Status: statusOK}}
	if !foundNothing(lines) {
		t.Error("an empty folder with the internet counts as looked at")
	}
	if foundNothing(append(lines, doctorLine{Area: "Logs", Status: statusOK})) {
		t.Error("a project counts as empty")
	}
}
