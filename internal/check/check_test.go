package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// writeProject writes files to a new folder and returns its path.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func find(t *testing.T, root string) (Report, []string) {
	t.Helper()
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	report, err := Project(root, checks)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range report.Findings {
		for _, p := range f.Places {
			files = append(files, p.File)
		}
	}
	slices.Sort(files)
	return report, files
}

const unsafeGo = "package main\n\nvar q = fmt.Sprintf(\"SELECT * FROM users WHERE id = %s\", id)\n"

func TestProjectSkipsWhatIsNotYourCode(t *testing.T) {
	_, files := find(t, writeProject(t, map[string]string{
		"main.go":                       unsafeGo,
		"internal/storage/user.go":      unsafeGo,
		"vendor/x/x.go":                 unsafeGo,
		"node_modules/x/x.js":           "eval(code)",
		"main_test.go":                  unsafeGo,
		"tests/helper.go":               unsafeGo,
		"notes.txt":                     unsafeGo,
		"public/app.min.js":             "eval(code)",
		"storage/framework/views/a.php": `<?php DB::select("$x");`,
		"huge.go":                       unsafeGo + strings.Repeat("// long\n", 1<<17),
	}))
	if want := []string{"internal/storage/user.go", "main.go"}; !slices.Equal(files, want) {
		t.Errorf("found problems in %v, want %v", files, want)
	}
}

func TestProjectPlace(t *testing.T) {
	report, _ := find(t, writeProject(t, map[string]string{"a/main.go": unsafeGo}))
	if len(report.Findings) != 1 || report.Files != 1 {
		t.Fatalf("got %+v", report)
	}
	f := report.Findings[0]
	want := Place{File: "a/main.go", Line: 3, Text: `var q = fmt.Sprintf("SELECT * FROM users WHERE id = %s", id)`}
	if f.Check.ID != "security/go/sql-injection" || !slices.Equal(withoutNear(f.Places), []Place{want}) {
		t.Errorf("got %s %+v", f.Check.ID, f.Places)
	}
}

func TestCommentsAndIgnore(t *testing.T) {
	const query = "db.query(`SELECT * FROM ${table}`);"
	for name, tt := range map[string]struct {
		code  string
		found bool
	}{
		"code":                  {"eval(code)", true},
		"switched off":          {"// eval(code)", false},
		"ignored on the line":   {"eval(code) // oopsdex:ignore our own file", false},
		"ignored on line above": {"// oopsdex:ignore our own file\neval(code)", false},
		"ignored further above": {"// oopsdex:ignore our own file\nrun()\neval(code)", true},
		"only this line":        {query + " // oopsdex:ignore a fixed list\neval(code)", true},
		"not a comment":         {"const msg = 'write oopsdex:ignore';\neval(code)", true},
		"comment before mark":   {"/* our own file, oopsdex:ignore */\neval(code)", false},
		"mark before code":      {"/* oopsdex:ignore */ run();\neval(code)", true},
		"code after comment":    {"/* eslint-disable-next-line no-eval */ eval(code)", true},
		"two comments":          {"/* old */ /* eval(code) */", false},
		"comment not closed":    {"/* eval(code)\n*/", false},
	} {
		_, files := find(t, writeProject(t, map[string]string{"a.js": tt.code}))
		if found := len(files) > 0; found != tt.found {
			t.Errorf("%s: found = %v, want %v", name, found, tt.found)
		}
	}
}

// TestCommentsInOtherLanguages: "#" without a space is a comment in Python, but code in Rust.
func TestCommentsInOtherLanguages(t *testing.T) {
	const key = "K=sk_live_" + "0123456789abcdef"
	_, files := find(t, writeProject(t, map[string]string{
		"off.py":            "#eval(code)",
		"on.py":             "eval(code)",
		"a.rs":              "#[test] fn a() { Command::new(\"sh\").arg(\"-c\").arg(format!(\"ls {}\", dir)); }",
		"above.ini":         "; oopsdex:ignore for a demo\n" + key,
		"above.sql":         "-- oopsdex:ignore for a demo\n" + key,
		"above.twig":        "{# oopsdex:ignore for a demo #}\n" + key,
		"above.php":         "<?php // oopsdex:ignore for a demo ?>\n" + key,
		"above.bat":         "REM oopsdex:ignore for a demo\n" + key,
		"above.txt":         "oopsdex:ignore for a demo\n" + key,
		"above.conf":        "#oopsdex:ignore for a demo\n" + key,
		"config.yml":        "a: 1 # oopsdex:ignore for a demo\n" + key,
		"config.properties": "# oopsdex:ignore for a demo\n" + key + "\n" + key,
	}))
	if want := []string{"a.rs", "config.properties", "config.yml", "on.py"}; !slices.Equal(files, want) {
		t.Errorf("found problems in %v, want %v", files, want)
	}
}

// TestLanguages checks that a file in the handbook is enough to add a language.
// TestLongComments checks that code in a comment over several lines isn't reported, but a
// password in it is, and code after its end too.
func TestLongComments(t *testing.T) {
	const query = `db.query("SELECT * FROM users WHERE id=" + req.query.id)`
	for name, tt := range map[string]struct {
		text  string
		lines []int
	}{
		"the example of #1178": {"/*\n  old code:\n  " + query + "\n*/\n", nil},
		"after the end":        {"/*\n" + query + "\n*/ " + query + "\n/* a */ " + query + "\n", []int{3, 4}},
		"in the same line":     {"run() /* " + query + " */\n", nil},
		"in a text":            {"glob('src/*')\n" + query + "\nglob('*/a')\n", []int{2}},
		"a key":                {"/*\n  AKIAQ3EGR7XNP2LMZK5T\n*/\n", []int{2}},
	} {
		report, _ := find(t, writeProject(t, map[string]string{"app.js": tt.text}))
		var lines []int
		for _, f := range report.Findings {
			for _, p := range f.Places {
				lines = append(lines, p.Line)
			}
		}
		slices.Sort(lines)
		if !slices.Equal(slices.Compact(lines), tt.lines) {
			t.Errorf("%s: found lines %v, want %v\n%s", name, lines, tt.lines, tt.text)
		}
	}
}

func TestLanguages(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	cobol := handbook.Check{ID: "security/cobol/sql-injection", Files: []string{"*.cbl"}}
	php := handbook.Check{ID: "security/php/laravel/mass-assignment", Files: []string{"*.php"}}

	text := Languages(append(checks, cobol))
	for _, want := range []string{"JavaScript, TypeScript, ", "PHP", "Python", "Go", "Rust", " and Cobol"} {
		if strings.Count(text, want) != 1 {
			t.Errorf("%q must have %q once", text, want)
		}
	}
	for want, checks := range map[string][]handbook.Check{
		"":              nil,
		"Cobol":         {cobol, cobol},
		"Cobol and PHP": {cobol, php},
	} {
		if got := Languages(checks); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestProjectMissingFolder(t *testing.T) {
	if _, err := Project(filepath.Join(t.TempDir(), "nope"), nil); err == nil {
		t.Error("a missing folder must be an error")
	}
}

func TestSecrets(t *testing.T) {
	const key = "AKIA0123456789ABCDEF"
	report, files := find(t, writeProject(t, map[string]string{
		".git/HEAD":           "",
		".gitignore":          "/.env\n*.key\n",
		".env":                "DB_PASSWORD=Winter2024",
		"api/.env":            "DB_PASSWORD=Winter2024", // Git doesn't ignore this one
		"server.key":          "-----BEGIN PRIVATE KEY-----",
		"deploy/server.pem":   "-----BEGIN PRIVATE KEY-----",
		"config.yml":          "access: " + key,
		"src/a.js":            "// const old = '" + key + "';", // comments leak too
		"src/b.js":            "const s3 = { accessKeyId: '" + key + "', secretAccessKey: 'wJalrXUtnFEMI/K7MDENG' };",
		"src/c.js":            "const id = '" + key + "'; // oopsdex:ignore made up for the tests",
		"photo.jpg":           "\x00\x01 " + key,
		"node_modules/x/a.js": key,
	}))
	if want := []string{"api/.env", "config.yml", "deploy/server.pem", "src/a.js", "src/b.js"}; !slices.Equal(files, want) {
		t.Errorf("found secrets in %v, want %v", files, want)
	}
	for _, f := range report.Findings {
		for _, p := range f.Places {
			for _, secret := range []string{"Winter2024", key, "wJalr"} {
				if strings.Contains(p.Text, secret) {
					t.Errorf("%s:%d shows a secret: %s", p.File, p.Line, p.Text)
				}
			}
		}
	}
}

// TestSecretInGit: .gitignore does nothing for a file that Git has already.
func TestSecretInGit(t *testing.T) {
	root := writeProject(t, map[string]string{
		".gitignore": ".env\n.env.*\n", ".env": "DB_PASSWORD=Winter2024", "api/.env": "DB_PASSWORD=Winter2024", "api/.env.local": "DB_PASSWORD=Winter2024",
	})
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", "api/.env"}, {"commit", "-qm", "Start"}} {
		args = append([]string{"-C", root, "-c", "user.name=Ana", "-c", "user.email=ana@example.com", "-c", "commit.gpgsign=false"}, args...)
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Skipf("git: %v\n%s", err, out)
		}
	}
	if _, files := find(t, root); !slices.Equal(files, []string{"api/.env"}) {
		t.Errorf("found secrets in %v", files)
	}
	if _, files := find(t, filepath.Join(root, "api")); !slices.Equal(files, []string{".env"}) {
		t.Errorf("from the folder api, found secrets in %v", files)
	}
}

// TestSecretInOtherFinding checks a line that another check reports.
func TestSecretInOtherFinding(t *testing.T) {
	report, _ := find(t, writeProject(t, map[string]string{
		"a.php": "<?php exec(\"mysql -u root --password='Winter2024' $db\"); $password = 'Winter2024';",
	}))
	if len(report.Findings) != 2 {
		t.Fatalf("got %d findings, want 2", len(report.Findings))
	}
	for _, f := range report.Findings {
		if text := f.Places[0].Text; strings.Contains(text, "Winter2024") {
			t.Errorf("%s shows the password: %s", f.Check.ID, text)
		}
	}
}

// TestSettingsWithoutGit: a folder that isn't in Git shares nothing, so .env is fine there.
func TestSettingsWithoutGit(t *testing.T) {
	if _, files := find(t, writeProject(t, map[string]string{".env": "DB_PASSWORD=Winter2024"})); len(files) > 0 {
		t.Errorf("found secrets in %v", files)
	}
}

// TestProjectWatched: the app says what nobody read, and why.
func TestProjectWatched(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root := writeProject(t, map[string]string{
		".git/HEAD": "", ".gitignore": ".env\n", ".env": "DB_PASSWORD=Winter2024",
		"main.go": unsafeGo, "b.go": "package main\n", "main_test.go": unsafeGo, "tests/a.go": unsafeGo, "public/app.min.js": "eval(code)",
		"node_modules/x/x.js": "eval(code)", "photo.jpg": "\x00", "odd.js": "\x00\x01", "video.mp4": strings.Repeat("\x00", 1<<21), "huge.go": strings.Repeat("// long\n", 1<<18),
	})
	var mu sync.Mutex
	most, seen := 0, 0
	report, err := ProjectWatched(context.Background(), root, checks, func(p Progress) {
		mu.Lock()
		defer mu.Unlock()
		most, seen = max(most, p.Total), seen+1
		if p.Done >= p.Total || p.File == "" {
			t.Errorf("got %+v", p)
		}
	})
	if err != nil || report.Stopped || report.Rest != 0 || len(report.Findings) != 1 || seen != most || most < 3 {
		t.Errorf("got %+v, %v, with %d of %d files", report, err, seen, most)
	}
	left := map[project.Why][]string{}
	for _, l := range report.Left {
		if left[l.Why] = l.Names; l.Count != len(l.Names) {
			t.Errorf("%s: %d, but %q", l.Why, l.Count, l.Names)
		}
	}
	for why, want := range map[project.Why][]string{
		project.WhyPackages: {".git", "node_modules"}, project.WhyTests: {"main_test.go", "tests"}, project.WhyGenerated: {"public/app.min.js"},
		project.WhyBig: {"huge.go"}, WhyNotText: {"odd.js"}, WhyBigOther: {"video.mp4"},
	} {
		if !slices.Equal(left[why], want) {
			t.Errorf("%s: got %q, want %q", why, left[why], want)
		}
	}
	if !slices.Contains(left[project.WhyOther], "photo.jpg") {
		t.Errorf("got %q", left[project.WhyOther])
	}
	if !slices.Equal(report.Private, []string{".env"}) {
		t.Errorf("got the private files %q", report.Private)
	}
}

func TestProjectStopped(t *testing.T) {
	files := map[string]string{}
	for _, name := range strings.Split("abcdefghijklmnopqrstuvwxyz", "") {
		for _, more := range []string{"1", "2", "3", "4"} {
			files[name+more+".go"] = unsafeGo
		}
	}
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root := writeProject(t, files)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	report, err := ProjectWatched(ctx, root, checks, func(p Progress) {
		if p.Done > 0 {
			stop()
		}
	})
	found := 0
	for _, f := range report.Findings {
		found += len(f.Places)
	}
	if err != nil || !report.Stopped || report.Rest == 0 || found == 0 || found+report.Rest != len(files) || report.Files != found {
		t.Errorf("%d files, %d are left, and %d places: %v", report.Files, report.Rest, found, err)
	}
	if report, err := ProjectWatched(ctx, root, checks, func(Progress) {}); err != nil || !report.Stopped || report.Files != 0 {
		t.Errorf("before the start: %+v, %v", report, err)
	}
}
