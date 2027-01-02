package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestCheckHistory(t *testing.T) {
	write, git := newRepo(t)
	t.Setenv("GIT_AUTHOR_DATE", "2025-03-04T23:30:00+0300")
	write("src/upload.js", "const s3 = connect()\n\nconst id = 'AKIAQ3EGR7XNP2LMZK5T'\n")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	commit := strings.TrimSpace(git("rev-parse", "HEAD"))
	write("src/upload.js", "const s3 = connect()\n")
	git("commit", "-q", "-a", "-m", "second")

	if code, out, errOut := oopsdexHere("check"); code != exitOK {
		t.Errorf("the files of today: exit code %d\n%s%s", code, out, errOut)
	}
	code, out, errOut := oopsdexHere("check", "--history")
	if code != exitProblem || errOut != "" {
		t.Errorf("exit code %d, %s", code, errOut)
	}
	for _, want := range []string{
		"2 commits of all branches and tags · 2 versions of 1 file",
		"An AWS access key is in the code\n  Possible problem in an old commit\n\n  src/upload.js:3\n",
		"It was added in commit " + commit[:10] + " on 2025-03-04.\n",
		"make each one useless",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in\n%s", want, out)
		}
	}
	if strings.Contains(out, "oopsdex:ignore") {
		t.Errorf("nobody can add a comment to an old commit:\n%s", out)
	}

	_, out, _ = oopsdexHere("check", "--history", "--json", "src")
	var list []jsonProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) != 1 {
		t.Fatalf("error %v\n%s", err, out)
	}
	if p := list[0]; p.File != "upload.js" || p.Line != 3 || p.Commit != commit || p.Date != "2025-03-04" || p.ID != "security/secrets/aws-access-key" {
		t.Errorf("got %+v", p)
	}
	if code, out, _ := oopsdexHere("check", "--history", "--exclude", "upload.js", "."); code != exitFailure || out != "" {
		t.Errorf("everything left out: exit code %d\n%s", code, out)
	}
	write("fine.js", "start()\n")
	git("add", "-A")
	git("commit", "-q", "-m", "third")
	if code, out, _ := oopsdexHere("check", "--history", "--exclude", "upload.js"); code != exitOK || !strings.Contains(out, "No known passwords or keys found") {
		t.Errorf("without the file: exit code %d\n%s", code, out)
	}
	if code, out, _ := oopsdexHere("check", "--history", "--exclude", "upload.js", "--json"); code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("without the file, as JSON: exit code %d\n%s", code, out)
	}
	if _, out, _ := oopsdexHere("check", "--json"); strings.Contains(out, `"commit"`) {
		t.Errorf("a commit without --history:\n%s", out)
	}
}

// TestCheckHistorySARIF checks that two keys that were in the same line are two problems.
func TestCheckHistorySARIF(t *testing.T) {
	write, git := newRepo(t)
	for _, key := range []string{"AKIAQ3EGR7XNP2LMZK5T", "AKIAZ7WMB4TKC9XPVH2D"} {
		write("a b.js", "use('"+key+"')\n")
		git("add", "-A")
		git("commit", "-q", "-m", "new key")
	}
	code, out, errOut := oopsdexHere("check", "--history", "--sarif")
	var log sarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil || code != exitProblem {
		t.Fatalf("exit code %d, error %v\n%s%s", code, err, out, errOut)
	}
	results := log.Runs[0].Results
	if len(results) != 2 || results[0].Prints == nil || results[1].Prints == nil || results[0].Prints.Line == results[1].Prints.Line {
		t.Fatalf("got %+v", results)
	}
	commit := strings.TrimSpace(git("rev-parse", "HEAD"))
	if r := results[1]; !strings.Contains(r.Message.Text, "It was added in commit "+commit[:10]) || r.Locations[0].Physical.File.URI != "a%20b.js" || r.Locations[0].Physical.Region.Line != 1 {
		t.Errorf("got %+v", r)
	}
	if _, again, _ := oopsdexHere("check", "--history", "--sarif"); again != out {
		t.Error("a second run gives something else, so GitHub would see new problems")
	}
}

// TestCheckHistoryHidesSecrets puts every unsafe example of the handbook into an old commit.
func TestCheckHistoryHidesSecrets(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS(repoFolder))
	if err != nil {
		t.Fatal(err)
	}
	write, git := newRepo(t)
	var secrets []string
	want := map[string]bool{}
	for _, c := range checks {
		if !c.IsSecret() {
			continue
		}
		want[c.ID] = true
		for i, unsafe := range c.Unsafe {
			name := strings.NewReplacer("**", "x", "*", "x").Replace(c.Files[0])
			write(fmt.Sprintf("%s/%d/%s", filepath.Base(c.ID), i, name), unsafe+"\n")
			for _, s := range c.Secrets(unsafe) {
				if len(s) >= 8 {
					secrets = append(secrets, s)
				}
			}
		}
	}
	if len(want) < 12 || len(secrets) < 30 {
		t.Fatalf("only %d checks and %d secrets", len(want), len(secrets))
	}
	git("add", "-A", "-f")
	git("commit", "-q", "-m", "first")
	git("rm", "-q", "-r", ".")
	git("commit", "-q", "-m", "second")

	for _, format := range []string{"--json", "--sarif", ""} {
		args := []string{"check", "--history"}
		if format != "" {
			args = append(args, format)
		}
		code, out, errOut := oopsdexHere(args...)
		if code != exitProblem || errOut != "" {
			t.Errorf("%s: exit code %d, %s", format, code, errOut)
		}
		if format == "--json" {
			var list []jsonProblem
			if err := json.Unmarshal([]byte(out), &list); err != nil {
				t.Fatal(err)
			}
			// The texts of the handbook have examples like password-in-code, so only what is
			// from the commits counts.
			out = ""
			for _, p := range list {
				delete(want, p.ID)
				out += p.File + p.Text + p.Commit + p.Date + "\n"
			}
			if len(want) > 0 {
				t.Errorf("nothing found by %v", want)
			}
		}
		for _, s := range secrets {
			if strings.Contains(out, s) {
				t.Errorf("%s: the secret of an example is in the output: %s", format, s)
			}
		}
	}
}

func TestCheckHistoryIncomplete(t *testing.T) {
	write, git := newRepo(t)
	write("a.js", "start()\n")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	from := filepath.ToSlash(must(os.Getwd()))
	if runtime.GOOS == "windows" {
		from = "/" + from
	}
	write("a.js", "go()\n")
	git("commit", "-q", "-a", "-m", "second")
	git("clone", "-q", "--depth", "1", "file://"+from, "clean copy")
	write("a.js", "use('AKIAQ3EGR7XNP2LMZK5T')\n")
	git("commit", "-q", "-a", "-m", "third")
	git("clone", "-q", "--depth", "1", "file://"+from, "copy")

	for _, format := range []string{"--json", "--sarif", "--no-cache"} {
		code, out, errOut := oopsdexHere("check", "--history", format, "clean copy")
		if code != exitFailure || !strings.Contains(errOut, "git fetch --unshallow") || !strings.Contains(errOut, "only has the last commit.") {
			t.Errorf("%s: a copy without old commits looks clean: exit code %d\n%s%s", format, code, out, errOut)
		}
		if format == "--json" && strings.TrimSpace(out) != "[]" {
			t.Errorf("not JSON: %s", out)
		}
	}
	code, out, errOut := oopsdexHere("check", "--history", "copy")
	if code != exitProblem || !strings.Contains(errOut, "git fetch --unshallow") || !regexp.MustCompile(`(?s)a\.js:1\n.*It is in commit \w{10} from [\d-]{10}, and perhaps in an older one\.\n`).MatchString(out) {
		t.Errorf("exit code %d\n%s%s", code, out, errOut)
	}

	// A content that Git has lost.
	id := strings.TrimSpace(git("rev-parse", "HEAD~1:a.js"))
	if err := os.Remove(filepath.Join(".git", "objects", id[:2], id[2:])); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := oopsdexHere("check", "--history"); code != exitProblem || !strings.Contains(errOut, "for example a.js") {
		t.Errorf("a missing content: exit code %d\n%s%s", code, out, errOut)
	}
}

func TestCheckHistoryErrors(t *testing.T) {
	write, git := newRepo(t)
	if code, out, errOut := oopsdexHere("check", "--history"); code != exitFailure || out != "" || !strings.Contains(errOut, "has no commits yet") {
		t.Errorf("no commits: exit code %d\n%s%s", code, out, errOut)
	}
	write("tests/a.js", "start()\n")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	if code, out, errOut := oopsdexHere("check", "--history"); code != exitFailure || out != "" || !strings.Contains(errOut, "Tests and installed packages are left out") {
		t.Errorf("only tests: exit code %d\n%s%s", code, out, errOut)
	}
	for _, more := range [][]string{{"--fix"}, {"--staged"}, {"--since", "main"}, {"--online"}, {"--plugin", "a.wasm"}, {"--look"}} {
		if code, out, errOut := oopsdexHere(append([]string{"check", "--history"}, more...)...); code != exitFailure || out != "" || !strings.Contains(errOut, "It doesn't work with") {
			t.Errorf("%q: exit code %d\n%s%s", more, code, out, errOut)
		}
	}
}

// TestCheckHistoryStartsNothing checks that the settings of a project can't start a program.
func TestCheckHistoryStartsNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test needs a shell script")
	}
	write, git := newRepo(t)
	write("a.js", leaked)
	write(".gitattributes", "*.js filter=bad diff=bad merge=bad\n")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	// A commit that says that it is signed, so that Git would start a program to check it.
	commit := strings.Replace(git("cat-file", "commit", "HEAD"), "\n\n", "\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n -----END PGP SIGNATURE-----\n\n", 1)
	write("commit.txt", commit)
	git("update-ref", "HEAD", strings.TrimSpace(git("hash-object", "-t", "commit", "-w", "commit.txt")))

	dir := must(os.Getwd())
	bad := filepath.Join(dir, "bad.sh")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\ntouch '"+dir+"/started'\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"core.fsmonitor", "filter.bad.clean", "filter.bad.smudge", "filter.bad.process", "diff.bad.textconv", "diff.bad.command",
		"diff.external", "merge.bad.driver", "core.pager", "pager.log", "gpg.program", "gpg.openpgp.program"} {
		git("config", name, bad)
	}
	git("config", "log.showSignature", "true")
	git("log", "-1") // the test only means something if Git starts the program here
	if _, err := os.Stat("started"); err != nil {
		t.Error("git log doesn't start the program, so this test checks nothing")
	}
	os.Remove("started")
	if got := places(t, "--history"); !slices.Equal(got, []string{"a.js"}) {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat("started"); err == nil {
		t.Error("a setting of the project started a program")
	}
}
