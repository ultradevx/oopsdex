package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var pluginPath = regexp.MustCompile(`\$\{CLAUDE_PLUGIN_ROOT\}/([\w./-]*\w)`)

// TestSkills checks the format of every skill, and that the files it tells
// Claude to read exist.
func TestSkills(t *testing.T) {
	files, _ := filepath.Glob("skills/*/SKILL.md")
	if len(files) == 0 {
		t.Fatal("there are no skills")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		header, _, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
		if !ok || !strings.HasPrefix(text, "---\n") {
			t.Errorf("%s: the header must be between two --- lines", file)
			continue
		}
		values := map[string]string{}
		for _, line := range strings.Split(header, "\n") {
			key, value, _ := strings.Cut(line, ": ")
			values[key] = value
			if strings.Contains(value, ": ") {
				t.Errorf(`%s: %s can't contain ": "`, file, key)
			}
		}
		if folder := filepath.Base(filepath.Dir(file)); values["name"] != folder {
			t.Errorf("%s: name is %q, but the folder is %q", file, values["name"], folder)
		}
		if d := values["description"]; !strings.Contains(d, "Use when") || len(d) > 1024 {
			t.Errorf(`%s: the description must say when to use the skill ("Use when …"), in at most 1024 characters`, file)
		}
		for _, m := range pluginPath.FindAllStringSubmatch(text, -1) {
			if _, err := os.Stat(m[1]); err != nil {
				t.Errorf("%s: there is no %s", file, m[1])
			}
		}
	}
}

// TestSkillTemplates checks that the two skills which write an entry show the newest template. In
// a chat they can't open the one of the handbook.
func TestSkillTemplates(t *testing.T) {
	for skill, template := range map[string]string{
		"skills/add-error/SKILL.md":          "handbook/errors/_template.md",
		"skills/add-security-check/SKILL.md": "handbook/security/_template.md",
	} {
		text, want := read(t, skill), read(t, template)
		if !strings.Contains(text, "```markdown\n"+want+"```\n") {
			t.Errorf("%s doesn't show %s as it is now. Copy the template into it", skill, template)
		}
	}
}

// TestPlugin checks that Claude Code can find the plugin: both files must use
// the same name.
func TestPlugin(t *testing.T) {
	var plugin struct{ Name string }
	var market struct {
		Plugins []struct{ Name, Source string }
	}
	for file, v := range map[string]any{".claude-plugin/plugin.json": &plugin, ".claude-plugin/marketplace.json": &market} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, v); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if len(market.Plugins) != 1 || market.Plugins[0].Name != plugin.Name || market.Plugins[0].Source != "./" {
		t.Errorf("marketplace.json lists %+v, plugin.json is called %q", market.Plugins, plugin.Name)
	}
}

// TestDirectoryPlugin checks packaging/claude, the small plugin for Claude's directory. It must
// have the same skills as this repo, because people get only that folder.
func TestDirectoryPlugin(t *testing.T) {
	const folder = "packaging/claude/"
	copies := map[string]string{"LICENSE": folder + "LICENSE", ".claude-plugin/icon.png": folder + "icon.png"}
	for _, root := range []string{"skills", folder + "skills"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				from := strings.TrimPrefix(filepath.ToSlash(path), folder)
				copies[from] = folder + from
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for from, to := range copies {
		a, errA := os.ReadFile(from)
		b, errB := os.ReadFile(to)
		if errA != nil || errB != nil || !bytes.Equal(a, b) {
			t.Errorf("%s must be a copy of %s. Copy the file, or delete it if the original is gone", to, from)
		}
	}

	var plugin, original struct{ Name, Icon string }
	var servers struct {
		MCPServers map[string]struct{ Type, URL string }
	}
	for file, v := range map[string]any{
		folder + ".claude-plugin/plugin.json": &plugin, ".claude-plugin/plugin.json": &original, folder + ".mcp.json": &servers,
	} {
		if err := json.Unmarshal([]byte(read(t, file)), v); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if plugin.Name != original.Name {
		t.Errorf("the plugin is called %q here, but %q in the directory", original.Name, plugin.Name)
	}
	if _, err := os.Stat(folder + plugin.Icon); plugin.Icon == "" || err != nil {
		t.Errorf("the icon %q isn't in %s", plugin.Icon, folder)
	}
	// The same address as in Claude's directory. Otherwise people who have both get each tool twice.
	if s := servers.MCPServers["oopsdex"]; len(servers.MCPServers) != 1 || s.Type != "http" || s.URL != "https://oopsdex-mcp.ultradevx.dev/mcp" {
		t.Errorf("%s.mcp.json has %+v", folder, servers.MCPServers)
	}
}

// read returns a text file of the repo, with \n at the end of its lines also on Windows.
func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
