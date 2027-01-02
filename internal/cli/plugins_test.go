package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckPlugin(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "empty-catch.wasm")
	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", file, "../../examples/plugins/empty-catch")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	broken := filepath.Join(dir, "broken.wasm")
	writeFile(t, dir, "broken.wasm", "\x00asm\x01\x00\x00\x00\x01")
	app, clean, repo := filepath.Join(dir, "app"), filepath.Join(dir, "clean"), filepath.Join(dir, "repo")
	for _, folder := range []string{filepath.Join(app, "lib"), clean, repo} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, app, "a.js", "eval(req.query.x)\ntry {\n  verify(user)\n} catch (e) {\n}\ntry { b() } catch (e) {} // oopsdex:ignore\n")
	writeFile(t, app, "lib/b.cs", "try { A(); } catch {}\n") // no check of the handbook reads it
	writeFile(t, app, "lib/a.test.js", "try { a() } catch {}\n")

	code, out, errOut := oopsdex("", "check", "--plugin", file, app)
	if code != exitProblem || errOut != "" {
		t.Errorf("code %d, error %q", code, errOut)
	}
	for _, want := range []string{"2 code files", "● An error is caught and thrown away\n  Possible problem 2 of 2\n\n  a.js:4\n    3 |   verify(user)\n  > 4 | } catch (e) {\n    5 | }\n\n  lib/b.cs:1\n  > 1 | try { A(); } catch {}\n",
		"Text is run as JavaScript code", "https://cwe.mitre.org/data/definitions/390.html", "     2  An error is caught"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output has no %q:\n%s", want, out)
		}
	}
	// We know nothing about the fix of a plugin, also not that nobody tried it.
	if _, text, _ := strings.Cut(out, "● An error is caught"); strings.Contains(text, "✓ ") || strings.Contains(text, "○ ") {
		t.Errorf("the fix of the plugin has a label:\n%s", text)
	}

	// A broken plugin doesn't stop the others.
	code, out, errOut = oopsdex("", "check", "--json", "--plugin="+broken, "--plugin", file, app)
	var found []jsonProblem
	if err := json.Unmarshal([]byte(out), &found); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if code != exitProblem || len(found) != 3 || found[1].ID != "plugin/empty-catch" || found[1].Line != 4 {
		t.Errorf("code %d, found %+v", code, found)
	}
	if found[0].Tests == nil || found[1].Tests != nil {
		t.Errorf("only a check of the handbook has tests, but got %v and %v", found[0].Tests, found[1].Tests)
	}
	if !strings.Contains(errOut, "broken.wasm doesn't work: the file ends too early\nAll other checks ran as usual") {
		t.Errorf("the error is %q", errOut)
	}
	// It never looks like success.
	writeFile(t, clean, "a.js", "run()\n")
	if code, out, errOut := oopsdex("", "check", "--plugin", broken, clean); code != exitFailure || !strings.Contains(out, "No known problems found") || !strings.Contains(errOut, "broken.wasm") {
		t.Errorf("code %d, output %q, error %q", code, out, errOut)
	}

	var sarif sarifLog
	_, out, _ = oopsdex("", "check", "--sarif", "--plugin", file, app)
	if err := json.Unmarshal([]byte(out), &sarif); err != nil {
		t.Fatal(err)
	}
	results, rules := sarif.Runs[0].Results, sarif.Runs[0].Tool.Driver.Rules
	last := results[len(results)-1]
	if last.Rule != "plugin/empty-catch" || rules[last.RuleIndex].ID != last.Rule || rules[last.RuleIndex].HelpURL != "" {
		t.Errorf("SARIF has %+v with the rule %+v", last, rules[last.RuleIndex])
	}

	for want, args := range map[string][]string{
		"--plugin needs a .wasm file": {"check", app, "--plugin"},
		"can't open the plugin":       {"check", app, "--plugin", "nothing.wasm"},
		"have the same name":          {"check", app, "--plugin", file, "--plugin", file},
	} {
		if code, _, errOut := oopsdex("", args...); code != exitFailure || !strings.Contains(errOut, want) {
			t.Errorf("%v: code %d, error %q", args, code, errOut)
		}
	}

	// Only what is staged counts, and not what is on the disk.
	writeFile(t, repo, "a.js", "a()\ntry { a() } catch {}\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "a.js"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	writeFile(t, repo, "a.js", "a()\n")
	if code, out, errOut := oopsdex("", "check", "--staged", "--plugin", file, repo); code != exitProblem || !strings.Contains(out, "a.js:2") {
		t.Errorf("staged: code %d, output %q, error %q", code, out, errOut)
	}
}
