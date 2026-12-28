package main

import (
	"cmp"
	"embed"
	"html/template"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

//go:embed logos/*.svg
var logoFiles embed.FS

// group is all entries of one language, or of one framework in it.
type group struct {
	ID      string // like "php" or "php/laravel"
	Title   string
	Entries []entry
	Parts   []group // the entries of a language, sorted by framework
}

// Logo is the name of the logo, like "laravel".
func (g group) Logo() string { return g.ID[strings.LastIndex(g.ID, "/")+1:] }

// Link leads to the group in the list, like "#php/laravel".
func (g group) Link() string { return "#" + g.ID }

// groups sorts entries by language, and those of each language by framework. The largest
// group comes first, but entries about the language itself come before its frameworks.
func groups(entries []entry) []group {
	out := sorted(entries, func(e entry) string { return language(e) })
	for i := range out {
		g := &out[i]
		g.Parts = sorted(g.Entries, func(e entry) string {
			return strings.Join(strings.Split(e.Path, "/")[1:min(3, strings.Count(e.Path, "/"))], "/")
		})
		slices.SortStableFunc(g.Parts, func(a, b group) int {
			return strings.Count(a.ID, "/") - strings.Count(b.ID, "/")
		})
	}
	return out
}

// sorted makes a group for each ID.
func sorted(entries []entry, id func(entry) string) []group {
	var out []group
	for _, e := range entries {
		i := slices.IndexFunc(out, func(g group) bool { return g.ID == id(e) })
		if i < 0 {
			i = len(out)
			out = append(out, group{ID: id(e)})
			out[i].Title = handbook.FolderName(out[i].Logo())
		}
		out[i].Entries = append(out[i].Entries, e)
	}
	slices.SortStableFunc(out, larger)
	return out
}

func larger(a, b group) int {
	return cmp.Or(len(b.Entries)-len(a.Entries), strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)))
}

// Choices are all languages and frameworks of a list. The largest comes first.
func (p page) Choices() []group {
	var out []group
	for _, g := range p.Groups {
		out = append(out, g)
		for _, part := range g.Parts {
			if part.ID != g.ID {
				out = append(out, part)
			}
		}
	}
	slices.SortStableFunc(out, larger)
	return out
}

var drawing = regexp.MustCompile(`(?s)^<svg[^>]*><title>[^<]*</title>(.*)</svg>\s*$`)

// logo returns what is inside of an SVG file in logos/.
func logo(name string) template.HTML {
	data, err := logoFiles.ReadFile("logos/" + name + ".svg")
	if err != nil {
		data, _ = logoFiles.ReadFile("logos/other.svg")
	}
	m := drawing.FindSubmatch(data)
	if m == nil {
		return ""
	}
	// oopsdex:ignore: the drawing comes from our own logo files, which are built into the program
	return template.HTML(m[1])
}
