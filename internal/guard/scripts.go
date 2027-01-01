package guard

import (
	"context"
	"encoding/json"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// installSteps are the scripts that npm, pnpm, Yarn and Bun can run for a package that they install.
var installSteps = []string{"preinstall", "install", "postinstall"}

// maxPackage is the largest package.json that is read.
const maxPackage = 5 << 20

// Scripts reads which installed packages of a project run something when they are installed. packages
// is how many it has looked at.
func Scripts(root string, exclude project.Exclude) (scripts []Script, packages int, err error) {
	return ScriptsUntil(context.Background(), root, exclude)
}

// ScriptsUntil is Scripts for somebody who can stop it.
func ScriptsUntil(ctx context.Context, root string, exclude project.Exclude) (scripts []Script, packages int, err error) {
	seen := map[string]bool{}
	err = filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if file == root {
				return err
			}
			return nil // a folder that can't be read
		}
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if name != "." && exclude.Has(name, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "package.json" || !isPackage(path.Dir(name)) {
			return nil
		}
		data, err := project.ReadFile(file, maxPackage)
		if err != nil {
			return nil
		}
		var p struct {
			Name    string            `json:"name"`
			Version string            `json:"version"`
			Scripts map[string]string `json:"scripts"`
		}
		if json.Unmarshal(data, &p) != nil || p.Name == "" || seen[p.Name+"@"+p.Version] {
			return nil
		}
		seen[p.Name+"@"+p.Version] = true
		packages++
		for _, when := range installSteps {
			if command := p.Scripts[when]; command != "" {
				scripts = append(scripts, Script{Package: p.Name, Version: p.Version, When: when, Command: command, File: name})
			}
		}
		return nil
	})
	return scripts, packages, err
}

// isPackage says whether a folder is a package itself, like node_modules/react or
// node_modules/@types/node, and not a folder in one.
func isPackage(folder string) bool {
	parent := path.Dir(folder)
	if strings.HasPrefix(path.Base(parent), "@") {
		parent = path.Dir(parent)
	}
	return path.Base(parent) == "node_modules"
}

// Extension is an extension of an editor.
type Extension struct {
	ID       string // like "esbenp.prettier-vscode"
	Version  string
	Editor   string // like "VS Code"
	FromFile bool   // somebody installed it from a file, not from the store
}

// editors are the folders of VS Code and the editors that are made from it, in the home folder.
var editors = []struct{ folder, name string }{
	{".vscode", "VS Code"}, {".vscode-insiders", "VS Code Insiders"}, {".vscode-oss", "VSCodium"},
	{".cursor", "Cursor"}, {".windsurf", "Windsurf"}, {".vscode-server", "VS Code (remote)"},
}

// maxExtensions is the largest list of extensions that is read.
const maxExtensions = 20 << 20

// Extensions reads which extensions the editors have.
func Extensions(home string) []Extension {
	var out []Extension
	for _, e := range editors {
		data, err := project.ReadFile(filepath.Join(home, e.folder, "extensions", "extensions.json"), maxExtensions)
		if err != nil {
			continue
		}
		var list []struct {
			Identifier struct {
				ID string `json:"id"`
			} `json:"identifier"`
			Version  string `json:"version"`
			Metadata struct {
				Source string `json:"source"`
			} `json:"metadata"`
		}
		if json.Unmarshal(data, &list) != nil {
			continue
		}
		for _, x := range list {
			if x.Identifier.ID != "" {
				out = append(out, Extension{ID: x.Identifier.ID, Version: x.Version, Editor: e.name, FromFile: x.Metadata.Source == "vsix"})
			}
		}
	}
	return out
}
