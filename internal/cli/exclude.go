package cli

import (
	"errors"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// takeExclude reads the --exclude options, and returns the other arguments.
func takeExclude(args []string) (rest []string, exclude project.Exclude, err error) {
	var patterns []string
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		if name != "--exclude" {
			rest = append(rest, args[i])
			continue
		}
		if !hasValue {
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				return nil, nil, errors.New(`--exclude needs a pattern, like: oopsdex check --exclude "examples/**"`)
			}
			i++
			value = args[i]
		}
		patterns = append(patterns, value)
	}
	exclude, err = project.ParseExclude(patterns)
	return rest, exclude, err
}
