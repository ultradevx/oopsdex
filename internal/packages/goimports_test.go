package packages

import (
	"encoding/json"
	"os"
	"path/filepath"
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
