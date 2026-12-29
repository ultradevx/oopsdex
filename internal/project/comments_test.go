package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// In these files, "old" is in a comment and must be gone. "run" is code and must stay.
var commentTests = []struct{ name, text string }{
	{"a.js", "/*\n  old code:\n  old(1)\n*/\nrun()"},
	{"a.js", "/**\n * old\n */ run()\n/* old */ run() /* old\nold */ run()"},
	{"a.js", "run(\"/*\")\nrun('*/')\nrun(\" /* \", 1)\nrun(' */ ')"},
	{"a.js", "run(`\n/* run ${run(id)} */\n`)\n/* old */"},
	{"a.js", "run(/[\"'/*]/)\nrun(x.replace(/ \\/* /, ''))\n/* old\n*/\nrun(4 / 2) /* old */"},
	{"a.js", "// run /* run\nrun()\n// */"},
	{"a.js", "glob('src/' + dir/*.js)\nrun()\n*/"},                // no comment starts here
	{"a.js", "run()\n/* run, because it has no end\nrun()"},       // broken
	{"a.jsx", "<p>\n{/* <old\n  old={old} /> */}\n<run />\n</p>"}, //
	{"a.jsx", "<p>Don't</p>\n{/*\nold\n*/}\n<input accept=\"image/*\" />\nrun(\"video/*\")"},
	{"a.ts", "type A = /* old\nold */ run"},
	{"a.go", "/*\nold\n*/\nrun(`\\`)\nrun(` /* run\nrun */`)\nrun('\"') /* old */"},
	{"a.java", "/** old\n * {@code old} */\nrun(\"\"\"\n  /* run */\n  \"\"\");\n/* old /* old */ run();"},
	{"a.cs", "/* old\nold */\nrun(\"\"\"\n /* run */\n\"\"\");"},
	{"a.php", "<input accept=\"image/*\">\n<?php\n/*\nold\n*/ run();\nrun('/api/*');\nrun('*/');"},
	{"a.php", "<!--\n<?= run() ?>\n-->"}, // PHP runs it anyway
	{"a.kt", "/* old /* old\n */ old\n*/\nrun(\"\"\" /* run */ \"\"\")"},
	{"a.rs", "/* old /* old */\nold */\nfn run<'a>(x: &'a str) { /* old\nold */ run() }"},
	{"a.swift", "/* old\n/* old */\nold */\nrun(\"\"\"\n/* run */\n\"\"\")"},
	{"a.dart", "/* old\n/* old */\nold */\nrun('''\n/* run */\n''')\nrun(\"\"\" /* run */ \"\"\")"},
	{"a.css", "/* old\n old */ run { }\nrun { background: url(\"/* run */\") }"},
	{"a.scss", "// run /*\nrun { }\n/* old\n*/"},
	{"a.html", "<!--\nold\n--><run>\n<script>\n/* old\n old */ run(\"<!--\")\n</script>\n<!-- old --> run"},
	{"a.html", "<!--\n{{ run }}\n-->\n<!-- {% run %} -->\n<p>Use /* run\n and */ run</p>"}, // a server runs it
	{"a.vue", "<!--\n<old v-html=\"old\">{{ old }}\n-->\n<run v-html=\"run\" />\n<style>\n/* old */ run {}\n</style>\n<script setup>/* old\n*/ run('/* run */')</script>"},
	{"a.svelte", "<!-- old\n{@html old} --> {@html run}"},
	{"a.xml", "<!--\n<old/>\n-->\n<run/> <!-- old --> <run/>"},
	{"a.blade.php", "{{--\n{!! old !!}\n--}} {!! run !!}\nDon't {{-- old\nold --}} run\n<!--\n{{ run }}\n-->\n@php\n/* old\n*/ run();\n@endphp"},
	{"a.py", "\"\"\"\nold\n\"\"\"\ndef run():\n    '''old\n    old'''  # done\n    run()\n    r\"\"\"old\"\"\"\n"},
	{"a.py", "run = \"\"\"\nrun\n\"\"\"\nrun(\n\"\"\"\nrun\n\"\"\"\n)\nrun = \\\n\"\"\"run\"\"\"\n"},
	{"a.py", "\"\"\"\nrun %s\n\"\"\" % run\n\"\"\"\nrun\n\"\"\".format(run)\nf\"\"\"{run()}\"\"\"\n"},
	{"a.py", "run('(')  # don't (\nrun[\"[\"]\n\"\"\"\nold ) ' \\\"\"\"\n\"\"\"\nrun()\n\"\"\"\nrun, because it has no end"},
	{"a.sql", "/*\nrun\n*/"}, // we don't know this language, so it stays as it is
}

func TestWithoutComments(t *testing.T) {
	for _, tt := range commentTests {
		for _, end := range []string{"\n", "\r\n"} {
			text := strings.ReplaceAll(tt.text, "\n", end)
			got := string(withoutComments(tt.name, []byte(text)))
			if len(got) != len(text) || strings.Count(got, "\n") != strings.Count(text, "\n") {
				t.Errorf("%s: a line isn't where it was\n%s\n--- became\n%s", tt.name, text, got)
			}
			if strings.Contains(got, "old") || strings.Count(got, "run") != strings.Count(text, "run") {
				t.Errorf("%s: only the old code should be gone\n%s\n--- became\n%s", tt.name, text, got)
			}
		}
	}
}

func FuzzWithoutComments(f *testing.F) {
	for _, tt := range commentTests {
		f.Add(tt.name, tt.text)
	}
	f.Fuzz(func(t *testing.T, name, text string) {
		got := withoutComments(name, []byte(text))
		if len(got) != len(text) {
			t.Fatalf("%d letters became %d", len(text), len(got))
		}
		for i := range got {
			if got[i] != text[i] && (got[i] != ' ' || text[i] == '\n') {
				t.Fatalf("letter %d became %q", i, got[i])
			}
		}
	})
}

// TestReadCodeComments checks what the rest of the program gets.
func TestReadCodeComments(t *testing.T) {
	root := t.TempDir()
	text := "/*\n  a()\n*/ b()\n/* c */ d()\n// e()\n\n/* oopsdex:ignore\n*/ f()\ng()\n"
	if err := os.WriteFile(filepath.Join(root, "a.js"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var got []string
	code, err := ReadCode(root, nil, func(string) bool { return true }, func(l Line) {
		if l.Comment {
			got = append(got, string(l.Text)+" -")
			return
		}
		got = append(got, string(l.Text)+" -> "+strings.TrimSpace(string(l.Code)))
	})
	want := []string{"/* -", "  a() -", "*/ b() -> b()", "/* c */ d() -> d()", "// e() -", " -", "g() -> g()"}
	if err != nil || code.Files != 1 || !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q\n%v", got, want, err)
	}
}
