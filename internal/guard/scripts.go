package guard

import (
	"bytes"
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

// Installed is what the installed packages of a project run.
type Installed struct {
	Scripts  []Script
	Packages int      // how many it has looked at
	Unread   []string // files and folders of packages that it couldn't read. Nobody knows what they run
}

// Scripts reads which installed packages of a project run something when they are installed. packages
// is how many it has looked at.
func Scripts(root string, exclude project.Exclude) (scripts []Script, packages int, err error) {
	i, err := ScriptsUntil(context.Background(), root, exclude)
	return i.Scripts, i.Packages, err
}

// ScriptsUntil is Scripts for somebody who can stop it, and who wants to know what it couldn't read.
func ScriptsUntil(ctx context.Context, root string, exclude project.Exclude) (Installed, error) {
	var out Installed
	seen, counted := map[string]bool{}, map[string]bool{}
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err
			}
			if strings.Contains("/"+name+"/", "/node_modules/") {
				out.Unread = append(out.Unread, name)
			}
			return nil // a folder that can't be read
		}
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
			out.Unread = append(out.Unread, name)
			return nil
		}
		found, ok := readPackage(data, name)
		if !ok {
			out.Unread = append(out.Unread, name)
			return nil
		}
		// A package writes its own name and version, so it can say that it is another one. The same one with the same commands
		// is often there many times.
		key := found.name + "@" + found.version
		if !counted[key] {
			counted[key] = true
			out.Packages++
		}
		for _, s := range found.scripts {
			if one := key + "\x00" + s.When + "\x00" + s.Command; !seen[one] {
				seen[one] = true
				out.Scripts = append(out.Scripts, s)
			}
		}
		return nil
	})
	return out, err
}

type installedPackage struct {
	name, version string
	scripts       []Script
}

// readPackage reads a package.json as npm does: it can begin with a BOM, and something strange next to a script changes
// nothing about the script. ok is false if npm couldn't read it either.
func readPackage(data []byte, file string) (p installedPackage, ok bool) {
	var all, scripts map[string]json.RawMessage // not a struct: Go would take "Scripts" for "scripts", and npm doesn't
	if json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &all) != nil || all == nil {
		return p, false
	}
	text := func(raw json.RawMessage) (s string) {
		json.Unmarshal(raw, &s) // "" if it is something else
		return s
	}
	p.name, p.version = text(all["name"]), text(all["version"])
	if p.name == "" { // npm also takes the name of the folder
		folder := path.Dir(file)
		p.name = folder[strings.LastIndex(folder, "node_modules/")+len("node_modules/"):]
	}
	json.Unmarshal(all["scripts"], &scripts) // without any, if it is something else
	for _, when := range installSteps {
		if command := text(scripts[when]); command != "" {
			p.scripts = append(p.scripts, Script{Package: p.name, Version: p.version, When: when, Command: command, File: file})
		}
	}
	return p, true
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
