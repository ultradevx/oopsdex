package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestYAML(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	const pod = "spec:\n  containers:\n    - securityContext:\n        privileged: true"
	files := map[string]string{
		"app.js":              "// nothing\n",
		"pod.yaml":            "# a pod\n" + pod + "\n",
		"windows.yaml":        strings.ReplaceAll("\ufeff"+pod+"\n", "\n", "\r\n"),
		"fine.yaml":           pod + " # oopsdex:ignore the network needs it\n",
		"fine-above.yaml":     strings.Replace(pod, "        priv", "        # oopsdex:ignore\n        priv", 1),
		"other-place.yaml":    "settings:\n  privileged: true\n",
		"chart/pod.yaml":      "spec:\n  privileged: {{ .Values.privileged }}\n",
		"chart/values.yaml":   "name: {{ x }}\n", // broken too, but no check needs it
		"tests/pod.yaml":      pod,
		"big/compose.yml":     "services:\n  a:\n    privileged: yes\n    x: " + strings.Repeat("x", 100_000) + "\n",
		"locales/en.yaml":     "hello:\n\tworld\n",
		".github/workflows/a": pod,
	}
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"big/compose.yml:3: privileged: yes", "pod.yaml:5: privileged: true", "windows.yaml:4: privileged: true"}
	test := func(what string, r Report, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range r.Findings {
			for _, p := range f.Places {
				got = append(got, p.File+":"+string(rune('0'+p.Line))+": "+p.Text)
			}
		}
		if slices.Sort(got); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
		if len(r.Unclear) != 1 || r.Unclear[0].File != "chart/pod.yaml" || !strings.HasPrefix(r.Unclear[0].Reason, "line 2: it is a template") {
			t.Errorf("%s: unclear files: %+v", what, r.Unclear)
		}
		// app.js, and the YAML files with a word that a check looks for.
		if r.Files != 8 || r.Others != 3 {
			t.Errorf("%s: %d code files and %d others", what, r.Files, r.Others)
		}
	}
	r, err := Project(root, checks)
	test("project", r, err)
	cache := t.TempDir()
	for _, what := range []string{"empty cache", "full cache"} {
		r, err := ProjectCached(root, nil, checks, cache)
		test(what, r, err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	r, err = Staged(root, nil, checks)
	test("staged", r, err)

	// In an editor, the whole line is marked.
	marks := Text("pod.yaml", []byte(files["windows.yaml"]), checks)
	if len(marks) != 1 || marks[0].Line != 4 || marks[0].Start != 8 || marks[0].End != 24 {
		t.Errorf("in an editor: got %+v", marks)
	}
}
