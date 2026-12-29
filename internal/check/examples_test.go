package check

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Every check has a real file in examples/security/ that people can open in their editor
// to see it work. ExampleFor says how it is named.
func TestExamples(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	const dir = "../../examples/security"
	var files []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name, _ := filepath.Rel(dir, path)
		if name = filepath.ToSlash(name); name != "README.md" {
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(dir + "/README.md")
	if err != nil {
		t.Fatal(err)
	}
	mine := map[string][]string{} // check ID → its example files
	for _, f := range files {
		if !strings.Contains(string(readme), "("+strings.ReplaceAll(f, " ", "%20")+")") {
			t.Errorf("examples/security/README.md doesn't link to %s. Add it to the table", f)
		}
		c := ExampleFor(f, checks)
		if c == nil {
			t.Errorf("examples/security/%s belongs to no check. Name it after the check, like examples/security/python/eval.py", f)
			continue
		}
		mine[c.ID] = append(mine[c.ID], f)
	}

	report, err := Project(dir, checks)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string][]Place{} // check ID → what it found in the examples
	for _, f := range report.Findings {
		for _, p := range f.Places {
			if c := ExampleFor(p.File, checks); c == nil || c.ID != f.Check.ID {
				t.Errorf("%s:%d: %s finds this line, but the file is an example for another check. An example should only show its own problem",
					p.File, p.Line, f.Check.ID)
				continue
			}
			found[f.Check.ID] = append(found[f.Check.ID], p)
		}
	}
	for i := range checks {
		c := &checks[i]
		switch {
		case len(mine[c.ID]) == 0:
			t.Errorf("%s has no example. Add a real file to examples/security/, like examples/security/%s.py", c.ID, strings.TrimPrefix(c.ID, "security/"))
		case len(found[c.ID]) == 0:
			t.Errorf("%s finds nothing in its example %v", c.ID, mine[c.ID])
		case len(c.AutoFix) > 0 && !slices.ContainsFunc(found[c.ID], func(p Place) bool { return p.Fix != nil }):
			t.Errorf("%s can fix lines by itself, so its example should have a line that Fix it changes", c.ID)
		}
	}
}

// The AWS key check must also read Terraform files, so it has a second example in Terraform.
func TestAWSKeyTerraformExample(t *testing.T) {
	const id = "security/secrets/aws-access-key"
	const file = "../../examples/security/secrets/aws-access-key.tf"
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("%s has no Terraform example: examples/security/secrets/aws-access-key.tf is missing", id)
	}
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	report, err := Project("../../examples/security/secrets", checks)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range report.Findings {
		if f.Check.ID != id {
			continue
		}
		for _, p := range f.Places {
			if strings.HasSuffix(p.File, ".tf") {
				return
			}
		}
	}
	t.Errorf("%s finds nothing in examples/security/secrets/aws-access-key.tf", id)
}

func TestExampleFor(t *testing.T) {
	checks := []handbook.Check{{ID: "security/python/sql"}, {ID: "security/python/sql-injection"}, {ID: "security/php/laravel/debug-mode-on"}}
	for file, want := range map[string]string{
		"python/sql.py":                            "security/python/sql",
		"python/sql-injection.py":                  "security/python/sql-injection",
		"python/sql-injection.fastapi.py":          "security/python/sql-injection",
		"php/laravel/debug-mode-on/config/app.php": "security/php/laravel/debug-mode-on",
		"php/debug-mode-on.php":                    "",
		"python/sql-other.py":                      "",
		"README.md":                                "",
	} {
		got := ""
		if c := ExampleFor(file, checks); c != nil {
			got = c.ID
		}
		if got != want {
			t.Errorf("%s belongs to %q, want %q", file, got, want)
		}
	}
}
