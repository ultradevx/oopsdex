package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func readSARIF(t *testing.T, args ...string) (sarifRun, int, string) {
	t.Helper()
	code, out, errOut := oopsdexHere(append([]string{"check", "--sarif"}, args...)...)
	var log sarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil {
		t.Fatalf("%v\n%s%s", err, out, errOut)
	}
	if log.Version != "2.1.0" || !strings.Contains(log.Schema, "sarif-2.1.0") || len(log.Runs) != 1 {
		t.Fatalf("version %q, schema %q, %d runs", log.Version, log.Schema, len(log.Runs))
	}
	return log.Runs[0], code, out
}

func TestCheckSARIF(t *testing.T) {
	t.Chdir(t.TempDir())
	folder := filepath.Join("back end", "src")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, folder, "main.go", "package main\n\nc.InsecureSkipVerify = true\n")
	writeFile(t, folder, "a #1.js", "const x = 1\ndb.query(`SELECT * FROM users WHERE id = ${id}`)\nconst db = { password: \"Winter2024!\" }\n")

	run, code, out := readSARIF(t)
	if code != exitProblem || len(run.Results) != 3 {
		t.Fatalf("exit code %d, %d results\n%s", code, len(run.Results), out)
	}
	var places []string
	for _, r := range run.Results {
		rule := run.Tool.Driver.Rules[r.RuleIndex]
		if rule.ID != r.Rule || !strings.HasPrefix(r.Message.Text, rule.Short.Text) || r.Level != "warning" {
			t.Errorf("the result %+v has the rule %+v", r, rule)
		}
		if rule.HelpURL != website+rule.ID+"/" || !strings.Contains(rule.Help.Markdown, "## Fix\n\n1. ") || !slices.Contains(rule.Properties.Tags, "security") {
			t.Errorf("the rule %+v misses something", rule)
		}
		if len(r.Locations) != 1 {
			t.Fatalf("%d locations, but GitHub needs one: %+v", len(r.Locations), r)
		}
		at := r.Locations[0].Physical
		places = append(places, r.Rule+" "+at.File.URI+" "+string(rune('0'+at.Region.Line)))
	}
	slices.Sort(places)
	want := []string{
		"security/go/tls-check-off back%20end/src/main.go 3",
		"security/js/node/sql-injection back%20end/src/a%20%231.js 2",
		"security/secrets/password-in-code back%20end/src/a%20%231.js 3",
	}
	if !slices.Equal(places, want) {
		t.Errorf("got  %q\nwant %q", places, want)
	}
	if strings.Contains(out, "Winter2024") {
		t.Error("the password is in the output")
	}

	// GitHub looks for the files from the main folder of the repository.
	for given, uri := range map[string]string{
		folder: "back%20end/src/main.go",
		"." + string(filepath.Separator) + folder: "back%20end/src/main.go",
	} {
		if run, _, _ = readSARIF(t, given); run.Results[0].Locations[0].Physical.File.URI != uri {
			t.Errorf("check --sarif %s: %+v, want %s", given, run.Results[0].Locations[0].Physical.File, uri)
		}
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if run, _, _ = readSARIF(t, filepath.Join(here, folder)); run.Results[0].Locations[0].Physical.File.URI != "back%20end/src/main.go" {
		t.Errorf("a full path inside this folder: %+v", run.Results[0].Locations[0].Physical.File)
	}
	t.Chdir(t.TempDir())
	if run, _, _ = readSARIF(t, filepath.Join(here, folder)); run.Results[0].Locations[0].Physical.File.URI != "main.go" {
		t.Errorf("a folder somewhere else: %+v", run.Results[0].Locations[0].Physical.File)
	}
}

func TestCheckSARIFNothingFound(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "package main\n")
	run, code, out := readSARIF(t, folder)
	if code != exitOK || !strings.Contains(out, `"results": []`) {
		t.Errorf("exit code %d, results %+v", code, run.Results)
	}
	// Without a problem, the rules still say what was checked.
	var list []struct{ ID string }
	_, all, _ := oopsdex("", "list", "security", "--json")
	if err := json.Unmarshal([]byte(all), &list); err != nil {
		t.Fatal(err)
	}
	if len(run.Tool.Driver.Rules) != len(list) || len(list) == 0 {
		t.Errorf("%d rules for %d checks", len(run.Tool.Driver.Rules), len(list))
	}
}

func TestCheckSARIFMistakes(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "package main\n")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--sarif", "--json"}, "two formats"},
		{[]string{"--sarif", "--fix"}, "doesn't work with --fix"},
		{[]string{"--sarif", "--staged"}, "doesn't work with --fix, --staged"},
		{[]string{"--sarif", "--since", "main"}, "doesn't work with --fix, --staged, --since"},
		{[]string{"--sarif", "--online"}, "or --online"},
	} {
		code, out, errOut := oopsdex("", append([]string{"check", folder}, tt.args...)...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("check %v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
	if code, _, errOut := oopsdex("", "packages", "--sarif", folder); code != exitFailure || !strings.Contains(errOut, "unknown option --sarif") {
		t.Errorf("packages --sarif: exit code %d, %s", code, errOut)
	}
}
