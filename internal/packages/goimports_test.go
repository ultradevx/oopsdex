package packages

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUses(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	t.Setenv("GOMODCACHE", cache)
	t.Setenv("GOWORK", "off")
	writeFiles(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.22\n\nrequire (\n\texample.org/Web v1.0.0\n\texample.org/net v1.2.0\n" +
			"\texample.org/gone v1.0.0\n\texample.org/fork v1.0.0\n)\n\nreplace example.org/fork => ./fork\n",
		"main.go":               "package main\n\nimport (\n\t\"fmt\"\n\t\"example.com/app/server\"\n)\n",
		"server/server.go":      "package server\n\nimport \"example.org/Web/router\"\n",
		"testdata/x.go":         "package x\n\nimport \"example.org/net/unused\"\n",
		"fork/fork.go":          "package fork\n",
		"tool/go.mod":           "module example.com/tool\n",
		"tool/main.go":          "package main\n\nimport \"example.org/net/unused\"\n",
		"server/server_test.go": "package server\n\nimport \"example.org/net/testing\"\n",
	})
	writeFiles(t, cache, map[string]string{
		"example.org/!web@v1.0.0/router/router.go":      "package router\n\nimport \"example.org/net/html\"\n",
		"example.org/!web@v1.0.0/router/router_test.go": "package router\n\nimport \"example.org/net/unused\"\n",
		"example.org/net@v1.2.0/html/parse.go":          "package html\n",
		"example.org/net@v1.2.0/testing/t.go":           "package testing\n",
	})
	problem := func(id string, imports ...string) Problem { return Problem{ID: id, Imports: imports} }
	results := []Result{
		{Package: Package{Ecosystem: "Go", Name: "example.org/net", Version: "1.2.0", Files: []string{"go.mod"}},
			Problems: []Problem{problem("no", "example.org/net/unused"), problem("unknown"), problem("through", "example.org/net/html")}},
		{Package: Package{Ecosystem: "Go", Name: "example.org/Web", Version: "1.0.0", Files: []string{"go.mod"}},
			Problems: []Problem{problem("direct", "example.org/Web/router")}},
	}
	check := func(id string, use Use, at, through string) {
		t.Helper()
		for _, r := range results {
			for _, p := range r.Problems {
				if p.ID == id {
					if p.Use != use || p.UsedAt != at || p.Through != through {
						t.Errorf("%s: got %v %q %q, want %v %q %q", id, p.Use, p.UsedAt, p.Through, use, at, through)
					}
					return
				}
			}
		}
		t.Errorf("%s is gone", id)
	}
	Uses(root, results)
	check("direct", Imported, "server/server.go:3", "")
	check("through", Imported, "server/server.go:3", "example.org/Web/router")
	check("unknown", UseUnknown, "", "")
	check("no", NotImported, "", "")
	if ids := results[0].Problems; ids[0].ID != "through" || ids[2].ID != "no" {
		t.Errorf("wrong order: %v", ids)
	}

	// A module that isn't on this computer could import anything.
	writeFiles(t, root, map[string]string{"extra.go": "package main\n\nimport _ \"example.org/gone\"\n"})
	Uses(root, results)
	check("no", UseUnknown, "", "")
	check("through", Imported, "server/server.go:3", "example.org/Web/router")
}

func TestMergeImports(t *testing.T) {
	affected := func(id, extra string) record {
		var r record
		data := `{"id":"` + id + `","aliases":["CVE-1"],"affected":[{"package":{"name":"example.org/net","ecosystem":"Go"}` + extra + `}]}`
		if err := json.Unmarshal([]byte(data), &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	got := merge(Package{Ecosystem: "Go", Name: "example.org/net", Version: "1.0.0"}, []record{
		affected("GO-1", `,"ecosystem_specific":{"imports":[{"path":"example.org/net/html","symbols":["Parse"]}]}`),
		affected("GHSA-1", ""),
	})
	if len(got) != 1 || len(got[0].Imports) != 1 || got[0].Imports[0] != "example.org/net/html" {
		t.Errorf("got %+v", got)
	}
}

// useIn asks about one problem in a project with these files.
func useIn(t *testing.T, project, cache map[string]string, module, imports string) Use {
	t.Helper()
	root, modules := t.TempDir(), t.TempDir()
	t.Setenv("GOMODCACHE", modules)
	t.Setenv("GOWORK", "off")
	writeFiles(t, root, project)
	writeFiles(t, modules, cache)
	results := []Result{{Package: Package{Ecosystem: "Go", Name: module, Files: []string{"go.mod"}},
		Problems: []Problem{{ID: "GO-1", Imports: []string{imports}}}}}
	Uses(root, results)
	return results[0].Problems[0].Use
}

// The list knows the fork under its own name, but the code imports the old one.
func TestUsesFork(t *testing.T) {
	cache := map[string]string{
		"example.org/net-fork@v1.2.0/html/parse.go": "package html\n",
		"example.org/net-fork@v1.2.0/http/http.go":  "package http\n",
	}
	for _, replace := range []string{"example.org/net", "example.org/net v1.0.0"} {
		files := map[string]string{
			"go.mod":  "module example.com/app\n\ngo 1.22\n\nrequire example.org/net v1.0.0\n\nreplace " + replace + " => example.org/net-fork v1.2.0\n",
			"main.go": "package main\n\nimport \"example.org/net/html\"\n",
		}
		if use := useIn(t, files, cache, "example.org/net-fork", "example.org/net-fork/html"); use != Imported {
			t.Errorf("replace %s: got %v for the imported package", replace, use)
		}
		if use := useIn(t, files, cache, "example.org/net-fork", "example.org/net-fork/http"); use != NotImported {
			t.Errorf("replace %s: got %v for the other package", replace, use)
		}
	}
}

// A module can have a name that begins like the one of the project.
func TestUsesModuleInside(t *testing.T) {
	cache := map[string]string{
		"example.org/net@v1.0.0/html/parse.go":  "package html\n",
		"example.com/app/api@v1.0.0/api.go":     "package api\n\nimport \"example.org/net/html\"\n",
		"example.com/app/api@v1.0.0/other/o.go": "package other\n",
	}
	main := "package main\n\nimport \"example.com/app/api\"\n"
	api := "package api\n\nimport \"example.org/net/html\"\n"
	for name, c := range map[string]struct {
		more  string
		files map[string]string
		want  Use
	}{
		"in require":            {"require example.com/app/api v1.0.0\n", map[string]string{"main.go": main}, Imported},
		"replaced by a folder":  {"require example.com/app/api v1.0.0\nreplace example.com/app/api => ./api\n", map[string]string{"main.go": main, "api/go.mod": "module example.com/app/api\n", "api/api.go": api}, Imported},
		"not in require":        {"", map[string]string{"main.go": main, "api/go.mod": "module example.com/app/api\n", "api/api.go": api}, UseUnknown},
		"code isn't there":      {"", map[string]string{"main.go": main}, UseUnknown},
		"a normal folder":       {"", map[string]string{"main.go": main, "api/api.go": "package api\n"}, NotImported},
		"the shorter name also": {"require example.com v1.0.0\n", map[string]string{"main.go": main, "api/api.go": "package api\n"}, NotImported},
	} {
		c.files["go.mod"] = "module example.com/app\n\ngo 1.22\n\nrequire example.org/net v1.0.0\n" + c.more
		if use := useIn(t, c.files, cache, "example.org/net", "example.org/net/html"); use != c.want {
			t.Errorf("%s: got %v, want %v", name, use, c.want)
		}
	}
}

// Before Go 1.17, a go.mod doesn't list all modules, so Go can build another version than the one here.
func TestUsesOldGoMod(t *testing.T) {
	cache := map[string]string{"example.org/net@v1.0.0/html/parse.go": "package html\n"}
	for version, want := range map[string]Use{"go 1.17": NotImported, "go 1.16": UseUnknown, "": UseUnknown} {
		files := map[string]string{
			"go.mod":  "module example.com/app\n\n" + version + "\n\nrequire example.org/net v1.0.0\n",
			"main.go": "package main\n\nimport \"example.org/net/html\"\n",
		}
		if use := useIn(t, files, cache, "example.org/net", "example.org/net/http"); use != want {
			t.Errorf("%q: got %v, want %v", version, use, want)
		}
		if use := useIn(t, files, cache, "example.org/net", "example.org/net/html"); use != Imported {
			t.Errorf("%q: got %v for the imported package", version, use)
		}
	}
}

// Windows connects to \\server as soon as somebody looks into the folder.
func TestUsesOtherComputer(t *testing.T) {
	for _, folder := range []string{`\\server\code`, "//server/code", `/\server\code`} {
		mod, err := parseGoMod([]byte("module example.com/app\n\ngo 1.22\n\nrequire example.org/net v1.0.0\n\nreplace example.org/net => " + folder + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		if folder != "//server/code" { // that is a comment in go.mod
			if source, ok := mod.folderOf("example.org/net/html", "project", "cache"); ok {
				t.Errorf("%s: looks into %s", folder, source)
			}
		}
		if !onOtherComputer(folder) {
			t.Errorf("%s counts as a folder on this computer", folder)
		}
	}
	for _, folder := range []string{"../net", "./net", "/home/sara/net", `C:\code\net`} {
		if onOtherComputer(folder) {
			t.Errorf("%s counts as a folder on another computer", folder)
		}
	}
}

func TestUsesOrder(t *testing.T) {
	result := func(ecosystem, name string, problems ...Problem) Result {
		return Result{Package: Package{Ecosystem: ecosystem, Name: name}, Problems: problems}
	}
	results := []Result{
		result("npm", "npm-critical", Problem{}),
		result("npm", "npm-malware", Problem{Malicious: true}),
		result("Go", "go-not-imported", Problem{Use: NotImported}),
		result("npm", "npm-high", Problem{}),
		result("Go", "go-malware", Problem{Malicious: true, Use: NotImported}),
		result("Go", "go-imported", Problem{Use: Imported}),
		result("npm", "npm-low", Problem{}),
	}
	sortByUse(results)
	var got []string
	for _, r := range results {
		got = append(got, r.Name)
	}
	want := []string{"npm-malware", "go-malware", "npm-critical", "go-imported", "npm-high", "go-not-imported", "npm-low"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// Also inside of one package, malware is never below another problem.
	files := map[string]string{
		"go.mod":  "module example.com/app\n\ngo 1.22\n\nrequire example.org/net v1.0.0\n",
		"main.go": "package main\n\nimport \"example.org/net/html\"\n",
	}
	root, cache := t.TempDir(), t.TempDir()
	t.Setenv("GOMODCACHE", cache)
	t.Setenv("GOWORK", "off")
	writeFiles(t, root, files)
	writeFiles(t, cache, map[string]string{"example.org/net@v1.0.0/html/parse.go": "package html\n"})
	one := []Result{{Package: Package{Ecosystem: "Go", Name: "example.org/net", Files: []string{"go.mod"}}, Problems: []Problem{
		{ID: "MAL-1", Malicious: true}, {ID: "GO-1", Imports: []string{"example.org/net/html"}},
	}}}
	Uses(root, one)
	if p := one[0].Problems; p[0].ID != "MAL-1" || p[1].Use != Imported {
		t.Errorf("got %+v", p)
	}
}
