package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/plugin"
	"github.com/ultradevx/oopsdex/internal/project"
)

// takePlugins reads the --plugin options, and returns the other arguments.
func takePlugins(args []string) (rest, files []string, err error) {
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		if name != "--plugin" {
			rest = append(rest, args[i])
			continue
		}
		if !hasValue && i+1 < len(args) {
			i++
			value = args[i]
		}
		if value == "" || strings.HasPrefix(value, "-") {
			return nil, nil, errors.New("--plugin needs a .wasm file, like: oopsdex check --plugin empty-catch.wasm")
		}
		files = append(files, value)
	}
	return rest, files, nil
}

// plugins are the checks from .wasm files, with the option --plugin.
type plugins struct {
	list   []*plugin.Plugin
	broken []check.Broken // those that didn't even start
}

// openPlugins starts the plugins. A name without a file is an error at once, because it is a
// mistake in the command. A file that is wrong only makes this one plugin broken.
func openPlugins(files []string) (plugins, error) {
	var ps plugins
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			return ps, fmt.Errorf("can't open the plugin: %w", err)
		}
		p, err := plugin.Open(file)
		if err != nil {
			ps.broken = append(ps.broken, check.Broken{File: file, Err: err})
			continue
		}
		for _, other := range ps.list {
			if other.Check.ID == p.Check.ID {
				return ps, fmt.Errorf("the plugins %s and %s have the same name. Rename one of them, so that you can tell them apart", other.File, file)
			}
		}
		ps.list = append(ps.list, p)
	}
	return ps, nil
}

// addTo runs the plugins and adds what they find to a report.
func (ps plugins) addTo(report *check.Report, folder string, exclude project.Exclude, staged bool, checks []handbook.Check) error {
	report.Broken = append(report.Broken, ps.broken...)
	if len(ps.list) == 0 {
		return nil
	}
	return report.AddPlugins(folder, exclude, staged, checks, ps.list)
}

// checks gives the checks of the handbook and those of the plugins.
func (ps plugins) checks(checks []handbook.Check) []handbook.Check {
	all := checks[:len(checks):len(checks)]
	for _, p := range ps.list {
		all = append(all, p.Check)
	}
	return all
}

// brokenPlugins ends a check whose plugins didn't all work. It must not look like success, but the
// problems that were found count more.
func brokenPlugins(report check.Report, code int, stderr io.Writer) (int, error) {
	if len(report.Broken) == 0 {
		return code, nil
	}
	var lines []string
	for _, b := range report.Broken {
		lines = append(lines, fmt.Sprintf("the plugin %s doesn't work: %v", b.File, b.Err))
	}
	err := errors.New(strings.Join(lines, "\n") + "\nAll other checks ran as usual")
	if code == exitOK {
		return 0, err
	}
	fmt.Fprintf(stderr, "Error: %s\n", printableError(err))
	return code, nil
}
