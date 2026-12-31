package packages

import (
	"cmp"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// Use says whether the code of a Go project imports the package that has a problem.
type Use int

const (
	UseUnknown  Use = iota // it couldn't be found out, so it must not look fine
	Imported               // the code imports it, itself or through other packages
	NotImported            // all imported code was read, and none of it imports the package
)

// maxGoFiles is the most files that are read for one go.mod. Real projects with all their modules have
// fewer.
const maxGoFiles = 50000

// importSite is where the code of the project begins to import a package.
type importSite struct {
	at      string // like "web/server.go:3", relative to the project
	through string // the package that is imported there, if it isn't the one itself
}

// goGraph is every package that the code of one go.mod imports, also through other packages.
type goGraph struct {
	mod      goMod
	imports  map[string]importSite
	complete bool // false if code was missing or couldn't be read
}

// Uses says for each problem of a Go module whether the project imports the package with the problem.
// The problems that it imports come first, and the ones that it doesn't import last. Malicious packages
// always stay at the top, and packages of other languages keep their place. It only reads the project
// and the modules that are on this computer already. It downloads and runs nothing.
func Uses(root string, results []Result) {
	graphs := map[string]goGraph{} // by go.mod
	for i := range results {
		r := &results[i]
		if r.Ecosystem != "Go" {
			continue
		}
		var lists []goGraph
		for _, file := range r.Files {
			if path.Base(file) != "go.mod" {
				continue
			}
			g, ok := graphs[file]
			if !ok {
				g = readGraph(root, file)
				graphs[file] = g
			}
			lists = append(lists, g)
		}
		for j := range r.Problems {
			p := &r.Problems[j]
			p.Use, p.UsedAt, p.Through = useOf(r.Name, p.Imports, lists)
		}
		slices.SortStableFunc(r.Problems, func(a, b Problem) int {
			return cmp.Or(maliciousFirst(a.Malicious, b.Malicious), cmp.Compare(useRank(a.Use), useRank(b.Use)))
		})
	}
	sortByUse(results)
}

// sortByUse changes the order of the Go packages only among themselves. For the others nobody knows
// whether they are used, so a small problem in Go must not push a big one of npm out of sight.
func sortByUse(results []Result) {
	slices.SortStableFunc(results, func(a, b Result) int { return maliciousFirst(malicious(a), malicious(b)) })
	var places []int
	var list []Result
	for i, r := range results {
		if r.Ecosystem == "Go" && !malicious(r) {
			places, list = append(places, i), append(list, r)
		}
	}
	slices.SortStableFunc(list, func(a, b Result) int { return cmp.Compare(resultRank(a), resultRank(b)) })
	for i, place := range places {
		results[place] = list[i]
	}
}

func malicious(r Result) bool {
	return slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Malicious })
}

func maliciousFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func useRank(u Use) int {
	switch u {
	case Imported:
		return 0
	case NotImported:
		return 2
	}
	return 1
}

// resultRank is the rank of the problem that counts most. The problems are sorted already.
func resultRank(r Result) int {
	if len(r.Problems) == 0 {
		return 1
	}
	return useRank(r.Problems[0].Use)
}

// useOf says what is known about the packages of one problem in all the go.mod files that have the module.
func useOf(module string, packages []string, lists []goGraph) (use Use, at, through string) {
	if len(packages) == 0 || len(lists) == 0 {
		return UseUnknown, "", ""
	}
	all := true
	for _, g := range lists {
		for _, p := range packages {
			for _, name := range g.mod.namesInCode(module, p) {
				if site, ok := g.imports[name]; ok {
					return Imported, site.at, site.through
				}
			}
		}
		all = all && g.complete
	}
	if !all {
		return UseUnknown, "", ""
	}
	return NotImported, "", ""
}

// readGraph follows the imports of the code next to a go.mod. It reads files for every system, so it
// rather says once too often that a package is imported.
func readGraph(root, file string) goGraph {
	g := goGraph{imports: map[string]importSite{}, complete: true}
	folder := filepath.Join(root, filepath.FromSlash(path.Dir(file)))
	data, err := project.ReadFile(filepath.Join(folder, "go.mod"), maxFile)
	if err != nil {
		g.complete = false
		return g
	}
	mod, err := parseGoMod(data)
	g.mod = mod
	if err != nil {
		g.complete = false
		return g
	}
	// A go.work can choose other versions. So can a go.mod from before Go 1.17, because it doesn't list
	// all modules. The code that is read here can then be another one than the code that Go builds.
	if inWorkspace(folder) || !hasIndirect(data) {
		g.complete = false
	}
	type wanted struct {
		name string
		site importSite
	}
	var queue []wanted
	files := 0
	folders := map[string]bool{} // the ones of the project whose code is read
	add := func(source string, site func(line int) importSite) {
		if files++; files > maxGoFiles {
			g.complete = false
			return
		}
		code, err := project.ReadFile(source, maxFile)
		if err != nil {
			g.complete = false
			return
		}
		set := token.NewFileSet()
		parsed, err := parser.ParseFile(set, source, code, parser.ImportsOnly)
		if err != nil {
			g.complete = false
		}
		if parsed == nil {
			return
		}
		for _, i := range parsed.Imports {
			name, err := strconv.Unquote(i.Path.Value)
			if err != nil {
				continue
			}
			if _, ok := g.imports[name]; ok {
				continue
			}
			s := site(set.Position(i.Pos()).Line)
			g.imports[name] = s
			queue = append(queue, wanted{name, s})
		}
	}
	err = filepath.WalkDir(folder, func(source string, d fs.DirEntry, err error) error {
		if err != nil {
			g.complete = false
			return nil
		}
		if d.IsDir() {
			if source != folder {
				n := d.Name()
				if n == "vendor" || n == "testdata" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || isFile(filepath.Join(source, "go.mod")) {
					return filepath.SkipDir // Go doesn't build these as part of this module
				}
			}
			return nil
		}
		if !isGoSource(d.Name()) {
			return nil
		}
		folders[filepath.Dir(source)] = true
		name, _ := filepath.Rel(root, source)
		add(source, func(line int) importSite { return importSite{at: filepath.ToSlash(name) + ":" + strconv.Itoa(line)} })
		return nil
	})
	if err != nil {
		g.complete = false
	}
	cache := moduleCache()
	for i := 0; i < len(queue); i++ {
		w := queue[i]
		first, _, _ := strings.Cut(w.name, "/")
		if !strings.Contains(first, ".") && !mod.has(w.name) {
			continue // the standard library of Go, which has its own copies of what it needs
		}
		// Go takes the module with the longest name, so example.com/app/api can be another module than
		// example.com/app.
		if within(w.name, mod.module) && len(mod.moduleOf(w.name)) <= len(mod.module) {
			inside := strings.TrimPrefix(w.name, mod.module)
			if !folders[filepath.Join(folder, filepath.FromSlash(inside))] {
				g.complete = false // like a folder with its own go.mod, or code that isn't generated yet
			}
			continue
		}
		source, ok := mod.folderOf(w.name, folder, cache)
		if !ok {
			g.complete = false
			continue
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			g.complete = false
			continue
		}
		through := cmp.Or(w.site.through, w.name)
		for _, e := range entries {
			if e.Type().IsRegular() && isGoSource(e.Name()) && !strings.HasSuffix(e.Name(), "_test.go") {
				add(filepath.Join(source, e.Name()), func(int) importSite { return importSite{w.site.at, through} })
			}
		}
	}
	// A package that the project imports itself isn't "through" another one.
	for name, site := range g.imports {
		if site.through == name {
			g.imports[name] = importSite{at: site.at}
		}
	}
	return g
}

// isGoSource says whether Go builds a file. It leaves out names that begin with "." or "_".
func isGoSource(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
}

func isFile(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular()
}

// within says whether a package is in a module.
func within(name, module string) bool {
	return module != "" && (name == module || strings.HasPrefix(name, module+"/"))
}

func inWorkspace(folder string) bool {
	if os.Getenv("GOWORK") == "off" {
		return false
	}
	folder, err := filepath.Abs(folder)
	for err == nil {
		if isFile(filepath.Join(folder, "go.work")) {
			return true
		}
		if parent := filepath.Dir(folder); parent != folder {
			folder = parent
			continue
		}
		break
	}
	return false
}

// moduleCache is the folder where Go keeps the modules that it downloaded.
func moduleCache() string {
	if dir := os.Getenv("GOMODCACHE"); dir != "" {
		return dir
	}
	if list := filepath.SplitList(os.Getenv("GOPATH")); len(list) > 0 && list[0] != "" {
		return filepath.Join(list[0], "pkg", "mod")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "go", "pkg", "mod")
}

// has says whether a module of go.mod has the package.
func (m goMod) has(name string) bool {
	return m.moduleOf(name) != "" || within(name, m.module)
}

// moduleOf gives the required module with the longest name that has the package.
func (m goMod) moduleOf(name string) string {
	best := ""
	for module := range m.require {
		if within(name, module) && len(module) > len(best) {
			best = module
		}
	}
	return best
}

// namesInCode gives the names under which the code can import a package of a module. With
// "replace example.org/net => example.org/net-fork v1.2.0", a problem of the fork has the name of the
// fork, but the code still imports example.org/net.
func (m goMod) namesInCode(module, name string) []string {
	names := []string{name}
	if !within(name, module) {
		return names
	}
	for old := range m.require {
		if instead, ok := m.insteadOf(old); ok && len(instead) == 2 && instead[0] == module {
			names = append(names, old+strings.TrimPrefix(name, module))
		}
	}
	return names
}

// insteadOf gives what go.mod uses instead of a required module: a folder, or a name and a version.
func (m goMod) insteadOf(module string) ([]string, bool) {
	instead, ok := m.replaced[module+" "+m.require[module]]
	if !ok {
		instead, ok = m.replaced[module]
	}
	return instead, ok
}

// onOtherComputer says whether a folder is on another computer, like \\server\code. Windows connects to
// it and can send your sign-in there as soon as somebody looks, and any project can have such a line.
func onOtherComputer(folder string) bool {
	return strings.HasPrefix(strings.ReplaceAll(folder, `\`, "/"), "//")
}

// folderOf gives the folder with the code of a package of another module.
func (m goMod) folderOf(name, project, cache string) (string, bool) {
	module := m.moduleOf(name)
	if module == "" || strings.Contains(name, "..") {
		return "", false
	}
	rest := filepath.FromSlash(strings.TrimPrefix(name, module))
	if vendor := filepath.Join(project, "vendor"); isFile(filepath.Join(vendor, "modules.txt")) {
		return filepath.Join(vendor, filepath.FromSlash(name)), true
	}
	version := m.require[module]
	instead, ok := m.insteadOf(module)
	switch {
	case ok && len(instead) == 1 && onOtherComputer(instead[0]):
		return "", false
	case ok && len(instead) == 1: // a folder on this computer
		local := filepath.FromSlash(instead[0])
		if !filepath.IsAbs(local) {
			local = filepath.Join(project, local)
		}
		return filepath.Join(local, rest), true
	case ok && len(instead) == 2:
		module, version = instead[0], instead[1]
	}
	if cache == "" || strings.Contains(module+version, "..") {
		return "", false
	}
	return filepath.Join(cache, filepath.FromSlash(escapeModule(module)+"@"+escapeModule(version)), rest), true
}

// escapeModule writes a name like the module cache does: "!a" for "A".
func escapeModule(name string) string {
	var out strings.Builder
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			out.WriteByte('!')
			r += 'a' - 'A'
		}
		out.WriteRune(r)
	}
	return out.String()
}
