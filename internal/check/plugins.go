package check

import (
	"bytes"
	"slices"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/plugin"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Broken is a plugin that stopped with an error. What it found before is still in the report.
type Broken struct {
	File string // of the plugin
	Err  error
}

// AddPlugins runs plugins and adds what they find to a report. The report is from the same
// folder, and checks are those that made it. With staged, the plugins get what is staged for the
// next commit, like in Staged. A plugin with an error doesn't stop the others.
func (r *Report) AddPlugins(root string, exclude project.Exclude, staged bool, checks []handbook.Check, plugins []*plugin.Plugin) error {
	places := make([][]Place, len(plugins))
	errs := make([]error, len(plugins))
	reads := func(name string) bool {
		return slices.ContainsFunc(plugins, func(p *plugin.Plugin) bool { return p.Check.Reads(name) })
	}
	file := ""
	found := make([][]int, len(plugins)) // the lines in the current file
	var near whole
	line := func(line project.Line) {
		if line.File != file {
			file, near = line.File, whole{near: true}
			r.count(file, line.Whole, checks)
			for i, p := range plugins {
				found[i] = nil
				if errs[i] == nil && p.Check.Reads(file) {
					found[i], errs[i] = p.Lines(file, line.Whole)
				}
			}
		}
		for i := range plugins {
			at, ok := slices.BinarySearch(found[i], line.Number)
			if !ok {
				continue
			}
			found[i] = slices.Delete(found[i], at, at+1) // a very long line comes in parts
			text := logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))
			places[i] = append(places[i], Place{File: file, Line: line.Number, Text: text, Near: near.around(line, checks)})
		}
	}
	var err error
	if staged {
		var files project.Staged
		if files, err = project.StagedFiles(root); err == nil {
			_, err = files.ReadCode(exclude, reads, line)
		}
	} else {
		_, err = project.ReadCode(root, exclude, reads, line)
	}
	if err != nil {
		return err
	}
	for i, p := range plugins {
		if len(places[i]) > 0 {
			r.Findings = append(r.Findings, Finding{Check: &p.Check, Places: places[i]})
		}
		if errs[i] != nil {
			r.Broken = append(r.Broken, Broken{p.File, errs[i]})
		}
	}
	return nil
}

// count counts a file as code, if the checks haven't done it.
func (r *Report) count(file string, text []byte, checks []handbook.Check) {
	other := false
	for i := range checks {
		c := &checks[i]
		switch {
		case !c.Reads(file):
		case c.IsSecret():
			other = true
		case c.YAML == nil || c.MayFindIn(text):
			return
		}
	}
	r.Files++
	if other {
		r.Others--
	}
}
