// Package versions finds out which versions of languages and databases a project uses.
// Packages, like Laravel, are the job of internal/packages.
package versions

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// Version is one version, and where it is used.
type Version struct {
	Product string // its name in internal/news, like PHP
	Number  string // like 8.4.20, or only 8.4
	Where   []string
	System  bool // it came with Linux or macOS, which fix problems without a new number
}

// files say which version of one product the project wants.
var files = map[string]string{".nvmrc": "Node.js", ".node-version": "Node.js", ".python-version": "Python", ".ruby-version": "Ruby"}

// tools are the names in .tool-versions.
var tools = map[string]string{"php": "PHP", "nodejs": "Node.js", "node": "Node.js", "python": "Python", "golang": "Go", "go": "Go",
	"ruby": "Ruby", "rust": "Rust", "postgres": "PostgreSQL", "mysql": "MySQL", "mariadb": "MariaDB", "mongodb": "MongoDB", "redis": "Redis"}

// images are the official ones for Docker. Others, like bitnami/php, have their own numbers.
var images = map[string]string{"php": "PHP", "node": "Node.js", "python": "Python", "golang": "Go", "ruby": "Ruby", "rust": "Rust",
	"postgres": "PostgreSQL", "mysql": "MySQL", "mariadb": "MariaDB", "mongo": "MongoDB", "redis": "Redis"}

var (
	from    = regexp.MustCompile(`(?mi)^[ \t]*FROM[ \t]+(?:--platform=\S+[ \t]+)?(\S+)`)
	image   = regexp.MustCompile(`(?m)^[ \t]*(?:-[ \t]+)?image:[ \t]*["']?([^\s"'#]+)`)
	compose = regexp.MustCompile(`^(docker-)?compose[\w.-]*\.ya?ml$`)
	tagged  = regexp.MustCompile(`^(?:docker\.io/)?(?:library/)?([a-z]+):v?(\d+(?:\.\d+)*)(?:-[\w.-]+)?(?:@\S+)?$`)
	number  = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)$`)
)

// Products are the names that Read and Installed can give.
func Products() []string {
	var out []string
	for _, names := range []map[string]string{files, tools, images} {
		for _, name := range names {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Read finds the versions that the files of a project name. A setting like "lts/*" or
// ">=20" says no version, so it is left out.
func Read(root string, exclude project.Exclude) ([]Version, error) {
	var out []Version
	err := exclude.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file == root {
				return err
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if file != root && (project.SkipDir(name) || project.IsTestDir(name)) {
				return filepath.SkipDir
			}
			return nil
		}
		docker := name == "Dockerfile" || name == "Containerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(name, ".Dockerfile")
		product := files[name]
		if !d.Type().IsRegular() || product == "" && name != ".tool-versions" && !docker && !compose.MatchString(name) {
			return nil
		}
		if info, err := d.Info(); err != nil || info.Size() > 1<<20 {
			return nil // it isn't what its name says
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil
		}
		where, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		add := func(product, text string) {
			if m := number.FindStringSubmatch(text); product != "" && m != nil {
				out = with(out, Version{Product: product, Number: m[1], Where: []string{filepath.ToSlash(where)}})
			}
		}
		lines := strings.Split(string(data), "\n")
		switch {
		case product != "":
			// Several tools write the name in front, like ruby-3.4.1.
			add(product, strings.TrimPrefix(strings.TrimSpace(lines[0]), "ruby-"))
		case name == ".tool-versions":
			for _, line := range lines {
				if words := strings.Fields(line); len(words) > 1 {
					add(tools[words[0]], words[1])
				}
			}
		default:
			pattern := image
			if docker {
				pattern = from
			}
			for _, m := range pattern.FindAllStringSubmatch(string(data), -1) {
				if t := tagged.FindStringSubmatch(m[1]); t != nil {
					add(images[t[1]], t[2])
				}
			}
		}
		return nil
	})
	return out, err
}

// with adds a version, or only the place if the version is already there.
func with(list []Version, v Version) []Version {
	for i := range list {
		if list[i].Product == v.Product && list[i].Number == v.Number && list[i].System == v.System {
			if !slices.Contains(list[i].Where, v.Where[0]) {
				list[i].Where = append(list[i].Where, v.Where...)
			}
			return list
		}
	}
	return append(list, v)
}
