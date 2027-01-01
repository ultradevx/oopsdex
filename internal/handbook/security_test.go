package handbook

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/yaml"
)

func loadChecks(t testing.TB) []Check {
	t.Helper()
	checks, err := LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatalf("problems in handbook/security/:\n%v", err)
	}
	return checks
}

// TestHandbookSecurity checks every file in handbook/security/: it must find its
// unsafe code and leave its safe code alone.
func TestHandbookSecurity(t *testing.T) {
	checks := loadChecks(t)
	if len(checks) == 0 {
		t.Fatal("there are no security checks")
	}
	titles := map[string]string{}
	for i := range checks {
		c := &checks[i]
		t.Run(c.ID, func(t *testing.T) {
			if !validEntryID.MatchString(c.ID) || strings.Count(c.ID, "/") < 2 {
				t.Error("put the file in a folder for its stack, and use only lowercase letters, numbers and dashes in names")
			}
			if other, ok := titles[c.Title]; ok {
				t.Errorf("title is the same as in %s", other)
			}
			titles[c.Title] = c.ID
			if len([]rune(c.Title)) > 70 {
				t.Error("title is longer than 70 characters")
			}
			for _, text := range c.Unsafe {
				if !finds(t, c, text) {
					t.Errorf("the check doesn't find this unsafe code: %s", text)
				}
			}
			for _, text := range c.Safe {
				if finds(t, c, text) {
					t.Errorf("the check reports this safe code: %s", text)
				}
			}
			if c.YAML != nil {
				testYAMLRules(t, c)
			}
			for _, p := range c.Patterns {
				used := false
				for _, line := range c.Unsafe {
					used = used || p.re.MatchString(line)
				}
				if !used {
					t.Errorf("no unsafe example matches '%s'; add one that does", p.re)
				}
			}
			for _, re := range c.Except {
				used := false
				for _, line := range c.Safe {
					used = used || re.MatchString(line)
				}
				if !used {
					t.Errorf("no safe example needs the except '%s'; add one or remove it", re)
				}
			}
			if len(c.AutoFix) > 0 {
				testAutoFix(t, c, checks)
			}
			for n, line := range strings.Split(c.Risk+"\n"+c.Fix, "\n") {
				if len([]rune(line)) > 90 {
					t.Errorf("line %d of the text is longer than 90 characters, which is hard to read in a terminal: %s", n+1, line)
				}
			}
			// Unsafe code for one check must not be safe advice in another.
			for j := range checks {
				if j == i || !sameLanguage(c, &checks[j]) && !c.IsSecret() {
					continue
				}
				for _, line := range checks[j].Safe {
					if (c.YAML == nil || checks[j].YAML != nil) && finds(t, c, line) {
						t.Errorf("%s calls this safe, but this check reports it: %s", checks[j].ID, line)
					}
				}
			}
		})
	}
}

// finds tries a check on an example: a line, or a whole file for a check with yaml.
func finds(t *testing.T, c *Check, text string) bool {
	t.Helper()
	if c.YAML == nil {
		lines := strings.Split(text, "\n")
		found, fine := c.FollowIn([]byte(text), func(n int) []byte { return []byte(lines[n-1]) })
		for i, line := range lines {
			if c.Finds([]byte(line)) && !slices.Contains(fine, i+1) {
				return true
			}
		}
		return len(found) > 0
	}
	documents, err := yaml.Parse([]byte(text))
	if err != nil {
		t.Errorf("can't read this example: %v\n%s", err, text)
		return false
	}
	lines := strings.Split(text, "\n")
	found := c.FindsIn(documents, func(n int) []byte { return []byte(lines[n-1]) })
	return len(found) > 0 && c.MayFindIn([]byte(text))
}

// testYAMLRules checks that no rule is there for nothing.
func testYAMLRules(t *testing.T, c *Check) {
	alone := *c
	for _, r := range c.YAML {
		alone.YAML = []yaml.Rule{r}
		if !slices.ContainsFunc(c.Unsafe, func(text string) bool { return finds(t, &alone, text) }) {
			t.Errorf("no unsafe example needs '%s'; add one that does", r)
		}
	}
	alone = *c
	alone.When = nil
	if c.When != nil && !slices.ContainsFunc(c.Safe, func(text string) bool { return finds(t, &alone, text) }) {
		t.Error("no safe example needs when; add one, or remove it")
	}
}

// testAutoFix proves the fixes of a check with its examples. Each fix must turn each unsafe
// example that it lists into exactly its fixed line, which no check finds anymore. It must leave
// all other examples alone, also the ones of another fix.
func testAutoFix(t *testing.T, c *Check, checks []Check) {
	listed := map[string]bool{}
	for _, fix := range c.AutoFix {
		for _, ex := range fix.Fixed {
			listed[ex.Unsafe] = true
		}
	}
	for i := range c.AutoFix {
		testOneFix(t, c, &c.AutoFix[i], checks)
	}
	// An unsafe example that isn't listed shows where the fix isn't certain, so it must not
	// change it.
	for _, line := range c.Unsafe {
		if _, _, ok := c.FixLine(line); ok && !listed[line] {
			t.Errorf(`fix: it changes this unsafe example, so add it below "fixed:": %s`, line)
		}
	}
	for _, line := range c.Safe {
		if fixed, _, ok := c.FixLine(line); ok {
			t.Errorf("fix: it changes the safe example %s into %s", line, fixed)
		}
	}
}

func testOneFix(t *testing.T, c *Check, fix *AutoFix, checks []Check) {
	alone := *c // so that no other fix can do its work
	alone.AutoFix = []AutoFix{*fix}
	for _, other := range c.AutoFix {
		for _, ex := range other.Fixed {
			if _, _, ok := alone.FixLine(ex.Unsafe); ok && other.Title != fix.Title {
				t.Errorf("fix: %q and %q both change this example, so make one of them stricter: %s", fix.Title, other.Title, ex.Unsafe)
			}
		}
	}
	for _, ex := range fix.Fixed {
		if !fix.Replace.MatchString(ex.Unsafe) {
			t.Errorf("fix: replace doesn't match the unsafe example: %s", ex.Unsafe)
		}
		got, title, ok := c.FixLine(ex.Unsafe)
		switch {
		case !ok:
			t.Errorf("fix: it doesn't fix %s\nIt must change the line, and then the check must not find it anymore", ex.Unsafe)
		case title != fix.Title:
			t.Errorf("fix: %q changes the example of %q: %s", title, fix.Title, ex.Unsafe)
		case got != ex.Fixed:
			t.Errorf("fix: %s\nbecomes %s\nwant    %s", ex.Unsafe, got, ex.Fixed)
		}
		if c.Finds([]byte(ex.Fixed)) {
			t.Errorf("fix: the check still finds the fixed line: %s", ex.Fixed)
		}
		for j := range checks {
			if &checks[j] != c && sameLanguage(c, &checks[j]) && checks[j].Finds([]byte(ex.Fixed)) &&
				!checks[j].Finds([]byte(ex.Unsafe)) {
				t.Errorf("fix: %s finds a new problem in the fixed line: %s", checks[j].ID, ex.Fixed)
			}
		}
	}
}

// TestHide checks that a secret never appears in what Oopsdex shows.
func TestHide(t *testing.T) {
	checks := loadChecks(t)
	hide := func(line string) string {
		for i := range checks {
			if checks[i].IsSecret() {
				line = checks[i].Hide(line)
			}
		}
		return line
	}
	for line, want := range map[string]string{
		`key = "AKIA0123456789ABCDEF"`:                                  `key = "AKIA[hidden]"`,
		`a("sk_live_0123456789abcd-and.more"), b("sk_live_0123456789")`: `a("sk_l[hidden]"), b("sk_live_0123456789")`,
		`$password = 'geheim99';`:                                       `$password = '[hidden]';`,
		`jwt.sign({ id }, "mysecret");`:                                 `jwt.sign({ id }, "[hidden]");`,
		`postgresql://shop:Winter2024@10.0.0.5:5432/shop`:               `postgresql://shop:[hidden]@10.0.0.5:5432/shop`,
		`ENV DB_PASSWORD=Winter2024`:                                    `ENV DB_PASSWORD=[hidden]`,
		`"-----BEGIN PRIVATE KEY-----\nMIIEvQIBADAN",`:                  `"-----BEGIN PRIVATE KEY-----[hidden]`,
		`nothing to hide`:                                               `nothing to hide`,
	} {
		if got := hide(line); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
	// Every check has to hide what it finds, except for the first line of a key file.
	for i := range checks {
		for _, line := range checks[i].Unsafe {
			if checks[i].IsSecret() && checks[i].Hide(line) == line && !strings.HasSuffix(line, "PRIVATE KEY-----") {
				t.Errorf("%s shows the secret in: %s", checks[i].ID, line)
			}
		}
	}
}

func sameLanguage(a, b *Check) bool {
	return strings.Split(a.ID, "/")[1] == strings.Split(b.ID, "/")[1]
}

func TestSecurityTemplateIsValid(t *testing.T) {
	data, err := os.ReadFile("../../handbook/security/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseCheck("template", string(data)); err != nil {
		t.Errorf("handbook/security/_template.md: %v", err)
	}
}

func TestParseFix(t *testing.T) {
	const text = "---\ntitle: a\nfiles: '*.go'\nmatch: 'abc'\nunsafe:\n  - 'abc'\n  - 'xabc'\nsafe: 'x'\n" +
		"fix:\n  title: Write acc\n  replace: 'a(b)c'\n  with: 'a${1}b'\n  fixed:\n" +
		"    - unsafe: 'abc'\n      fixed: 'abb'\nlinks: https://example.com\n---\n## Risk\na\n## Fix\nb\n"
	c, err := ParseCheck("go/a", text)
	if err != nil {
		t.Fatal(err)
	}
	want := []FixedExample{{"abc", "abb"}}
	if len(c.AutoFix) != 1 || c.AutoFix[0].Title != "Write acc" || c.AutoFix[0].With != "a${1}b" ||
		!slices.Equal(c.AutoFix[0].Fixed, want) || len(c.Links) != 1 {
		t.Fatalf("got %+v %+v", c.AutoFix, c.Links)
	}
	if got, title, ok := c.FixLine("  abc // x"); !ok || got != "  abb // x" || title != "Write acc" {
		t.Errorf("got %q %v", got, ok)
	}
	if _, _, ok := c.FixLine("nothing"); ok {
		t.Error("a line that the check doesn't find must not be fixed")
	}
	if _, err := ParseCheck("secrets/a", strings.Replace(text, "'*.go'", "'*'", 1)); err == nil {
		t.Error("a check for passwords and keys must not have a fix")
	}
}

func TestReads(t *testing.T) {
	c := Check{Files: []string{"*.blade.php", "config/app.php"}}
	for name, want := range map[string]bool{
		"resources/views/a.blade.php": true,
		"a.blade.php":                 true,
		"a.php":                       false,
		"config/app.php":              true,
		"backend/config/app.php":      true,
		"app.php":                     false,
		"myconfig/app.php":            false,
	} {
		if got := c.Reads(name); got != want {
			t.Errorf("Reads(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestExcept(t *testing.T) {
	c := Check{Except: []*regexp.Regexp{regexp.MustCompile("clean")}}
	c.Patterns, _ = newPatterns([]string{`print\(`}, 3)
	if !c.Finds([]byte("print(x)")) || c.Finds([]byte("print(clean(x))")) {
		t.Error("except should switch the check off for that line")
	}
}

// A check can find the same problem in several forms, and each form can have its own fix.
func TestSeveralFixes(t *testing.T) {
	const text = "---\ntitle: a\nfiles: '*.py'\nmatch: '(load|open)_bad'\nunsafe:\n  - 'load_bad(x)'\n  - 'open_bad(x)'\n  - 'load_bad, open_bad'\nsafe: 'x'\n" +
		"fix:\n  - title: Load it well\n    replace: 'load_bad'\n    with: 'load'\n    fixed:\n      - unsafe: 'load_bad(x)'\n        fixed: 'load(x)'\n" +
		"  - title: Open it well\n    replace: 'open_bad'\n    with: 'open'\n    fixed:\n      - unsafe: 'open_bad(x)'\n        fixed: 'open(x)'\n" +
		"---\n## Risk\na\n## Fix\nb\n"
	c, err := ParseCheck("python/a", text)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ line, fixed, title string }{
		{"load_bad(1)", "load(1)", "Load it well"},
		{"open_bad(1)", "open(1)", "Open it well"},
		{"load_bad, open_bad", "", ""}, // one fix alone doesn't make this line safe
		{"load(1)", "", ""},
	} {
		if fixed, title, ok := c.FixLine(tt.line); fixed != tt.fixed || title != tt.title || ok != (tt.fixed != "") {
			t.Errorf("FixLine(%q) = %q, %q, %v, want %q, %q", tt.line, fixed, title, ok, tt.fixed, tt.title)
		}
	}
}

func TestParseCheckMistakes(t *testing.T) {
	const good = "---\ntitle: a\nfiles: '*.go'\nmatch: 'abc'\nunsafe: 'abc'\nsafe: 'x'\n---\n## Risk\na\n## Fix\nb\n"
	if _, err := ParseCheck("go/a", good); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"files: '*.go'\n", "", "files is missing"},
		{"'*.go'", "'*'", "which files"},
		{"'*.go'", "'[.go'", "can't read"},
		{"safe: 'x'\n", "", "safe is missing"},
		{"match: 'abc'", "match: 'a'", "too general"},
		{"safe: 'x'", "safe: 'x'\nexcept: '('", "not a valid regular expression"},
		{"## Risk", "## Cause", `use "## Risk" and "## Fix"`},
		{"title: a", "title: a\nexample: 'x'", "unknown key"},
		{"safe: 'x'", "safe: 'x'\nfix: a", "lines below"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  with: 'c'", "fixed is missing"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  with: 'c'\n  fixed:", "add the unsafe examples"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  fixed:\n    - unsafe: 'abc'\n      fixed: 'acc'", "with is missing"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: '('\n  with: 'c'\n  fixed:\n    - unsafe: 'abc'\n      fixed: 'acc'", "not a valid regular expression"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  with: 'c'\n  fixed:\n    - unsafe: 'abc'", "no \"fixed:\" line"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  with: 'c'\n  fixed:\n    - unsafe: 'xyz'\n      fixed: 'xyz'", "not one of the unsafe examples"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  replace: 'b'\n  with: c\n  fixed:\n    - unsafe: 'abc'\n      fixed: 'acc'", "single quotes"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  change: 'b'", "unknown key"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  title: b", "twice"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  fixed:\n    - 'abc'", "starts with"},
		{"safe: 'x'", "safe: 'x'\nfix:\n- title: a", "unexpected list item"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  - title: a\n    replace: 'b'\n    with: 'c'\n    fixed:\n      - unsafe: 'abc'\n        fixed: 'acc'\n  - title: d", "number 2: replace is missing"},
		{"safe: 'x'", "safe: 'x'\nfix:\n  title: a\n  - title: b", "starts with \"- title:\" too"},
		{"safe: 'x'", "safe: 'x'\nfix:\n" + strings.Repeat("  - title: a\n    replace: 'b'\n    with: 'c'\n    fixed:\n      - unsafe: 'abc'\n        fixed: 'acc'\n", 2), "two fixes have the title"},
	} {
		text := strings.Replace(good, tt.old, tt.new, 1)
		if tt.old == "safe: 'x'\n" { // not the end of "unsafe"
			text = strings.Replace(good, "\nsafe: 'x'\n", "\n", 1)
		}
		if _, err := ParseCheck("go/a", text); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
}

func TestFollowIn(t *testing.T) {
	const good = `---
title: Too much
files: '*.js'
match: 'query\(.*\+'
from: '^req\.query$'
clean: '^Number$'
into:
  - 'query$'
  - 'run$'
text: 'SELECT'
except: 'fine'
unsafe: 'query(a + b)'
safe: 'query(a)'
links: https://example.com
---

## Risk
Much.

## Fix
Less.
`
	c, err := ParseCheck("js/a", good)
	if err != nil {
		t.Fatal(err)
	}
	const code = `const a = req.query.a
const b = "SELECT " + a
db.query(b)
db.run(b) // fine
db.query("SELECT " + a)
const c = Number(a)
db.query("SELECT " + c)
db.query("SELECT " + d)
db.run(b); db.run(b)`
	lines := strings.Split(code, "\n")
	line := func(n int) []byte { return []byte(lines[n-1]) }
	found, fine := c.FollowIn([]byte(code), line)
	// The patterns find line 5 and 8, and they are right about it.
	if want := []Flow{{3, 1}, {9, 1}}; !slices.Equal(found, want) || !slices.Equal(fine, []int{7}) {
		t.Errorf("found %v and %v is fine, want %v and line 7", found, fine, want)
	}
	if found, fine := c.FollowIn([]byte("a = (\n"+code), line); found != nil || fine != nil {
		t.Errorf("it can't read this, but it found %v and %v is fine", found, fine)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"'*.js'", "'*.go'", "can only follow values in files that end with .js"},
		{"'*.js'", "\n  - '*.js'\n  - '*.py'", "or only with .py, not in *.js, *.py"},
		{"clean: '^Number$'\n", "", "clean is missing"},
		{"text: 'SELECT'\n", "before: '(a'\n", "before '(a' is not a valid"},
		{"text: 'SELECT'\n", "checked: 'a?'\n", "checked 'a?' matches everything"},
		{"'^Number$'", "'^(Number$'", "clean '^(Number$' is not a valid"},
		{"'^Number$'", "'a?'", "matches everything"},
		{"'*.js'\nmatch: 'query\\(.*\\+'", "'*.yml'\nyaml: 'a.b'", "only work together with match"},
	} {
		_, err := ParseCheck("js/a", strings.Replace(good, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
}

// Without text, the value alone is the problem. The other keys say when it isn't one.
func TestFollowInWithoutText(t *testing.T) {
	const text = `---
title: Too much
files: '*.js'
match: 'open\(.*query'
from: '^req\.query$'
clean: '^Number$'
into: 'open#2$'
before: '^(?:https://)?$'
checked: '^look$'
unless: 'open\.local$'
unsafe: 'open(req.query)'
safe: 'open(a)'
links: https://example.com
---

## Risk
Much.

## Fix
Less.
`
	c, err := ParseCheck("js/a", text)
	if err != nil {
		t.Fatal(err)
	}
	const code = `const a = req.query.a, b = req.query.b
open(1, a)
open(a, 1)
open(1, "https://" + a)
open(1, "https://shop.example/" + a)
open(1, a, { local: true })
look(b)
open(1, b)`
	if !c.MayFollowIn([]byte(code)) {
		t.Error("it doesn't even look at the file")
	}
	lines := strings.Split(code, "\n")
	found, _ := c.FollowIn([]byte(code), func(n int) []byte { return []byte(lines[n-1]) })
	if want := []Flow{{2, 1}, {4, 1}}; !slices.Equal(found, want) {
		t.Errorf("found %v, want %v", found, want)
	}
}

// The files of a check say which language it reads.
func TestFollowInPython(t *testing.T) {
	const text = `---
title: Too much
files: '*.py'
match: 'query\(.*\+'
from: '^request\.args$'
clean: '^int$'
into: 'query$'
text: 'SELECT'
unsafe: 'query(a + b)'
safe: 'query(a)'
links: https://example.com
---

## Risk
Much.

## Fix
Less.
`
	c, err := ParseCheck("python/a", text)
	if err != nil {
		t.Fatal(err)
	}
	const code = `a = request.args["a"]
b = "SELECT %s" % a
if a:
    db.query(b)
db.query("SELECT " + str(int(a)))`
	lines := strings.Split(code, "\n")
	found, fine := c.FollowIn([]byte(code), func(n int) []byte { return []byte(lines[n-1]) })
	if !slices.Equal(found, []Flow{{4, 1}}) || !slices.Equal(fine, []int{5}) {
		t.Errorf("found %v and %v is fine, want line 4 from line 1, and line 5", found, fine)
	}
	for _, tt := range []struct{ new, want string }{
		{"", "text is missing"},
		{"text: 'SELECT'\nbefore: '^$'\n", "before only works for JavaScript"},
	} {
		if _, err := ParseCheck("python/a", strings.Replace(text, "text: 'SELECT'\n", tt.new, 1)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
}

func TestParseYAMLCheck(t *testing.T) {
	const good = `---
title: Too much
files: '*.yml'
yaml:
  - 'a.*.b: ^true$'
  - 'c[]'
when: 'on.push'
except: 'fine'
unsafe:
  - |
    on: {push: }
    a:
      x:
        b: true

  - |
      c: [1]
safe: |
  a: 1
links: https://example.com
---

## Risk
Much.

## Fix
Less.
`
	c, err := ParseCheck("docker/a", good)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"on: {push: }\na:\n  x:\n    b: true", "c: [1]"}
	if len(c.YAML) != 2 || len(c.When) != 1 || !slices.Equal(c.Unsafe, want) || !slices.Equal(c.Safe, []string{"a: 1"}) {
		t.Errorf("got %d rules, %d conditions, unsafe %q and safe %q", len(c.YAML), len(c.When), c.Unsafe, c.Safe)
	}
	if c.Finds([]byte("b: true")) {
		t.Error("one line is never enough for it")
	}
	documents, err := yaml.Parse([]byte("on: {push: }\nc:\n  - 1\n  - 2 # fine\n"))
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{"", "", "  - 1", "  - 2 # fine"}
	if got := c.FindsIn(documents, func(n int) []byte { return []byte(lines[n-1]) }); !slices.Equal(got, []int{3}) {
		t.Errorf("got lines %v, want 3", got)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"when: 'on.push'", "match: 'abcd'", "use match or yaml"},
		{"'*.yml'", "'*.go'", "only reads files that end with .yml"},
		{"'c[]'", "'c[0]'", "yaml: can't read"},
		{"'on.push'", "'on..push'", "when: can't read"},
		{"except: 'fine'", "fix:\n  title: a", "can't have one yet"},
		{"safe: |\n  a: 1\n", "safe: |\n", "safe: write the text on the lines below"},
	} {
		_, err := ParseCheck("docker/a", strings.Replace(good, tt.old, tt.new, 1))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: got error %v, want one that contains %q", tt.new, err, tt.want)
		}
	}
	if _, err := ParseCheck("secrets/a", good); err == nil || !strings.Contains(err.Error(), "needs match") {
		t.Errorf("a check for passwords: got error %v", err)
	}
	if _, err := ParseCheck("go/a", "---\ntitle: a\nfiles: '*.go'\nmatch: 'abcd'\nwhen: 'on'\nunsafe: 'abcd'\nsafe: 'x'\n---\n\n## Risk\na\n\n## Fix\nb\n"); err == nil || !strings.Contains(err.Error(), "together with yaml") {
		t.Errorf("when alone: got error %v", err)
	}
}
