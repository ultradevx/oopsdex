package yaml

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ruby reads files with the YAML reader of Ruby, which knows all of YAML. For each file it prints
// the same form as plainForm, or null if Ruby can't read it.
const ruby = `
require "yaml"
require "json"
def show(n, names)
  case n
  when Psych::Nodes::Alias
    return names[n.anchor] || raise("no anchor")
  when Psych::Nodes::Scalar
    out = [n.value.split.join(" "), n.value.strip.empty? ? 0 : n.start_line + 1]
  when Psych::Nodes::Sequence
    out = {"list" => n.children.map { |c| show(c, names) }}
  when Psych::Nodes::Mapping
    pairs = n.children.each_slice(2).map { |k, v| [k.value.split.join(" "), show(v, names)] }
    own = pairs.map(&:first)
    pairs = pairs.flat_map do |k, v|
      next [[k, v]] unless k == "<<"
      (v["list"] || [v]).flat_map { |m| m["map"] }.reject { |key, _| own.include?(key) || !own.push(key) }
    end
    out = {"map" => pairs}
  end
  names[n.anchor] = out if n.anchor
  out
end
STDIN.each_line(chomp: true) do |file|
  puts(begin
    JSON.generate(Psych.parse_stream(File.read(file, encoding: "UTF-8")).children.reject { |d| d.children[0].is_a?(Psych::Nodes::Scalar) && d.children[0].value == "" }
      .map { |d| show(d.children[0], {}) }, max_nesting: 0)
  rescue StandardError, Psych::SyntaxError
    "null"
  end)
end
`

func plainForm(n *Node) any {
	list := []any{}
	switch n.Kind {
	case Map:
		for _, p := range n.Pairs {
			list = append(list, []any{strings.Join(strings.Fields(p.Key), " "), plainForm(p.Value)})
		}
		return map[string]any{"map": list}
	case List:
		for _, item := range n.Items {
			list = append(list, plainForm(item))
		}
		return map[string]any{"list": list}
	}
	text := strings.Join(strings.Fields(n.Text), " ")
	if text == "" {
		return []any{"", 0.0}
	}
	return []any{text, float64(n.Line)}
}

// TestRealFiles reads the YAML files of real projects and compares every value and its line with
// what Ruby reads. The folder is this project, or the one in OOPSDEX_YAML, which yaml.yml fills
// with projects from GitHub. A file that only Ruby can read is fine, if there is a clear reason.
// Another result than Ruby's never is.
func TestRealFiles(t *testing.T) {
	if _, err := exec.LookPath("ruby"); err != nil {
		t.Skip("Ruby isn't installed")
	}
	folder := cmp.Or(os.Getenv("OOPSDEX_YAML"), "../..")
	var files []string
	filepath.WalkDir(folder, func(file string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if ext := filepath.Ext(file); err == nil && d.Type().IsRegular() && (ext == ".yml" || ext == ".yaml") {
			files = append(files, file)
		}
		return nil
	})
	cmd := exec.Command("ruby", "-e", ruby)
	cmd.Stdin = strings.NewReader(strings.Join(files, "\n"))
	var says strings.Builder
	cmd.Stderr = &says
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("ruby: %v\n%s", err, says.String())
	}
	answers := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	if len(answers) != len(files) || len(files) < 20 {
		t.Fatalf("%d answers for %d files", len(answers), len(files))
	}
	same, onlyRuby, wrong := 0, 0, 0
	for i, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var want []any
		if err := json.Unmarshal(answers[i], &want); err != nil {
			t.Fatal(err)
		}
		docs, err := Parse(data)
		if err != nil {
			if want != nil {
				onlyRuby++
				t.Logf("only Ruby can read %s: %v", file, err)
			} else {
				wrong++
			}
			continue
		}
		got := []any{}
		for _, d := range docs {
			got = append(got, plainForm(d))
		}
		if !reflect.DeepEqual(got, want) {
			a, _ := json.Marshal(got)
			b, _ := json.Marshal(want)
			at := 0
			for at < min(len(a), len(b)) && a[at] == b[at] {
				at++
			}
			t.Errorf("%s differs:\n got …%.200s\nwant …%.200s", file, a[max(0, at-80):], b[max(0, at-80):])
			continue
		}
		same++
	}
	t.Logf("%d files: %d the same, %d only with Ruby, %d broken", len(files), same, onlyRuby, wrong)
	if onlyRuby*50 > len(files) {
		t.Errorf("%d of %d files are too much", onlyRuby, len(files))
	}
}
