package project

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// Exclude holds the patterns for files and folders that the user wants left out. The zero
// value leaves out nothing.
type Exclude []excludePattern

type excludePattern struct {
	parts   []string // one for each folder level; "**" stands for any number of them
	dirOnly bool
}

// ParseExclude reads patterns for paths relative to a project. "*", "?" and "[abc]" work as
// in path.Match, and "**" stands for any number of folders. As in .gitignore, a pattern
// without "/" fits a name in every folder, and one that ends with "/" fits only folders.
func ParseExclude(patterns []string) (Exclude, error) {
	var out Exclude
	for _, text := range patterns {
		p, err := parsePattern(filepath.ToSlash(text)) // Windows users may write "\"
		if err != nil {
			return nil, fmt.Errorf("invalid --exclude pattern %q: %w", text, err)
		}
		out = append(out, p)
	}
	return out, nil
}

func parsePattern(text string) (excludePattern, error) {
	var p excludePattern
	text, p.dirOnly = strings.CutSuffix(text, "/")
	anchored := strings.Contains(text, "/")
	text = strings.TrimPrefix(strings.TrimPrefix(text, "./"), "/")
	p.parts = strings.Split(text, "/")
	for _, part := range p.parts {
		if part == "" || part == "." || part == ".." {
			return p, errors.New(`write a path inside the folder, like "examples/**" or "*.min.js"`)
		}
		if _, err := path.Match(part, ""); err != nil {
			return p, err
		}
	}
	if !anchored {
		p.parts = append([]string{"**"}, p.parts...)
	}
	if last := len(p.parts) - 1; p.parts[last] == "**" {
		p.parts = append(p.parts[:last], "*", "**") // "a/**" is what is inside a, not a itself
	}
	return p, nil
}

// Has reports whether a file or folder is left out. The name is relative to the project and
// uses "/". Whatever is inside a folder that is left out isn't asked about.
func (e Exclude) Has(name string, dir bool) bool {
	parts := strings.Split(name, "/")
	for _, p := range e {
		if (dir || !p.dirOnly) && matchParts(p.parts, parts) {
			return true
		}
	}
	return false
}

// matchParts goes back only to the last "**", so many of them don't make it slow.
func matchParts(pattern, name []string) bool {
	p, n, star, resume := 0, 0, -1, 0
	for n < len(name) {
		switch {
		case p < len(pattern) && pattern[p] == "**":
			star, resume = p, n
			p++
		case p < len(pattern) && matchPart(pattern[p], name[n]):
			p++
			n++
		case star >= 0:
			resume++
			p, n = star+1, resume
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == "**" {
		p++
	}
	return p == len(pattern)
}

func matchPart(pattern, name string) bool {
	ok, _ := path.Match(pattern, name) // ParseExclude has checked the pattern
	return ok
}

// WalkDir is like filepath.WalkDir, but doesn't visit what is left out.
func (e Exclude) WalkDir(root string, visit fs.WalkDirFunc) error {
	return filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err == nil && file != root {
			name, relErr := filepath.Rel(root, file)
			if relErr != nil {
				return relErr
			}
			if e.Has(filepath.ToSlash(name), d.IsDir()) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		return visit(file, d, err)
	})
}
